package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// mcpToolsVersion fingerprints the tool list and instructions. It changes only when a
// tool is added, removed or edited, not on every deploy. Each MCP token stores the
// fingerprint it last loaded via tools/list, so a client still on an old list can be
// told to reconnect. claude.ai drops server-pushed notifications (see initialize), so
// the note rides in the tool result instead.
var mcpToolsVersion = func() string {
	tools, _ := json.Marshal(mcpTools) // maps marshal with sorted keys, so this is stable
	sum := sha256.Sum256(append(tools, mcpServerInstructions...))
	return hex.EncodeToString(sum[:6])
}()

const mcpToolsUpdatedNote = "Note for the assistant: Velocity's tools were updated since this connection loaded them, " +
	"so some tools or rules here may be out of date. Tell the user to reconnect the Velocity connector " +
	"(in Claude Code run /mcp and reconnect velocity) to load the latest tools."

// withToolsUpdatedNote appends the reconnect note as an extra text block to a tool result.
// JSON-RPC errors (no result) are returned unchanged.
func withToolsUpdatedNote(resp rpcResponse) rpcResponse {
	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		return resp
	}
	switch content := result["content"].(type) {
	case []map[string]string:
		result["content"] = append(content, map[string]string{"type": "text", "text": mcpToolsUpdatedNote})
	case []map[string]interface{}:
		result["content"] = append(content, mcpTextBlock(mcpToolsUpdatedNote))
	}
	return resp
}
