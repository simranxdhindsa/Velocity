package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dhindsa/project-management/internal/services/youtrack"
)

// A fake YouTrack: every issue is "not found", and the token can list only the ARD project.
func fakeYouTrack(t *testing.T, projectsOK bool) *youtrack.Client {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/projects") && projectsOK:
			w.Write([]byte(`[{"id":"0-1","name":"Ardoise","shortName":"ARD"}]`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return youtrack.NewClient(srv.URL, "token", "")
}

func TestYTDeletionChecker(t *testing.T) {
	ctx := context.Background()
	c := newYTDeletionChecker(fakeYouTrack(t, true), false)
	if !c.gone(ctx, "ARD-12") {
		t.Error("ARD-12 is not found in a project the token can see, so it is deleted")
	}
	if c.gone(ctx, "SEC-3") {
		t.Error("SEC-3 is in a project the token can't see, so not found proves nothing")
	}
	// Wrong YouTrack address: everything answers not found, including the project list.
	if newYTDeletionChecker(fakeYouTrack(t, false), false).gone(ctx, "ARD-12") {
		t.Error("when the project list can't be read, nothing counts as deleted")
	}
}

func TestAutoSendDue(t *testing.T) {
	at := time.Date(2026, 11, 30, 18, 20, 0, 0, time.UTC) // 11:50 PM in India
	if date, ok := autoSendDue(at, "Asia/Kolkata"); !ok || date != "2026-11-30" {
		t.Errorf("India at 11:50 PM: got %s %v", date, ok)
	}
	if _, ok := autoSendDue(at, "Europe/London"); ok {
		t.Error("6:20 PM in London is not send time")
	}
	london := time.Date(2026, 11, 30, 23, 50, 0, 0, time.UTC)
	if date, ok := autoSendDue(london, "Europe/London"); !ok || date != "2026-11-30" {
		t.Errorf("London at 11:50 PM: got %s %v", date, ok)
	}
	if _, ok := autoSendDue(at, "Not/AZone"); !ok {
		t.Error("an unknown timezone falls back to India time")
	}
}

func TestYTDeletionCheckerCachesExisting(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Write([]byte(`{"id":"2-1","idReadable":"ARD-7"}`))
	}))
	t.Cleanup(srv.Close)
	client := youtrack.NewClient(srv.URL, "token", "")
	ytSeenRecently.Delete("ARD-7")
	ctx := context.Background()
	for i := 0; i < 5; i++ { // five page loads and preview refreshes
		if newYTDeletionChecker(client, true).gone(ctx, "ARD-7") {
			t.Fatal("an existing ticket is not deleted")
		}
	}
	if calls != 1 {
		t.Errorf("page loads asked YouTrack %d times for one ticket, want 1", calls)
	}
	newYTDeletionChecker(client, false).gone(ctx, "ARD-7") // the webhook check always asks
	if calls != 2 {
		t.Errorf("the webhook check must ask YouTrack fresh, calls = %d", calls)
	}
}
