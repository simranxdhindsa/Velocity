package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/dhindsa/project-management/internal/database"
	"github.com/dhindsa/project-management/internal/logging"
)

// mcpToolFunc handles one MCP tools/call invocation. Each MCP tool lives in
// its own mcp_tool_<name>.go file defining a schema var + one function of
// this type. A new tool must register itself in mcpTools (mcp_tools.go) and
// mcpToolHandlers below.
type mcpToolFunc func(ctx context.Context, h *MCPHandler, userID string, id interface{}, args json.RawMessage) rpcResponse

// mcpToolHandlers maps each tool name to its handler, defined alongside its
// schema in mcp_tool_<name>.go.
var mcpToolHandlers = map[string]mcpToolFunc{
	"get_developer_configs":        mcpGetDeveloperConfigs,
	"get_sprints":                  mcpGetSprints,
	"get_developer_load":           mcpGetDeveloperLoad,
	"get_youtrack_ticket":          mcpGetYoutrackTicket,
	"search_youtrack_tickets":      mcpSearchYoutrackTickets,
	"create_youtrack_ticket":       mcpCreateYoutrackTicket,
	"delete_youtrack_ticket":       mcpDeleteYoutrackTicket,
	"edit_youtrack_ticket":         mcpEditYoutrackTicket,
	"create_attachment_upload_url": mcpCreateAttachmentUploadURL,
	"upload_youtrack_attachment":   mcpUploadYoutrackAttachment,
	"link_youtrack_tickets":        mcpLinkYoutrackTickets,
	"bulk_update_tickets":          mcpBulkUpdateTickets,
	"create_sprint":                mcpCreateSprint,
	"add_youtrack_comment":         mcpAddYoutrackComment,
	"edit_youtrack_comment":        mcpEditYoutrackComment,
	"delete_youtrack_comment":      mcpDeleteYoutrackComment,
	"queue_slack_message":          mcpQueueSlackMessage,
	"send_slack_message_now":       mcpSendSlackMessageNow,
	"delete_slack_message":         mcpDeleteSlackMessage,
	"edit_slack_message":           mcpEditSlackMessage,
	"get_slack_reply_config":       mcpGetSlackReplyConfig,
	"update_slack_reply_config":    mcpUpdateSlackReplyConfig,
	"get_daytrack":                 mcpGetDaytrack,
	"add_daytrack_entries":         mcpAddDaytrackEntries,
	"update_daytrack_entry":        mcpUpdateDaytrackEntry,
	"delete_daytrack_entry":        mcpDeleteDaytrackEntry,
	"send_daytrack":                mcpSendDaytrack,
	"add_daytrack_category":        mcpAddDaytrackCategory,
	"whoami":                       mcpWhoami,
	"search_knowledge_base":        mcpSearchKnowledgeBase,
	"read_slack_messages":          mcpReadSlackMessages,
	"get_slack_mentions":           mcpGetSlackMentions,
	"generate_deployment_report":   mcpGenerateDeploymentReport,
	"list_youtrack_epics":          mcpListYoutrackEpics,
	"post_implementation_comment":  mcpPostImplementationComment,
	"post_test_comment":            mcpPostTestComment,
}

// mcpToolActionLabels gives each tool a plain-language action name for the
// MCP Activity log/UI, e.g. "queue_slack_message" → "Scheduled Slack message".
var mcpToolActionLabels = map[string]string{
	"get_developer_configs":        "Fetched developer configs",
	"get_sprints":                  "Fetched sprints",
	"get_developer_load":           "Fetched developer load",
	"get_youtrack_ticket":          "Fetched ticket",
	"list_youtrack_epics":          "Listed epics",
	"search_youtrack_tickets":      "Searched tickets",
	"create_youtrack_ticket":       "Created ticket",
	"delete_youtrack_ticket":       "Deleted ticket",
	"edit_youtrack_ticket":         "Edited ticket",
	"create_attachment_upload_url": "Created attachment upload URL",
	"upload_youtrack_attachment":   "Uploaded attachment",
	"link_youtrack_tickets":        "Linked tickets",
	"bulk_update_tickets":          "Bulk updated tickets",
	"create_sprint":                "Created sprint",
	"add_youtrack_comment":         "Commented on ticket",
	"edit_youtrack_comment":        "Edited ticket comment",
	"delete_youtrack_comment":      "Deleted ticket comment",
	"queue_slack_message":          "Scheduled Slack message",
	"send_slack_message_now":       "Sent Slack message",
	"delete_slack_message":         "Deleted Slack message",
	"edit_slack_message":           "Edited Slack message",
	"get_slack_reply_config":       "Fetched Slack reply config",
	"update_slack_reply_config":    "Updated Slack reply config",
	"get_daytrack":                 "Fetched DayTrack",
	"add_daytrack_entries":         "Added to DayTrack",
	"update_daytrack_entry":        "Updated DayTrack entry",
	"delete_daytrack_entry":        "Deleted from DayTrack",
	"send_daytrack":                "Sent DayTrack to Slack",
	"add_daytrack_category":        "Added DayTrack category",
	"whoami":                       "Identified caller",
	"search_knowledge_base":        "Searched knowledge base",
	"read_slack_messages":          "Read Slack messages",
	"get_slack_mentions":           "Fetched Slack mentions",
	"generate_deployment_report":   "Generated deployment report",
}

