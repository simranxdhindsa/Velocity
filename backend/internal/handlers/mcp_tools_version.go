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

// Every result carries the note until the app reloads, so it asks for one mention per conversation.
const mcpToolsUpdatedNote = "Note for the assistant: Velocity's tools were updated since this connection loaded them, " +
	"so some tools or rules here may be out of date. Tell the user once in this conversation, not after every call, " +
	"to reconnect Velocity in their app's connector or MCP settings (in Claude Code: /mcp) to load the latest tools."

// withToolsUpdatedNote appends the reconnect note as an extra text block to a tool result.
// A JSON-RPC error gets it on its message, since a call to a tool that was removed or
// renamed fails as "unknown tool" and is the case where reconnecting matters most.
func withToolsUpdatedNote(resp rpcResponse) rpcResponse {
	if e, ok := resp.Error.(rpcError); ok {
		e.Message += ". " + mcpToolsUpdatedNote
		resp.Error = e
		return resp
	}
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
