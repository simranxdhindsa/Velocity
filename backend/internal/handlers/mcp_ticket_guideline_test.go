package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	youtrack "github.com/dhindsa/project-management/internal/services/youtrack"
)

func TestCheckType(t *testing.T) {
	typ := "feature"
	if r := checkType(&typ); r != "" || typ != "Feature" {
		t.Errorf("feature: got %q %q", typ, r)
	}
	typ = "Hotfix"
	if r := checkType(&typ); !strings.Contains(r, "not allowed") {
		t.Errorf("Hotfix: got %q", r)
	}
}

func TestCheckPriorityUsesBoardValues(t *testing.T) {
	board := []string{"Show-stopper", "P0", "P1", "P2", "P3", "A0", "A1", "A2", "A3", "Normal"}
	for in, want := range map[string]string{"p1": "P1", "a2": "A2", "Normal": "Normal"} {
		p := in
		if r := checkPriority(&p, board); r != "" || p != want {
			t.Errorf("%s: got %q %q", in, p, r)
		}
	}
	p := "Show-stopper"
	r := checkPriority(&p, board)
	if !strings.Contains(r, "not allowed") || strings.Contains(r, "Use one of: Show-stopper") || !strings.Contains(r, "A3") {
		t.Errorf("Show-stopper: got %q", r)
	}
	p = "P9"
	if r := checkPriority(&p, board); !strings.Contains(r, "not allowed") {
		t.Errorf("P9: got %q", r)
	}
	p = "Anything"
	if r := checkPriority(&p, nil); r != "" {
		t.Errorf("no board values should accept as given, got %q", r)
	}
}

func TestBucketTypeForP0IsHotfix(t *testing.T) {
	if got := bucketTypeFor("Bug", "P0"); got != "hotfix" {
		t.Errorf("P0 bug: got %q", got)
	}
	if got := bucketTypeFor("Regression", "A0"); got != "hotfix" {
		t.Errorf("A0 regression: got %q", got)
	}
	if got := bucketTypeFor("Bug", "P1"); got != "Bug" {
		t.Errorf("P1 bug: got %q", got)
	}
	if got := bucketTypeFor("Epic", "P0"); got != "Epic" {
		t.Errorf("P0 epic: got %q", got)
	}
	// The Hotfixes catch-all epic still resolves through the existing map.
	epics := []youtrack.Issue{{IDReadable: "ARD-1", Summary: "Hotfixes"}, {IDReadable: "ARD-2", Summary: "Bugs"}}
	if e, reason := epicFor(epics, bucketTypeFor("Bug", "P0"), ""); reason != "" || e.IDReadable != "ARD-1" {
		t.Errorf("P0 bug epic: got %v %q", e, reason)
	}
}

func TestBuildGuidelineCommentFormat(t *testing.T) {
	text, missing := buildGuidelineComment(testHeading, []guidelineSection{
		{"Environment and build", "stage, build 42"},
		{"Test cases", "- Login ✅\n- Logout ❌"},
		{"Result", ""},
	})
	if len(missing) != 1 || missing[0] != "Result" {
		t.Errorf("missing: %v", missing)
	}
	want := "**Test comment**\n\n**Environment and build:** stage, build 42\n\n**Test cases:**\n- Login ✅\n- Logout ❌\n"
	if text != want {
		t.Errorf("text:\n%q\nwant\n%q", text, want)
	}
}

// The refusals run before YouTrack is called, through the real handlers.
func TestGuidelineToolRefusals(t *testing.T) {
	ctx := context.Background()
	call := func(fn mcpToolFunc, args map[string]interface{}) string {
		raw, _ := json.Marshal(args)
		data, _ := json.Marshal(fn(ctx, nil, "nobody", 1, raw))
		return string(data)
	}
	if got := call(mcpCreateYoutrackTicket, map[string]interface{}{"summary": "Add export", "type_name": "Feature"}); !strings.Contains(got, "needs a Type and a Priority") {
		t.Errorf("create without priority: %s", got)
	}
	if got := call(mcpCreateYoutrackTicket, map[string]interface{}{"summary": "Fix login", "type_name": "Hotfix", "priority": "P0"}); !strings.Contains(got, "not allowed") {
		t.Errorf("create with Hotfix type: %s", got)
	}
	if got := call(mcpEditYoutrackTicket, map[string]interface{}{"issue_id": "ARD-1", "type_name": "Hotfix"}); !strings.Contains(got, "ARD-1 was not changed") {
		t.Errorf("edit with Hotfix type: %s", got)
	}
	if got := call(mcpPostImplementationComment, map[string]interface{}{"issue_id": "ARD-1", "what_was_done": "x"}); !strings.Contains(got, "Nothing was posted. Missing: Modules impacted") {
		t.Errorf("implementation comment half filled: %s", got)
	}
	if got := call(mcpPostTestComment, map[string]interface{}{"issue_id": "ARD-1"}); !strings.Contains(got, "Missing: Environment and build") {
		t.Errorf("test comment empty: %s", got)
	}
}

func TestBlockedByCommentRule(t *testing.T) {
	// The exact YouTrack error seen on ARD-3331.
	err := errors.New(`YouTrack API error: status 400 - {"error":"Assertion failed","error_description":"Add a comment on ARD-3331 about what you built before moving it to Dev. Team rule: no comment, no move."}`)
	if !blockedByCommentRule(err) {
		t.Error("rule error not recognised")
	}
	if blockedByCommentRule(errors.New("status 400 - Subsystem is required")) || blockedByCommentRule(nil) {
		t.Error("other errors must not match")
	}
}
