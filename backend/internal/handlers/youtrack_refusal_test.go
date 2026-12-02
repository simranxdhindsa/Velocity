package handlers

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestYouTrackRefusal(t *testing.T) {
	// The exact error YouTrack returned for ARD-3331.
	rule := errors.New(`YouTrack API error: status 400 - {"error":"Assertion failed","error_description":"Add a comment on ARD-3331 about what you built before moving it to Dev. Team rule: no comment, no move.","error_type":"workflow"}`)
	if got := youtrackRefusal(rule); !strings.HasPrefix(got, "Add a comment on ARD-3331") {
		t.Errorf("rule: got %q", got)
	}
	if got := youtrackRefusal(errors.New(`status 404 - {"error":"Not found","error_type":"other"}`)); got != "" {
		t.Errorf("non-workflow error: got %q", got)
	}
	if youtrackRefusal(errors.New("connection reset")) != "" || youtrackRefusal(nil) != "" {
		t.Error("plain errors must give nothing")
	}
	w := httptest.NewRecorder()
	if !writeYouTrackRefusal(w, httptest.NewRequest("PATCH", "/x", nil), "ARD-3331", rule) || w.Code != 422 || !strings.Contains(w.Body.String(), `"message":"Add a comment`) {
		t.Errorf("response: %d %s", w.Code, w.Body.String())
	}
}
