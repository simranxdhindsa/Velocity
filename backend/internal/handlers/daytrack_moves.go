package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/dhindsa/project-management/internal/database"
	"github.com/dhindsa/project-management/internal/middleware"
	"github.com/gorilla/mux"
)

// Moves between Today's Log and Planned & Carry Over for the Day Track page. Each one is a
// single transaction (CompletePlanned, CarryEntry), so a failure can't lose the item or leave
// it in both lists the way a separate create and delete could.

func ticketOf(id *string) string {
	if id == nil {
		return ""
	}
	return *id
}

// CompletePlannedItem moves a Planned & Carry Over item into Today's Log as done.
// POST /api/daytrack/planned/{id}/complete
func (h *DayTrackHandler) CompletePlannedItem(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := middleware.GetUserID(ctx)
	var body struct {
		Date         string `json:"entry_date"`
		StartTime    string `json:"start_time"`
		EndTime      string `json:"end_time"`
		DurationMins *int   `json:"duration_mins"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Date == "" {
		http.Error(w, "entry_date required", http.StatusBadRequest)
		return
	}
	item, err := h.repo.FindPlanned(ctx, mux.Vars(r)["id"], userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if item == nil {
		http.Error(w, "that planned item no longer exists", http.StatusNotFound)
		return
	}
	entry, err := h.repo.CompletePlanned(ctx, item, database.DayTrackEntry{
		EntryDate: body.Date, Name: item.Name, Category: item.Category,
		StartTime: body.StartTime, EndTime: body.EndTime, DurationMins: body.DurationMins, Notes: item.Notes,
	})
	if err != nil {
		slog.ErrorContext(ctx, "Day Track item could not be marked done, it stays in Planned", "ticket", ticketOf(item.YoutrackIssueID), "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	slog.InfoContext(ctx, "Day Track item marked done and moved to Today's Log", "ticket", ticketOf(item.YoutrackIssueID), "date", body.Date)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(entry)
}

// CarryTodayEntry moves a Today's Log entry, with its subtasks, into Planned & Carry Over.
// POST /api/daytrack/entries/{id}/carry
func (h *DayTrackHandler) CarryTodayEntry(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := middleware.GetUserID(ctx)
	var body struct {
		Date     string `json:"entry_date"`
		WhenType string `json:"when_type"`
		Status   string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Date == "" {
		http.Error(w, "entry_date required", http.StatusBadRequest)
		return
	}
	if body.WhenType == "" {
		body.WhenType = "tomorrow"
	}
	if body.Status == "" {
		body.Status = "in_progress"
	}
	e, err := h.repo.FindEntry(ctx, mux.Vars(r)["id"], userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if e == nil {
		http.Error(w, "that entry no longer exists", http.StatusNotFound)
		return
	}
	if e.ParentEntryID != nil {
		http.Error(w, "a subtask moves with its parent", http.StatusBadRequest)
		return
	}
	subs, err := h.repo.GetSubtasks(ctx, e.ID, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	moved, err := h.repo.CarryEntry(ctx, e, subs, database.DayTrackPlanned{
		EntryDate: body.Date, Name: e.Name, Category: e.Category, ScheduledTime: e.StartTime,
		StartTime: e.StartTime, EndTime: e.EndTime, WhenType: body.WhenType, Notes: e.Notes, Status: body.Status,
	})
	if err != nil {
		slog.ErrorContext(ctx, "Day Track entry could not be carried, it stays in Today's Log", "ticket", ticketOf(e.YoutrackIssueID), "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	slog.InfoContext(ctx, "Day Track entry carried to Planned", "ticket", ticketOf(e.YoutrackIssueID), "subtasks", len(subs))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(moved)
}
