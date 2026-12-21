package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dhindsa/project-management/internal/database"
	youtrack "github.com/dhindsa/project-management/internal/services/youtrack"
)

func TestTicketHistoryPayload(t *testing.T) {
	h := func(v float64) *float64 { return &v }
	at := func(s string) time.Time { tm, _ := time.Parse(time.RFC3339, s); return tm }
	logs := []database.IssueStateLog{ // ARD-3076 as recorded
		{FromState: "To Do", ToState: "In Progress", MovedBy: "Suryansh", TransitionedAt: at("2026-10-19T08:22:15Z")},
		{FromState: "In Progress", ToState: "Dev", MovedBy: "Suryansh", TransitionedAt: at("2026-10-19T11:31:06Z"), DurationInPrevStateHours: h(3.1512)},
		{FromState: "Dev", ToState: "Ready for Stage", MovedBy: "Jagmeet Singh", TransitionedAt: at("2026-10-21T14:14:37Z"), DurationInPrevStateHours: h(50.73)},
	}
	out := ticketHistoryPayload(logs, 50)
	moves := out["history"].([]map[string]interface{})
	if len(moves) != 3 {
		t.Fatalf("moves = %d", len(moves))
	}
	if moves[1]["from"] != "In Progress" || moves[1]["to"] != "Dev" || moves[1]["moved_by"] != "Suryansh" || moves[1]["at"] != "2026-10-19T11:31:06Z" || moves[1]["hours_in_previous"] != 3.2 {
		t.Errorf("move 2 = %+v", moves[1])
	}
	if _, ok := moves[0]["hours_in_previous"]; ok {
		t.Error("first move has no previous duration")
	}
	if out["status_changed_by"] != "Jagmeet Singh" || out["status_changed_at"] != "2026-10-21T14:14:37Z" {
		t.Errorf("latest change = %v at %v", out["status_changed_by"], out["status_changed_at"])
	}

	// Limit keeps the newest moves, oldest first, and says how many were dropped
	cut := ticketHistoryPayload(logs, 2)
	cm := cut["history"].([]map[string]interface{})
	if len(cm) != 2 || cm[0]["to"] != "Dev" || cut["history_note"] == nil {
		t.Errorf("limited history = %+v note=%v", cm, cut["history_note"])
	}

	empty := ticketHistoryPayload(nil, 50)
	if empty["history_note"] == nil || len(empty["history"].([]interface{})) != 0 {
		t.Errorf("empty history = %+v", empty)
	}
}

// Fake YouTrack that shows only project ARD, with ARD-1's activity log.
func fakeHistoryYouTrack(t *testing.T) *youtrack.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/admin/projects":
			_, _ = w.Write([]byte(`[{"id":"0-2","name":"Ardoise","shortName":"ARD"}]`))
		case "/api/issues/ARD-1/activitiesPage":
			_, _ = w.Write([]byte(`{"activities":[
				{"timestamp":1792398135733,"author":{"fullName":"Suryansh"},"field":{"presentation":"State"},"removed":[{"name":"To Do"}],"added":[{"name":"In Progress"}]},
				{"timestamp":1792398200000,"author":{"fullName":"Suryansh"},"field":{"presentation":"Priority"},"removed":[{"name":"P1"}],"added":[{"name":"P0"}]},
				{"timestamp":1792409466686,"author":{"login":"jagmeet"},"field":{"presentation":"State"},"removed":[{"name":"In Progress"}],"added":[{"name":"Dev"}]}]}`))
		case "/api/issues/ARD-2/activitiesPage":
			_, _ = w.Write([]byte(`{"activities":[]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return youtrack.NewClient(srv.URL, "token", "ARD")
}

func TestLoadTicketHistoryReadsYouTrackActivityLog(t *testing.T) {
	yt, ctx := fakeHistoryYouTrack(t), context.Background()

	out := loadTicketHistory(ctx, yt, "ARD-1", 50)
	moves, _ := out["history"].([]map[string]interface{})
	if len(moves) != 2 {
		t.Fatalf("history = %+v, want the 2 State moves only", out)
	}
	if moves[0]["from"] != "To Do" || moves[0]["to"] != "In Progress" || moves[0]["at"] != "2026-10-19T08:22:15Z" {
		t.Errorf("first move = %+v, want To Do to In Progress", moves[0])
	}
	if moves[1]["from"] != "In Progress" || moves[1]["hours_in_previous"] != 3.1 || out["status_changed_by"] != "jagmeet" {
		t.Errorf("second move = %+v, changed by %v", moves[1], out["status_changed_by"])
	}

	if out := loadTicketHistory(ctx, yt, "ARD-2", 50); len(out["history"].([]interface{})) != 0 || out["history_note"] == nil {
		t.Errorf("unmoved ticket = %+v", out)
	}
	// A failed read must say so, never look like a ticket that was not moved
	if out := loadTicketHistory(ctx, yt, "ARD-404", 50); out["history"] != nil || !strings.Contains(out["history_note"].(string), "unavailable") {
		t.Errorf("failed read = %+v", out)
	}
}

func TestYTProjectHint(t *testing.T) {
	yt, ctx := fakeHistoryYouTrack(t), context.Background()
	if hint := ytProjectHint(ctx, yt, "APY"); !strings.Contains(hint, "APY") || !strings.Contains(hint, "ARD") {
		t.Errorf("hidden project hint = %q", hint)
	}
	for _, visible := range []string{"ard", "Ardoise"} {
		if hint := ytProjectHint(ctx, yt, visible); hint != "" {
			t.Errorf("visible project %s must give no hint, got %q", visible, hint)
		}
	}
}

func TestSearchTicketsProjectScope(t *testing.T) {
	yt, _, queries := fakeEpicYouTrack(t)
	t.Setenv("YOUTRACK_BASE_URL", yt.GetBaseURL())
	t.Setenv("YOUTRACK_TOKEN", "token")
	t.Setenv("YOUTRACK_PROJECT_ID", "ARD")
	for _, c := range []struct{ args, want string }{
		{`{"query":"login"}`, "project: ARD login sort by: updated desc"},
		{`{"query":"login","project":" APY "}`, "project: {APY} login sort by: updated desc"},
		{`{"project":"APY"}`, "project: {APY} sort by: updated desc"},
	} {
		*queries = nil
		if r := mcpSearchYoutrackTickets(context.Background(), nil, "", 1, json.RawMessage(c.args)); r.Error != nil {
			t.Fatalf("%s: %+v", c.args, r.Error)
		}
		if len(*queries) != 1 || (*queries)[0] != c.want {
			t.Errorf("%s searched %q, want %q", c.args, *queries, c.want)
		}
	}
	if r := mcpSearchYoutrackTickets(context.Background(), nil, "", 1, json.RawMessage(`{}`)); r.Error == nil {
		t.Error("a search with no filter must be refused")
	}
}
