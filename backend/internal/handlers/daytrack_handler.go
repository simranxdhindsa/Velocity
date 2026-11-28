package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"mime/multipart"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dhindsa/project-management/internal/database"
	"github.com/dhindsa/project-management/internal/logging"
	"github.com/dhindsa/project-management/internal/middleware"
	slacksvc "github.com/dhindsa/project-management/internal/services/slack"
	"github.com/gorilla/mux"
)

// ── Transcription ─────────────────────────────────────────────────────────────

// Transcribe proxies an audio blob to Groq's Whisper API and returns the transcribed text.
func (h *DayTrackHandler) Transcribe(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(25 << 20); err != nil {
		http.Error(w, "failed to parse form", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("audio")
	if err != nil {
		http.Error(w, "audio file required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	groqKey := os.Getenv("GROQ_API_KEY")
	if groqKey == "" {
		http.Error(w, "groq not configured", http.StatusServiceUnavailable)
		return
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", header.Filename)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if _, err := io.Copy(fw, file); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = mw.WriteField("model", "whisper-large-v3")
	_ = mw.WriteField("language", "en")
	_ = mw.WriteField("response_format", "json")
	mw.Close()

	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost,
		"https://api.groq.com/openai/v1/audio/transcriptions", &buf)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	req.Header.Set("Authorization", "Bearer "+groqKey)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		http.Error(w, string(body), resp.StatusCode)
		return
	}

	var result struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	dtJSON(w, map[string]string{"text": strings.TrimSpace(result.Text)})
}

// ── Slack config endpoints ────────────────────────────────────────────────────

// GetSlackConfig returns the user's DayTrack Slack auto-logging config.
// If no config exists yet, returns default keyword rules with empty channel fields.
func (h *DayTrackHandler) GetSlackConfig(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	cfg, err := h.repo.GetSlackConfig(r.Context(), userID)
	if err != nil {
		// Not found — return defaults
		dtJSON(w, map[string]interface{}{
			"channel_id":        "",
			"channel_name":      "",
			"slack_user_id":     "",
			"enabled":           true,
			"keyword_rules":     DefaultKeywordRules(),
			"dest_channel_id":   "",
			"dest_channel_name": "",
			"timezone":          "Asia/Kolkata",
			"auto_send_enabled": false,
		})
		return
	}
	dtJSON(w, cfg)
}

// UpsertSlackConfig saves the user's DayTrack Slack config.
func (h *DayTrackHandler) UpsertSlackConfig(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	var body database.DayTrackSlackConfig
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	body.UserID = userID
	if len(body.KeywordRules) == 0 {
		body.KeywordRules = DefaultKeywordRules()
	}
	if err := h.repo.UpsertSlackConfig(r.Context(), &body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	dtJSON(w, map[string]bool{"ok": true})
}

// TriggerSlackScan manually triggers a scan for the calling user only.
func (h *DayTrackHandler) TriggerSlackScan(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	cfg, err := h.repo.GetSlackConfig(r.Context(), userID)
	if err != nil || cfg.ChannelID == "" || cfg.SlackUserID == "" {
		http.Error(w, "no slack config or missing channel/user", http.StatusBadRequest)
		return
	}
	// Get bot token from slack_integrations
	pool := database.GetPool()
	var botToken string
	_ = pool.QueryRow(r.Context(),
		`SELECT bot_token FROM slack_integrations WHERE user_id=$1 AND connected=true`, userID,
	).Scan(&botToken)
	if botToken == "" {
		http.Error(w, "slack not connected", http.StatusBadRequest)
		return
	}
	scanCfg := database.SlackScanConfig{
		UserID:        userID,
		ChannelID:     cfg.ChannelID,
		SlackUserID:   cfg.SlackUserID,
		LastScannedTS: cfg.LastScannedTS,
		BotToken:      botToken,
		KeywordRules:  cfg.KeywordRules,
		Timezone:      cfg.Timezone, // without it the scan reads every message time as UTC
	}
	// Use a detached context — r.Context() is cancelled as soon as the HTTP response is sent.
	go func() {
		defer logging.Recover(logging.Detach(r.Context()), "daytrack_manual_scan")
		ctx, cancel := context.WithTimeout(logging.Detach(r.Context()), 90*time.Second)
		defer cancel()
		scanUserChannel(ctx, h.repo, scanCfg)
	}()
	dtJSON(w, map[string]bool{"ok": true})
}

// ResetSlackScan clears last_scanned_ts so the next scan picks up messages from today's start.
func (h *DayTrackHandler) ResetSlackScan(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if err := h.repo.ResetSlackConfigLastScanned(r.Context(), userID); err != nil {
		http.Error(w, "reset failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	dtJSON(w, map[string]bool{"ok": true})
}

// ResolveSlackUser looks up the calling user's Slack member ID via their email.
func (h *DayTrackHandler) ResolveSlackUser(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	pool := database.GetPool()
	var botToken, email string
	_ = pool.QueryRow(r.Context(),
		`SELECT si.bot_token, u.email
		 FROM slack_integrations si JOIN users u ON u.id=si.user_id
		 WHERE si.user_id=$1 AND si.connected=true`, userID,
	).Scan(&botToken, &email)
	if botToken == "" {
		http.Error(w, "slack not connected", http.StatusBadRequest)
		return
	}
	slackUID := SlackUserIDFromEmail(r.Context(), botToken, email)
	dtJSON(w, map[string]string{"slack_user_id": slackUID})
}

// timeToMins converts "2:30 PM" or "14:30" to total minutes for comparison
func timeToMins(t string) int {
	t = strings.TrimSpace(t)
	if t == "" {
		return -1
	}
	isPM := strings.Contains(strings.ToUpper(t), "PM")
	isAM := strings.Contains(strings.ToUpper(t), "AM")
	t = strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(t, "PM", ""), "AM", ""))
	t = strings.TrimSpace(t)
	parts := strings.Split(t, ":")
	if len(parts) != 2 {
		return -1
	}
	h, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
	m, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
	if isPM && h != 12 {
		h += 12
	}
	if isAM && h == 12 {
		h = 0
	}
	return h*60 + m
}

type DayTrackHandler struct {
	repo      *database.DayTrackRepository
	userRepo  *database.UserRepository
	ytHandler *YouTrackHandler
}

func NewDayTrackHandler(ytHandler *YouTrackHandler) *DayTrackHandler {
	return &DayTrackHandler{
		repo:      database.NewDayTrackRepository(),
		userRepo:  database.NewUserRepository(),
		ytHandler: ytHandler,
	}
}

// istToday returns today's date ("2006-01-02") in Asia/Kolkata, DayTrack's default timezone.
func istToday() string {
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return time.Now().Format("2006-01-02")
	}
	return time.Now().In(loc).Format("2006-01-02")
}

// pruneDeletedYouTrackEntries checks every distinct YouTrack issue ID referenced by today's
// entries against YouTrack and deletes (both the DayTrack entry and its issue_state_log
// history) any whose ticket was confirmed deleted (404). Deliberately conservative: any
// other outcome — YouTrack not configured, a transient/auth/network error — leaves the
// entry alone rather than risk deleting real data on an ambiguous signal.
//
// Scoped to today only, and skipped entirely once today's update has already been posted
// to Slack — an entry that's part of a sent record must not silently disappear. Past dates
// are never touched (deleting historical entries retroactively is out of scope).
func (h *DayTrackHandler) pruneDeletedYouTrackEntries(ctx context.Context, userID string, entries []database.DayTrackEntry) []database.DayTrackEntry {
	if h.ytHandler == nil {
		return entries
	}
	client, err := h.ytHandler.getYouTrackClient(ctx)
	if err != nil || client == nil {
		return entries
	}

	today := mcpDayTrackClockFor(ctx, userID).Today
	alreadyPosted := false
	if post, postErr := h.repo.GetDailyPost(ctx, userID, today); postErr == nil && post != nil {
		alreadyPosted = true
	}

	checked := make(map[string]bool) // issueID -> exists
	deleted := make(map[string]bool)
	gone := newYTDeletionChecker(client, true)
	for _, e := range entries {
		if e.EntrySource != "youtrack" || e.YoutrackIssueID == nil || *e.YoutrackIssueID == "" {
			continue
		}
		if e.EntryDate != today || alreadyPosted {
			continue
		}
		issueID := *e.YoutrackIssueID
		if _, done := checked[issueID]; done {
			continue
		}
		// Anything short of a confirmed deletion keeps the entry, don't guess.
		if !gone.gone(ctx, issueID) {
			checked[issueID] = true
			continue
		}
		checked[issueID] = false
		deleted[issueID] = true
		if pruneErr := h.repo.PruneEntriesForDeletedIssue(ctx, issueID, today); pruneErr != nil {
			slog.ErrorContext(ctx, "Ticket was deleted in YouTrack but its Day Track entries could not be removed", "ticket", issueID, "error", pruneErr)
		} else {
			slog.InfoContext(ctx, "Ticket deleted in YouTrack, removed its Day Track entries for today", "ticket", issueID)
		}
	}
	if len(deleted) == 0 {
		return entries
	}
	out := entries[:0]
	for _, e := range entries {
		if e.YoutrackIssueID != nil && deleted[*e.YoutrackIssueID] {
			continue
		}
		out = append(out, e)
	}
	return out
}

func dtJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// ── AI Summarize ──────────────────────────────────────────────────────────────

type summarizeRequest struct {
	DateLabel string `json:"date_label"`
	Lines     []struct {
		Category string `json:"category"`
		Name     string `json:"name"`
		Duration string `json:"duration"`
		Notes    string `json:"notes"`
	} `json:"lines"`
}

// Summarize calls Groq to produce a natural-language standup summary from DayTrack entries.
// Ticket entries (marked is_ticket=true on the frontend) are passed through unchanged.
func (h *DayTrackHandler) Summarize(w http.ResponseWriter, r *http.Request) {
	var req summarizeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if len(req.Lines) == 0 {
		dtJSON(w, map[string]string{"summary": ""})
		return
	}

	groqKey := os.Getenv("GROQ_API_KEY")
	if groqKey == "" {
		http.Error(w, "AI not configured (GROQ_API_KEY missing)", http.StatusServiceUnavailable)
		return
	}

	// Build a compact bullet list for the prompt
	var sb strings.Builder
	for _, l := range req.Lines {
		sb.WriteString("- [")
		sb.WriteString(l.Category)
		sb.WriteString("] ")
		sb.WriteString(l.Name)
		if l.Duration != "" {
			sb.WriteString(" (")
			sb.WriteString(l.Duration)
			sb.WriteString(")")
		}
		if l.Notes != "" {
			sb.WriteString(" — ")
			sb.WriteString(l.Notes)
		}
		sb.WriteString("\n")
	}

	systemPrompt := `You are a work log editor. Fix grammar and clarity only — do NOT change structure, tone, or length.

RULES (non-negotiable):
- Every input bullet → exactly one output bullet starting with "- "
- NEVER merge two bullets into one. NEVER split one bullet into two.
- NEVER write paragraphs. NEVER add intros or closing lines.
- Keep entries SHORT and direct — 1 line per bullet, no filler words
- Do not add "I" at the start. Keep lowercase action verbs.
- Expand abbreviations: FE→Frontend, BE→Backend, MC→Mission Control, SW/Studio→Studio-Web, UI→UI app
- Omit Sign In, Sign Off, and break entries entirely

TONE — casual and direct (not formal):
  BAD:  "investigated and resolved the Postman running issue on Rohit's laptop"
  GOOD: "fixed Postman issue on Rohit's laptop"

  BAD:  "gave a KT session to Rohit on how to create a JSON collection in Postman"
  GOOD: "gave KT to Rohit on creating JSON collection in Postman"

  BAD:  "tested and validated SCORM scraping behaviour on the DEV environment"
  GOOD: "tested SCORM scraping on DEV"

EXAMPLE (input → output, bullet-for-bullet):
Input:
- [Testing] Tested SCORM scraping on DEV and STAGE
- [Testing] ARD-1700: Verified publish flow on Studio-Web
- [Meetings] KT to Rohit on Voiden

Output:
- tested SCORM scraping on DEV and STAGE
- verified publish flow on Studio-Web (ARD-1700)
- gave KT to Rohit on Voiden

Output only the bullets — nothing else.`

	userPrompt := "Work entries for " + req.DateLabel + ":\n" + sb.String() + "\nOutput one bullet per entry:"

	body, err := callGroqChat(r.Context(), groqKey, "llama-3.3-70b-versatile", systemPrompt, userPrompt)
	if err != nil {
		http.Error(w, "AI call failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	dtJSON(w, map[string]string{"summary": body})
}

func callGroqChat(ctx context.Context, apiKey, model, system, user string, maxTokens ...int) (string, error) {
	tokens := 1024
	if len(maxTokens) > 0 && maxTokens[0] > 0 {
		tokens = maxTokens[0]
	}
	payload := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
		"stream":      false,
		"temperature": 0,
		"max_tokens":  tokens,
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var res struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return "", err
	}
	if res.Error != nil {
		return "", fmt.Errorf("%s", res.Error.Message)
	}
	if len(res.Choices) == 0 {
		return "", fmt.Errorf("no choices returned")
	}
	return strings.TrimSpace(res.Choices[0].Message.Content), nil
}

// ── Entries ───────────────────────────────────────────────────────────────────

func (h *DayTrackHandler) GetEntries(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	date := r.URL.Query().Get("date")
	if date == "" {
		http.Error(w, "date required", http.StatusBadRequest)
		return
	}
	entries, err := h.repo.GetEntries(r.Context(), userID, date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	entries = h.pruneDeletedYouTrackEntries(r.Context(), userID, entries)
	dtJSON(w, entries)
}

func (h *DayTrackHandler) CreateEntry(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	var body struct {
		Date            string  `json:"entry_date"`
		Name            string  `json:"name"`
		Category        string  `json:"category"`
		StartTime       string  `json:"start_time"`
		EndTime         string  `json:"end_time"`
		DurationMins    *int    `json:"duration_mins"`
		Notes           string  `json:"notes"`
		Status          string  `json:"status"`
		ParentEntryID   *string `json:"parent_entry_id"`
		EntrySource     string  `json:"entry_source"`
		ExternalRef     string  `json:"external_ref"`
		YoutrackIssueID *string `json:"youtrack_issue_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if body.Name == "" || body.Date == "" {
		http.Error(w, "name and entry_date required", http.StatusBadRequest)
		return
	}
	if body.Category == "" {
		body.Category = "General"
	}
	if body.Status == "" {
		body.Status = "done"
	}
	// Validate subtask start time is not earlier than parent start time
	if body.ParentEntryID != nil {
		parent, err := h.repo.GetEntryByID(r.Context(), *body.ParentEntryID, userID)
		if err == nil && parent != nil && parent.StartTime != "" && body.StartTime != "" {
			if timeToMins(body.StartTime) < timeToMins(parent.StartTime) {
				http.Error(w, "subtask start time cannot be earlier than parent start time", http.StatusBadRequest)
				return
			}
		}
	}
	// A reopened ticket comes back with a ref Today's Log already holds from the first time it
	// was finished. Keep the source and ticket link but drop the ref, or the insert saves nothing.
	if body.ExternalRef != "" {
		taken, err := h.repo.EntryExistsByExternalRef(r.Context(), userID, body.ExternalRef)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if taken {
			body.ExternalRef = ""
		}
	}
	// Preserves YouTrack lineage when a planned/carried item is resumed (started) back
	// into Today's Log, so a second carry-forward still recognizes it as YouTrack-sourced.
	entry, err := h.repo.CreateEntrySourced(r.Context(), userID, body.Date, body.Name, body.Category,
		body.StartTime, body.EndTime, body.DurationMins, body.Notes, body.Status, body.ParentEntryID,
		body.EntrySource, body.ExternalRef)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if entry != nil && body.YoutrackIssueID != nil && *body.YoutrackIssueID != "" {
		if err := h.repo.SetYoutrackIssueID(r.Context(), entry.ID, *body.YoutrackIssueID); err != nil {
			log.Printf("[DayTrack] failed to stamp youtrack_issue_id on resumed entry: %v", err)
		} else {
			entry.YoutrackIssueID = body.YoutrackIssueID
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(entry)
}

func (h *DayTrackHandler) UpdateEntry(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	id := mux.Vars(r)["id"]
	var body struct {
		Name         string `json:"name"`
		Category     string `json:"category"`
		StartTime    string `json:"start_time"`
		EndTime      string `json:"end_time"`
		DurationMins *int   `json:"duration_mins"`
		Notes        string `json:"notes"`
		Status       string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	entry, err := h.repo.UpdateEntry(r.Context(), id, userID, body.Name, body.Category, body.StartTime, body.EndTime, body.DurationMins, body.Notes, body.Status)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	dtJSON(w, entry)
}

func (h *DayTrackHandler) DeleteEntry(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	id := mux.Vars(r)["id"]
	if err := h.repo.DeleteEntry(r.Context(), id, userID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *DayTrackHandler) GetEntriesRange(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")
	if start == "" || end == "" {
		http.Error(w, "start and end required", http.StatusBadRequest)
		return
	}
	entries, err := h.repo.GetEntriesRange(r.Context(), userID, start, end)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	entries = h.pruneDeletedYouTrackEntries(r.Context(), userID, entries)
	dtJSON(w, entries)
}

// ── Planned ───────────────────────────────────────────────────────────────────

func (h *DayTrackHandler) GetPlanned(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	date := r.URL.Query().Get("date")
	if date == "" {
		http.Error(w, "date required", http.StatusBadRequest)
		return
	}
	items, err := h.repo.GetPlanned(r.Context(), userID, date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	dtJSON(w, items)
}

func (h *DayTrackHandler) CreatePlanned(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	var body struct {
		Date            string  `json:"entry_date"`
		Name            string  `json:"name"`
		Category        string  `json:"category"`
		ScheduledTime   string  `json:"scheduled_time"`
		StartTime       string  `json:"start_time"`
		EndTime         string  `json:"end_time"`
		WhenType        string  `json:"when_type"`
		Notes           string  `json:"notes"`
		Status          string  `json:"status"`
		EntrySource     string  `json:"entry_source"`
		ExternalRef     string  `json:"external_ref"`
		YoutrackIssueID *string `json:"youtrack_issue_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if body.Name == "" || body.Date == "" {
		http.Error(w, "name and entry_date required", http.StatusBadRequest)
		return
	}
	if body.Category == "" {
		body.Category = "General"
	}
	if body.WhenType == "" {
		body.WhenType = "today"
	}
	if body.Status == "" {
		body.Status = "planned"
	}
	// Same as CreateEntry: a ref Planned already holds would make the insert save nothing.
	if body.ExternalRef != "" {
		taken, err := h.repo.PlannedExistsByExternalRef(r.Context(), userID, body.ExternalRef)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if taken {
			body.ExternalRef = ""
		}
	}
	item, err := h.repo.CreatePlanned(r.Context(), userID, body.Date, body.Name, body.Category, body.ScheduledTime, body.StartTime, body.EndTime, body.WhenType, body.Notes, body.Status, body.EntrySource, body.ExternalRef, body.YoutrackIssueID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)
}

func (h *DayTrackHandler) UpdatePlanned(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	id := mux.Vars(r)["id"]
	var body struct {
		Name          string `json:"name"`
		Category      string `json:"category"`
		ScheduledTime string `json:"scheduled_time"`
		StartTime     string `json:"start_time"`
		EndTime       string `json:"end_time"`
		WhenType      string `json:"when_type"`
		Notes         string `json:"notes"`
		Status        string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	item, err := h.repo.UpdatePlanned(r.Context(), id, userID, body.Name, body.Category, body.ScheduledTime, body.StartTime, body.EndTime, body.WhenType, body.Notes, body.Status)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	dtJSON(w, item)
}

func (h *DayTrackHandler) DeletePlanned(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	id := mux.Vars(r)["id"]
	if err := h.repo.DeletePlanned(r.Context(), id, userID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── Suggestions ──────────────────────────────────────────────────────────────

func (h *DayTrackHandler) GetSuggestions(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	names, err := h.repo.GetSuggestions(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	dtJSON(w, names)
}

// ── Categories ────────────────────────────────────────────────────────────────

func (h *DayTrackHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	cats, err := h.repo.GetCategories(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if cats == nil {
		cats = []database.DayTrackCategory{}
	}
	dtJSON(w, cats)
}

func (h *DayTrackHandler) AddCategory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	var body struct {
		Name string `json:"name"`
		Icon string `json:"icon"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(body.Name)
	icon := strings.TrimSpace(body.Icon)
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}
	if icon == "" || !isAllowedCategoryEmoji(icon) {
		http.Error(w, "a valid icon is required", http.StatusBadRequest)
		return
	}
	if err := h.repo.AddCategory(r.Context(), userID, name, icon); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(database.DayTrackCategory{Name: name, Icon: icon})
}

func (h *DayTrackHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	name := mux.Vars(r)["name"]
	if err := h.repo.DeleteCategory(r.Context(), userID, name); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// daytracBuildSlackSections builds structured sections from DayTrack entries for Slack posting.
// Uses original category names as-is and correctly separates yt-tested entries into "Tickets Tested".
// Subtasks are rendered as indented nested bullets (◦) under their parent. customIcons maps a
// custom category's lowercased name to its user-chosen emoji, so every section header carries an
// icon — the built-in categories the same way regardless of who's viewing (defaultCategoryEmoji).
func daytracBuildSlackSections(entries []database.DayTrackEntry, displayName string, customIcons map[string]string) PersonUpdate {
	skipCat := map[string]bool{
		"sign in": true, "sign off": true, "signing in": true, "signing off": true,
		"time on": true, "time off": true, "time on/off": true,
		"break": true, "breaks": true,
	}

	// Build parent → subtasks lookup first
	subtaskMap := map[string][]database.DayTrackEntry{}
	for _, e := range entries {
		if e.ParentEntryID != nil && *e.ParentEntryID != "" {
			subtaskMap[*e.ParentEntryID] = append(subtaskMap[*e.ParentEntryID], e)
		}
	}

	sectionMap := map[string][]string{}
	var order []string

	for _, e := range entries {
		if e.ParentEntryID != nil && *e.ParentEntryID != "" {
			continue // rendered under parent below
		}
		cat := strings.ToLower(strings.TrimSpace(e.Category))
		if skipCat[cat] {
			continue
		}

		// Grouped by status, not category: an unfinished (active) item belongs in
		// "In Progress" regardless of what category it's tagged with, and it moves
		// itself into that category's normal section the moment it's actually marked
		// done — no manual re-tagging needed, and carrying it to another day doesn't
		// leave it stuck looking like a permanent "In Progress" category.
		sec := e.Category
		if e.Status == "active" {
			sec = "In Progress"
		} else if strings.HasPrefix(e.ExternalRef, "yt-tested-") {
			sec = "Tickets Tested"
		} else if sec == "Tickets" {
			sec = "Tickets Created" // legacy category name from older YouTrack sync
		}

		if _, seen := sectionMap[sec]; !seen {
			order = append(order, sec)
		}

		item := e.Name
		if e.Notes != "" {
			item += " (" + e.Notes + ")" // no em dash in anything people read
		}
		// Append subtasks as indented nested bullets
		for _, sub := range subtaskMap[e.ID] {
			subLine := "\n    ◦ " + sub.Name
			if sub.Notes != "" {
				subLine += " (" + sub.Notes + ")"
			}
			item += subLine
		}
		sectionMap[sec] = append(sectionMap[sec], item)
	}

	var sections []UpdateSection
	for _, label := range order {
		if len(sectionMap[label]) > 0 {
			icon := categoryEmoji(label, customIcons)
			sections = append(sections, UpdateSection{Label: icon + " " + label, Items: sectionMap[label]})
		}
	}
	return PersonUpdate{DisplayName: displayName, Sections: sections}
}

// errDayTrackNoEntries means there's nothing reportable for that user+date — not a failure,
// just nothing to send (e.g. the auto-send job hits a day with no entries yet).
var errDayTrackNoEntries = errors.New("no entries for date")

// buildDayTrackReportText assembles the exact text that gets posted to Slack for userID+date —
// used both by postDayTrackUpdate (the real send) and the read-only preview endpoint, so the two
// can never drift: whatever the preview/copy button shows is guaranteed to be what gets sent.
func (h *DayTrackHandler) buildDayTrackReportText(ctx context.Context, userID, date, displayName string) (string, error) {
	entries, err := h.repo.GetEntries(ctx, userID, date)
	if err != nil {
		return "", err
	}
	entries = h.pruneDeletedYouTrackEntries(ctx, userID, entries)
	// The query sorts times as text ("9:00 AM" after "5:00 PM"), so put the report in clock order.
	mcpSortEntries(entries)

	customIcons := map[string]string{}
	if cats, cErr := h.repo.GetCategories(ctx, userID); cErr == nil {
		for _, c := range cats {
			customIcons[strings.ToLower(strings.TrimSpace(c.Name))] = c.Icon
		}
	}

	ownerUpdate := daytracBuildSlackSections(entries, "", customIcons)

	// In-progress work (manual, via the "still in progress" checkbox, or auto-pulled
	// from YouTrack) lives in Planned & Carry Over, not Today's Log — Today's Log only
	// ever holds finished work. It still belongs in the report's In Progress section
	// so open work isn't silently missing just because nobody's marked it done yet.
	// Plain "planned"/"carry" items (not yet started) are intentionally excluded.
	if planned, plErr := h.repo.GetPlanned(ctx, userID, date); plErr == nil {
		var inProgressItems []string
		for _, p := range planned {
			if p.Status != "in_progress" {
				continue
			}
			item := p.Name
			if p.Notes != "" {
				item += " (" + p.Notes + ")"
			}
			inProgressItems = append(inProgressItems, item)
		}
		if len(inProgressItems) > 0 {
			inProgressLabel := categoryEmoji("in progress", customIcons) + " In Progress"
			merged := false
			for i, sec := range ownerUpdate.Sections {
				if sec.Label == inProgressLabel {
					ownerUpdate.Sections[i].Items = append(ownerUpdate.Sections[i].Items, inProgressItems...)
					merged = true
					break
				}
			}
			if !merged {
				ownerUpdate.Sections = append([]UpdateSection{{Label: inProgressLabel, Items: inProgressItems}}, ownerUpdate.Sections...)
			}
		}
	}

	ownerUpdate.IsOwner = true
	if len(ownerUpdate.Sections) == 0 {
		return "", errDayTrackNoEntries
	}

	dateParsed, _ := time.Parse("2006-01-02", date)
	header := fmt.Sprintf("*%s*\n%s\n\n", displayName, dateParsed.Format("Mon, Jan 2"))
	return header + standupFormatMrkdwn([]PersonUpdate{ownerUpdate}), nil
}

// dayTrackPostLocks holds one mutex per "user|date" (a few bytes each, one per day posted).
var dayTrackPostLocks sync.Map

// lockDayTrackPost takes the send lock for userID+date and returns its unlock func.
func lockDayTrackPost(userID, date string) func() {
	m, _ := dayTrackPostLocks.LoadOrStore(userID+"|"+date, &sync.Mutex{})
	mu := m.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

// postDayTrackUpdate builds the Slack report for userID+date and posts it — or edits the
// existing post for that date in place. Shared by the manual "Post to Slack" button and the
// daily auto-send scheduler so both paths always send the exact same thing.
func (h *DayTrackHandler) postDayTrackUpdate(ctx context.Context, userID, date, destChannelID, displayName string) (updated bool, err error) {
	// One send at a time per user+date: a double-click, or the manual button overlapping the
	// 11:50 PM auto-send, would otherwise both see "nothing posted yet" and post every part twice.
	defer lockDayTrackPost(userID, date)()

	// A long report is several Slack calls. If the browser tab closes midway, finish and
	// record what was posted anyway — a cancelled request would leave a half-posted report
	// the next send can't find and would post again from the top.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
	defer cancel()

	text, err := h.buildDayTrackReportText(ctx, userID, date, displayName)
	if err != nil {
		return false, err
	}
	slackSvc := slacksvc.NewService()

	// Post once per (user, date); every later send for the same date edits that same
	// message in place instead of spamming a new one, so the channel always reflects
	// this day's latest entries under a single message.
	// A report longer than Slack's per-message limit goes out as consecutive "(continued)"
	// messages, so one date can own several Slack messages — all edited together.
	var existingTS []string
	if existing, _ := h.repo.GetDailyPost(ctx, userID, date); existing != nil && existing.ChannelID == destChannelID {
		existingTS = existing.AllTS()
	}

	tss, err := slackSvc.SyncMessageParts(ctx, userID, destChannelID, "daytrack", existingTS, text)
	// Record whatever is in Slack even when a later part failed, so the next send edits
	// those messages instead of posting the report again.
	if saveErr := h.repo.SavePostedParts(ctx, userID, date, destChannelID, tss); saveErr != nil {
		log.Printf("[DayTrack] failed to record daily post: %v", saveErr)
	}
	if err != nil {
		if len(tss) > 0 && len(slacksvc.SplitLongText(text)) > 1 {
			err = fmt.Errorf("Slack failed partway through the report (%w). Press Update to finish it", err)
		}
		return false, err
	}
	return len(existingTS) > 0, nil
}

// PostToSlack formats DayTrack entries for a given date and posts to the configured destination channel.
func (h *DayTrackHandler) PostToSlack(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	cfg, err := h.repo.GetSlackConfig(r.Context(), user.ID)
	if err != nil || cfg.DestChannelID == "" {
		http.Error(w, "no destination channel configured", http.StatusBadRequest)
		return
	}
	var reqBody struct {
		Date string `json:"date"`
	}
	_ = json.NewDecoder(r.Body).Decode(&reqBody)
	date := strings.TrimSpace(reqBody.Date)
	if date == "" {
		date = mcpDayTrackClockFor(r.Context(), user.ID).Today // the user's today, not the server's UTC date
	}
	displayName := user.Name
	if dbUser, err2 := h.userRepo.GetByID(r.Context(), user.ID); err2 == nil && dbUser.Name != "" {
		displayName = dbUser.Name
	}

	updated, err := h.postDayTrackUpdate(r.Context(), user.ID, date, cfg.DestChannelID, displayName)
	if err != nil {
		if errors.Is(err, errDayTrackNoEntries) {
			http.Error(w, "no entries for "+date, http.StatusBadRequest)
			return
		}
		http.Error(w, "failed to post: "+err.Error(), http.StatusInternalServerError)
		return
	}
	dtJSON(w, map[string]interface{}{"ok": true, "updated": updated})
}

// GetSlackPreview returns the exact text that "Post to Slack" would send for a given date,
// without posting it — the single source of truth the frontend uses for the Copy DayTrack
// button and the on-screen summary, so what's shown/copied always matches what's actually sent.
func (h *DayTrackHandler) GetSlackPreview(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	if date == "" {
		date = mcpDayTrackClockFor(r.Context(), user.ID).Today // the user's today, not the server's UTC date
	}
	displayName := user.Name
	if dbUser, err2 := h.userRepo.GetByID(r.Context(), user.ID); err2 == nil && dbUser.Name != "" {
		displayName = dbUser.Name
	}

	text, err := h.buildDayTrackReportText(r.Context(), user.ID, date, displayName)
	if err != nil {
		if errors.Is(err, errDayTrackNoEntries) {
			dtJSON(w, map[string]interface{}{"text": "", "empty": true})
			return
		}
		http.Error(w, "failed to build preview: "+err.Error(), http.StatusInternalServerError)
		return
	}
	dtJSON(w, map[string]interface{}{"text": text, "empty": false})
}

// GetAllowedCategoryEmoji returns the curated emoji allow-list for custom categories, so the
// frontend picker and the backend validation are always driven by the same single list.
func (h *DayTrackHandler) GetAllowedCategoryEmoji(w http.ResponseWriter, r *http.Request) {
	icons := make([]string, 0, len(allowedCustomCategoryEmoji))
	for icon := range allowedCustomCategoryEmoji {
		icons = append(icons, icon)
	}
	sort.Strings(icons)
	dtJSON(w, icons)
}

// GetSlackPostStatus reports whether today's (or the given date's) DayTrack update has
// already been posted to Slack, so the frontend can show "Posted" vs "Post to Slack" and
// swap the button to an edit-in-place action.
func (h *DayTrackHandler) GetSlackPostStatus(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	if date == "" {
		date = mcpDayTrackClockFor(r.Context(), user.ID).Today // the user's today, not the server's UTC date
	}
	post, err := h.repo.GetDailyPost(r.Context(), user.ID, date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if post == nil {
		dtJSON(w, map[string]interface{}{"posted": false})
		return
	}
	dtJSON(w, map[string]interface{}{
		"posted":     true,
		"posted_at":  post.PostedAt,
		"updated_at": post.UpdatedAt,
	})
}

// DeleteSlackPost deletes the Slack message posted for a given date (manually or via
// auto-send) and clears the daily-post record, so a mistaken send can be undone and the
// next "Post to Slack" starts a fresh message instead of trying to edit the deleted one.
func (h *DayTrackHandler) DeleteSlackPost(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	if date == "" {
		date = mcpDayTrackClockFor(r.Context(), user.ID).Today // the user's today, not the server's UTC date
	}
	post, err := h.repo.GetDailyPost(r.Context(), user.ID, date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if post == nil {
		http.Error(w, "no post found for "+date, http.StatusBadRequest)
		return
	}
	slackSvc := slacksvc.NewService()
	for _, ts := range post.AllTS() {
		if err := slackSvc.DeleteMessage(r.Context(), user.ID, post.ChannelID, ts); err != nil {
			// If a message is already gone from Slack (deleted manually, or too old to
			// delete), our own record is just stale — carry on and clear it instead of
			// leaving the user stuck with a permanently-failing delete button.
			if !strings.Contains(err.Error(), "message_not_found") {
				http.Error(w, "failed to delete from Slack: "+err.Error(), http.StatusInternalServerError)
				return
			}
			log.Printf("[DayTrack] Slack message %s already gone for user %s date %s, clearing local record", ts, user.ID, date)
		}
	}
	if err := h.repo.DeleteDailyPost(r.Context(), user.ID, date); err != nil {
		log.Printf("[DayTrack] failed to clear daily post record: %v", err)
	}
	dtJSON(w, map[string]bool{"ok": true})
}

// ── Daily auto-send scheduler ─────────────────────────────────────────────────

// autoSendHour/autoSendMinute are hardcoded (11:50 PM in each user's own Day Track timezone)
// and deliberately not user-configurable: only whether auto-send is on is exposed on the page.
const (
	autoSendHour   = 23
	autoSendMinute = 50
)

// autoSendDue reports whether it is the auto-send minute in tz at now, and that local date.
// An unknown timezone falls back to Asia/Kolkata, the Day Track default.
func autoSendDue(now time.Time, tz string) (string, bool) {
	loc, err := time.LoadLocation(tz)
	if err != nil || tz == "" {
		loc, _ = time.LoadLocation(mcpDayTrackDefaultTZ)
	}
	if loc == nil {
		loc = time.UTC
	}
	local := now.In(loc)
	return local.Format("2006-01-02"), local.Hour() == autoSendHour && local.Minute() == autoSendMinute
}

// autoSendJob is one user's report to send, for their own local date.
type autoSendJob struct {
	cfg  database.AutoSendConfig
	date string
}

// RunDayTrackAutoSendScheduler starts a background goroutine that, once a day at 11:50 PM in
// each opted-in user's own timezone, posts their DayTrack update for their today to their
// configured Slack channel, refreshed against YouTrack first (same prune the page does on
// load) so the auto-sent update matches what a manual click would send, and always scoped
// to that user's today only, never a leftover previous day or a future one.
func RunDayTrackAutoSendScheduler(h *DayTrackHandler) {
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		lastSent := map[string]string{} // user -> local date already sent, so one minute can't send twice
		for range ticker.C {
			logging.Tick("daytrack_auto_send_check", func(ctx context.Context) {
				listCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
				configs, err := h.repo.GetAllAutoSendConfigs(listCtx)
				cancel()
				if err != nil {
					slog.ErrorContext(ctx, "Day Track auto-send could not load who to send for, nobody gets a report this minute", "error", err)
					return
				}
				now := time.Now()
				var due []autoSendJob
				for _, cfg := range configs {
					if date, ok := autoSendDue(now, cfg.Timezone); ok && lastSent[cfg.UserID] != date {
						lastSent[cfg.UserID] = date
						due = append(due, autoSendJob{cfg, date})
					}
				}
				if len(due) > 0 {
					logging.Job("daytrack_auto_send", func(ctx context.Context) { runDayTrackAutoSend(ctx, h, due) })
				}
			})
		}
	}()
}

func runDayTrackAutoSend(parent context.Context, h *DayTrackHandler, jobs []autoSendJob) {
	for _, job := range jobs {
		cfg, date := job.cfg, job.date
		ctx, cancel := context.WithTimeout(parent, 90*time.Second)
		displayName := ""
		if dbUser, err := h.userRepo.GetByID(ctx, cfg.UserID); err == nil {
			displayName = dbUser.Name
		}

		// Pull in newly created / tested / dev-moved / currently-in-progress tickets first —
		// the same YouTrack sync the manual sync-icon button runs — so the auto-sent update
		// includes today's latest ticket activity, not just whatever was already logged.
		if h.ytHandler != nil {
			if added, _, tested, dev, inProgress, err := h.ytHandler.scanYouTrackTicketsForUser(ctx, cfg.UserID, date); err != nil {
				slog.WarnContext(ctx, "Day Track auto-send could not refresh from YouTrack, the report may miss new ticket activity", "person", displayName, "error", err)
			} else if added+tested+dev+inProgress > 0 {
				slog.InfoContext(ctx, "Day Track auto-send pulled in new ticket activity", "person", displayName,
					"created", added, "tested", tested, "dev", dev, "in_progress", inProgress)
			}
		}

		if _, err := h.postDayTrackUpdate(ctx, cfg.UserID, date, cfg.DestChannelID, displayName); err != nil {
			if !errors.Is(err, errDayTrackNoEntries) {
				slog.ErrorContext(ctx, "Day Track auto-send failed, the report did not reach Slack", "person", displayName, "date", date, "error", err)
			}
		} else {
			slog.InfoContext(ctx, "Day Track auto-sent to Slack", "person", displayName, "date", date, "timezone", cfg.Timezone)
		}
		cancel()
	}
}
