package handlers

import (
	"context"
	"encoding/json"
)

var postTestCommentToolSchema = map[string]interface{}{
	"name": "post_test_comment",
	"description": "Posts the tester's test comment on a YouTrack ticket in the team format, after testing, pass or fail. QA must comment on a feature or enhancement before moving it to Ready for Stage, Ready For Prod or Verified; this is one way to do it. " +
		"Write it from this session's testing: short, factual bullets. Show the user the full comment and post only after they approve it. " +
		"Every field is required; write 'None' when one truly doesn't apply.",
	"inputSchema": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"issue_id":                 map[string]string{"type": "string", "description": "Readable ticket ID, e.g. ARD-123."},
			"environment":              map[string]string{"type": "string", "description": "dev or stage, build or version, platform or browser."},
			"test_cases":               map[string]string{"type": "string", "description": "Each case with ✅ pass or ❌ fail (markdown list)."},
			"impacted_modules_checked": map[string]string{"type": "string", "description": "Regression checks on the modules the developer listed."},
			"issues_found":             map[string]string{"type": "string", "description": "Steps to reproduce, expected and actual results, screenshots or logs, or a link to the bug ticket."},
			"result":                   map[string]string{"type": "string", "description": "'Ready to release', or 'Sent back to dev' with the reason."},
		},
		"required": []string{"issue_id", "environment", "test_cases", "impacted_modules_checked", "issues_found", "result"},
	},
}

func mcpPostTestComment(ctx context.Context, h *MCPHandler, userID string, id interface{}, args json.RawMessage) rpcResponse {
	var a struct {
		IssueID        string `json:"issue_id"`
		Environment    string `json:"environment"`
		TestCases      string `json:"test_cases"`
		ModulesChecked string `json:"impacted_modules_checked"`
		IssuesFound    string `json:"issues_found"`
		Result         string `json:"result"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return rpcErr(id, -32602, "invalid arguments")
	}
	return postGuidelineComment(ctx, userID, id, a.IssueID, testHeading, []guidelineSection{
		{"Environment and build", a.Environment},
		{"Test cases", a.TestCases},
		{"Impacted modules checked", a.ModulesChecked},
		{"Issues found", a.IssuesFound},
		{"Result", a.Result},
	})
}
