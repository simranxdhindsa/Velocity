package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	youtrack "github.com/dhindsa/project-management/internal/services/youtrack"
)

// The team's YouTrack ticket guideline: every ticket has one of these Types and
// a Priority from the board. The comment-before-move rule lives in the YouTrack
// workflow "handoff-comments", which also blocks moves Velocity makes.
var guidelineTypes = []string{"Feature", "Enhancement", "Bug", "Regression", "Task", "Epic"}

// retiredPriorities stay on the board for old tickets but are no longer set.
var retiredPriorities = []string{"Show-stopper"}

const priorityMeaning = "P levels are client findings, A levels are our own findings, same scale. " +
	"0 hotfix: prod down, data loss, security issue or a client blocked with no workaround, fixed and released the same day. " +
	"1 high: a major feature broken or an important need with no workaround, current sprint. " +
	"2 medium: has a workaround, or normal planned work. 3 low: minor, cosmetic or nice to have, backlog."

// canonicalValue returns the allowed value matching v case-insensitively, or "".
func canonicalValue(v string, allowed []string) string {
	for _, a := range allowed {
		if strings.EqualFold(strings.TrimSpace(v), a) {
			return a
		}
	}
	return ""
}

// checkType normalises the type to the guideline's values. Empty is left alone (edit omits it).
func checkType(typeName *string) string {
	if *typeName == "" {
		return ""
	}
	if c := canonicalValue(*typeName, guidelineTypes); c != "" {
		*typeName = c
		return ""
	}
	return fmt.Sprintf("Type %q is not allowed. Use one of: %s. A hotfix is a Bug or Regression with priority P0 or A0.", *typeName, strings.Join(guidelineTypes, ", "))
}

// usablePriorities is the board's Priority values without the retired ones.
func usablePriorities(board []string) []string {
	var out []string
	for _, p := range board {
		if canonicalValue(p, retiredPriorities) == "" {
			out = append(out, p)
		}
	}
	return out
}

// checkPriority normalises the priority to one of the board's usable values.
// Empty is left alone. With no board values (lookup failed) it is accepted as
// given, since YouTrack itself rejects a value it doesn't have.
func checkPriority(priority *string, board []string) string {
	if *priority == "" || len(board) == 0 {
		return ""
	}
	usable := usablePriorities(board)
	if c := canonicalValue(*priority, usable); c != "" {
		*priority = c
		return ""
	}
	return fmt.Sprintf("Priority %q is not allowed. Use one of: %s. %s", *priority, strings.Join(usable, ", "), priorityMeaning)
}

// boardPriorities reads the Priority field's values from the user's YouTrack project.
func boardPriorities(ctx context.Context, yt *youtrack.Client) []string {
	vals, err := yt.GetPriorities(ctx)
	if err != nil {
		slog.WarnContext(ctx, "Could not read the board's priorities, so the priority was not checked", "error", err)
		return nil
	}
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		out = append(out, v.Name)
	}
	return out
}

// bucketTypeFor picks which catch-all epic a ticket falls under: P0 or A0 work
// is a hotfix, so it goes under Hotfixes whatever its type.
func bucketTypeFor(typeName, priority string) string {
	if (strings.EqualFold(priority, "P0") || strings.EqualFold(priority, "A0")) && !strings.EqualFold(typeName, "Epic") {
		return "hotfix"
	}
	return typeName
}
