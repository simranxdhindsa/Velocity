package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
)

// youtrackRefusal returns the reason a YouTrack workflow rule gave for refusing
// a change (e.g. "Add a comment on ARD-1 ... no comment, no move."), or "".
func youtrackRefusal(err error) string {
	if err == nil {
		return ""
	}
	s := err.Error()
	i := strings.Index(s, "{")
	if i < 0 {
		return ""
	}
	var body struct {
		Type string `json:"error_type"`
		Desc string `json:"error_description"`
	}
	if json.Unmarshal([]byte(s[i:]), &body) != nil || body.Type != "workflow" {
		return ""
	}
	return body.Desc
}

// writeYouTrackRefusal answers 422 with the rule's own message when YouTrack's
// workflow refused the change, so the app can show it. False for other errors.
func writeYouTrackRefusal(w http.ResponseWriter, r *http.Request, ticket string, err error) bool {
	reason := youtrackRefusal(err)
	if reason == "" {
		return false
	}
	slog.InfoContext(r.Context(), "YouTrack rule refused a ticket change", "ticket", ticket, "reason", reason)
	writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"message": reason})
	return true
}