// callTool dispatches a tools/call request to the matching tool's handler.
func (h *MCPHandler) callTool(r *http.Request, id interface{}, raw json.RawMessage, userID string) rpcResponse {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return rpcErr(id, -32602, "invalid params")
	}

	logging.AddField(r.Context(), "mcp_tool", p.Name)

	handler, ok := mcpToolHandlers[p.Name]
	if !ok {
		slog.WarnContext(r.Context(), "mcp unknown tool requested", "tool", p.Name)
		return rpcErr(id, -32601, "unknown tool: "+p.Name)
	}

	label := mcpToolActionLabels[p.Name]
	if label == "" {
		label = p.Name
	}

	start := time.Now()
	resp := handler(r.Context(), h, userID, id, p.Arguments)
	elapsed := time.Since(start).Round(time.Millisecond)

	summary, success := mcpResultSummary(resp)
	if summary == "" {
		summary = label
	}

	logMCPToolCall(r.Context(), p.Name, label, success, elapsed, summary, p.Arguments)

	logCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := mcpActivityRepo.Log(logCtx, database.MCPActivityEntry{
		UserID:      userID,
		ToolName:    p.Name,
		ActionLabel: label,
		Summary:     summary,
		Detail:      mcpActivityDetail(p.Name, p.Arguments),
		Success:     success,
		DurationMs:  int(elapsed.Milliseconds()),
	}); err != nil {
		slog.WarnContext(r.Context(), "mcp activity record failed", "tool", p.Name, "error", err.Error())
	}

	return resp
}

// logMCPToolCall writes the one structured line per tool call. Only the top-level
// argument key names are logged, never the values.
func logMCPToolCall(ctx context.Context, tool, label string, success bool, elapsed time.Duration, summary string, args json.RawMessage) {
	if r := []rune(summary); len(r) > 300 {
		summary = string(r[:300]) + "…"
	}
	keys := []string{}
	var m map[string]json.RawMessage
	if json.Unmarshal(args, &m) == nil {
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
	}
	level := slog.LevelInfo
	if !success {
		level = slog.LevelWarn
	}
	slog.Log(ctx, level, "mcp tool call", "tool", tool, "label", label, "ok", success,
		"duration_ms", elapsed.Milliseconds(), "summary", summary, "arg_keys", keys)
}

// mcpActivityDetail is the message a Slack send/queue/edit call carried, kept with its
// line breaks (the Claude actions list renders it like Slack does) and capped at 8000
// characters as a safety limit. Empty for every other tool.
func mcpActivityDetail(tool string, args json.RawMessage) string {
	switch tool {
	case "send_slack_message_now", "queue_slack_message", "edit_slack_message":
	case "add_daytrack_entries":
		return mcpDayTrackActivityDetail(args)
	default:
		return ""
	}
	var a struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(args, &a) != nil {
		return ""
	}
	msg := strings.TrimSpace(a.Message)
	if r := []rune(msg); len(r) > 8000 {
		msg = strings.TrimSpace(string(r[:8000])) + "…"
	}
	return msg
}

// mcpDayTrackActivityDetail lists the task names an add_daytrack_entries call carried, one per
// line, so the Claude actions list shows what was logged and not just how many.
func mcpDayTrackActivityDetail(args json.RawMessage) string {
	var a struct {
		Entries []struct {
			Name string `json:"name"`
		} `json:"entries"`
	}
	if json.Unmarshal(args, &a) != nil {
		return ""
	}
	names := make([]string, 0, len(a.Entries))
	for _, e := range a.Entries {
		names = append(names, strings.TrimSpace(e.Name))
	}
	return strings.Join(names, "\n")
}

// mcpResultSummary pulls the plain-text result (or error) out of an rpcResponse
// so the activity log can show what actually happened, not just a tool name.
// Handles both protocol-level errors (resp.Error set) and tool-level errors
// (rpcOK with isError:true in the content, from toolError()).
func mcpResultSummary(resp rpcResponse) (summary string, success bool) {
	if resp.Error != nil {
		if e, ok := resp.Error.(rpcError); ok {
			return e.Message, false
		}
		return fmt.Sprintf("%v", resp.Error), false
	}

	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		return "", true
	}
	isError, _ := result["isError"].(bool)

	// Text-only tools use []map[string]string (toolOK/toolError); tools that
	// return images use []map[string]interface{} (toolOKContent). Either way,
	// the summary is the first text block, never base64 image data.
	text := ""
	switch content := result["content"].(type) {
	case []map[string]string:
		for _, b := range content {
			if b["type"] == "text" {
				text = b["text"]
				break
			}
		}
	case []map[string]interface{}:
		for _, b := range content {
			if t, _ := b["type"].(string); t == "text" {
				text, _ = b["text"].(string)
				break
			}
		}
	}
	return text, !isError
}
