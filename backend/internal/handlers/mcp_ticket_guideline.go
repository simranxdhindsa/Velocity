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

const (
	implementationHeading = "Implementation comment"
	testHeading           = "Test comment"
)

// commentRuleAdvice tells the assistant what to do when YouTrack's
// "no comment, no move" workflow refuses a state change.
const commentRuleAdvice = "YouTrack's team rule needs a comment on the ticket from the person moving it first (no comment, no move). " +
	"Ask the user for a short comment on what they did, or offer to write one from this session's work. " +
	"Post it with add_youtrack_comment only after the user approves the text, then make the same move again."

// blockedByCommentRule reports whether a YouTrack error came from that workflow.
func blockedByCommentRule(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "no comment, no move")
}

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

// guidelineSection is one labelled part of a handoff comment.
type guidelineSection struct{ label, value string }

// buildGuidelineComment renders a handoff comment under its heading, or
// returns the labels left empty, so a half-filled comment is never posted.
func buildGuidelineComment(heading string, sections []guidelineSection) (string, []string) {
	var missing []string
	var b strings.Builder
	b.WriteString("**" + heading + "**\n")
	for _, s := range sections {
		v := strings.TrimSpace(s.value)
		if v == "" {
			missing = append(missing, s.label)
			continue
		}
		sep := " "
		if strings.Contains(v, "\n") {
			sep = "\n"
		}
		b.WriteString("\n**" + s.label + ":**" + sep + v + "\n")
	}
	return b.String(), missing
}

// postGuidelineComment posts a handoff comment on a ticket as the caller.
func postGuidelineComment(ctx context.Context, userID string, id interface{}, issueID, heading string, sections []guidelineSection) rpcResponse {
	issueID = strings.TrimSpace(issueID)
	if issueID == "" {
		return rpcErr(id, -32602, "invalid arguments: issue_id is required")
	}
	text, missing := buildGuidelineComment(heading, sections)
	if len(missing) > 0 {
		return toolError(id, "Nothing was posted. Missing: "+strings.Join(missing, ", ")+". Ask the user for these (write 'None' when one truly doesn't apply), then call again.")
	}
	yt := mcpYTClient(ctx, userID)
	if yt == nil {
		return toolError(id, "YouTrack not configured. Add your YouTrack integration in Velocity > Integrations")
	}
	prepared, _ := prepareCommentText(ctx, yt, text, true, true)
	if _, err := yt.AddMarkdownComment(ctx, issueID, prepared, nil); err != nil {
		slog.ErrorContext(ctx, "Could not post handoff comment on ticket", "ticket", issueID, "kind", heading, "error", err)
		return toolError(id, fmt.Sprintf("could not post the %s on %s: %v", strings.ToLower(heading), issueID, err))
	}
	slog.InfoContext(ctx, "Handoff comment posted on ticket", "ticket", issueID, "kind", heading)
	url := strings.TrimRight(yt.GetBaseURL(), "/") + "/issue/" + issueID
	return toolOK(id, fmt.Sprintf("Posted the %s on %s.\n%s", strings.ToLower(heading), issueID, url))
}
