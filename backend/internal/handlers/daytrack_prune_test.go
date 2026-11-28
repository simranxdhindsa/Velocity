package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
	c := newYTDeletionChecker(fakeYouTrack(t, true))
	if !c.gone(ctx, "ARD-12") {
		t.Error("ARD-12 is not found in a project the token can see, so it is deleted")
	}
	if c.gone(ctx, "SEC-3") {
		t.Error("SEC-3 is in a project the token can't see, so not found proves nothing")
	}
	// Wrong YouTrack address: everything answers not found, including the project list.
	if newYTDeletionChecker(fakeYouTrack(t, false)).gone(ctx, "ARD-12") {
		t.Error("when the project list can't be read, nothing counts as deleted")
	}
}
