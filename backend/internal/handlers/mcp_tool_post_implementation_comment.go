package handlers

import (
	"context"
	"encoding/json"
)

var postImplementationCommentToolSchema = map[string]interface{}{
	"name": "post_implementation_comment",
	"description": "Posts the developer's implementation comment on a YouTrack ticket in the team format. The developer must comment on a feature or enhancement before moving it to Dev or Mobile Done; this is one way to do it. " +
		"Write it from this session's work and the git diff: short, factual bullets. Show the user the full comment and post only after they approve it. " +
		"Every field is required; write 'None' when one truly doesn't apply.",
	"inputSchema": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"issue_id":         map[string]string{"type": "string", "description": "Readable ticket ID, e.g. ARD-123."},
			"what_was_done":    map[string]string{"type": "string", "description": "Short summary of the change and how it was implemented."},
			"modules_impacted": map[string]string{"type": "string", "description": "Services, screens, APIs or files touched, plus anything else that uses them (markdown list)."},
			"cases_tested":     map[string]string{"type": "string", "description": "Scenarios the developer checked, including edge cases, each with its result (markdown list)."},
			"not_covered":      map[string]string{"type": "string", "description": "Anything not tested, known limits, or settings that change behaviour."},
			"setup_config":     map[string]string{"type": "string", "description": "Migrations, env vars, feature flags or prompt changes needed to test or release."},
			"pr_link":          map[string]string{"type": "string", "description": "PR or branch link."},
		},
		"required": []string{"issue_id", "what_was_done", "modules_impacted", "cases_tested", "not_covered", "setup_config", "pr_link"},
	},
}

func mcpPostImplementationComment(ctx context.Context, h *MCPHandler, userID string, id interface{}, args json.RawMessage) rpcResponse {
	var a struct {
		IssueID         string `json:"issue_id"`
		WhatWasDone     string `json:"what_was_done"`
		ModulesImpacted string `json:"modules_impacted"`
		CasesTested     string `json:"cases_tested"`
		NotCovered      string `json:"not_covered"`
		SetupConfig     string `json:"setup_config"`
		PRLink          string `json:"pr_link"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return rpcErr(id, -32602, "invalid arguments")
	}
	return postGuidelineComment(ctx, userID, id, a.IssueID, implementationHeading, []guidelineSection{
		{"What was done", a.WhatWasDone},
		{"Modules impacted", a.ModulesImpacted},
		{"Cases tested by the dev", a.CasesTested},
		{"Not covered / risks", a.NotCovered},
		{"Setup or config", a.SetupConfig},
		{"PR / branch", a.PRLink},
	})
}
