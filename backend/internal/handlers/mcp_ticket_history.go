package handlers

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/dhindsa/project-management/internal/database"
	youtrack "github.com/dhindsa/project-management/internal/services/youtrack"
)

const (
	ticketDefaultHistoryLimit = 50
	ticketMaxHistoryLimit     = 300
)

// ticketHistoryPayload turns a ticket's status changes (oldest first) into the
// get_youtrack_ticket `history` fields: every column move with who made it and when,
// keeping the newest `limit` moves (still listed oldest first), plus a summary of the
// latest move. With no changes it returns an empty list and a note saying so.
func ticketHistoryPayload(logs []database.IssueStateLog, limit int) map[string]interface{} {
	if len(logs) == 0 {
		return map[string]interface{}{
			"history":      []interface{}{},
			"history_note": "YouTrack's activity log has no status changes for this ticket.",
		}
	}
	dropped := 0
	if limit > 0 && len(logs) > limit {
		dropped = len(logs) - limit
		logs = logs[dropped:]
	}
	moves := make([]map[string]interface{}, 0, len(logs))
	for _, l := range logs {
		m := map[string]interface{}{
			"from":     l.FromState,
			"to":       l.ToState,
			"moved_by": l.MovedBy,
			"at":       l.TransitionedAt.UTC().Format(time.RFC3339),
		}
		if l.FromState == "" {
			m["from"] = nil // first recorded state, no previous column
		}
		if l.DurationInPrevStateHours != nil {
			m["hours_in_previous"] = math.Round(*l.DurationInPrevStateHours*10) / 10
		}
		moves = append(moves, m)
	}
	last := logs[len(logs)-1]
	out := map[string]interface{}{
		"history":           moves,
		"status_changed_by": last.MovedBy,
		"status_changed_at": last.TransitionedAt.UTC().Format(time.RFC3339),
	}
	if dropped > 0 {
		out["history_note"] = "Older moves omitted: " + strconv.Itoa(dropped) + " earlier status changes not shown (raise history_limit to see them)."
	}
	return out
}

// loadTicketHistory reads a ticket's status changes from YouTrack's activity log. An
// error yields an explanatory note instead of failing the whole tool.
func loadTicketHistory(ctx context.Context, yt *youtrack.Client, issueID string, limit int) map[string]interface{} {
	activities, err := yt.GetIssueActivities(ctx, issueID)
	if err != nil {
		return map[string]interface{}{"history_note": "Status history unavailable: " + err.Error()}
	}
	return ticketHistoryPayload(activitiesToStateLogs(issueID, activities), limit)
}

// ytProjectHint explains a failed read when the cause is a project the YouTrack account
// can't see: YouTrack answers "not found" for those. Returns "" when the project is visible.
func ytProjectHint(ctx context.Context, yt *youtrack.Client, project string) string {
	projects, err := yt.GetProjects(ctx)
	if err != nil || len(projects) == 0 {
		return ""
	}
	visible := make([]string, 0, len(projects))
	for _, p := range projects {
		if strings.EqualFold(p.ShortName, project) || strings.EqualFold(p.Name, project) {
			return ""
		}
		visible = append(visible, p.ShortName)
	}
	return fmt.Sprintf(". Project %s isn't in the list YouTrack gives the account Velocity uses here (%s). It may be archived or not exist, or a YouTrack admin still has to give that account read access.",
		project, strings.Join(visible, ", "))
}
