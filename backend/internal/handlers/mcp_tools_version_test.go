package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/dhindsa/project-management/internal/database"
)

func TestToolsUpdatedNote(t *testing.T) {
	if len(mcpToolsVersion) != 12 {
		t.Fatalf("tools version %q, want 12 hex chars", mcpToolsVersion)
	}

	plain := withToolsUpdatedNote(toolOK(1, "done"))
	blocks := plain.Result.(map[string]interface{})["content"].([]map[string]string)
	if len(blocks) != 2 || blocks[0]["text"] != "done" || blocks[1]["text"] != mcpToolsUpdatedNote {
		t.Fatalf("text result: %v", blocks)
	}

	rich := withToolsUpdatedNote(toolOKContent(1, []map[string]interface{}{mcpTextBlock("a"), mcpImageBlock("x", "image/png")}))
	got := rich.Result.(map[string]interface{})["content"].([]map[string]interface{})
	if len(got) != 3 || got[2]["text"] != mcpToolsUpdatedNote {
		t.Fatalf("rich result: %v", got)
	}

	// An app on an old list calling a removed tool gets "unknown tool": that error must say to reconnect.
	e := withToolsUpdatedNote(rpcErr(1, -32601, "unknown tool: old_tool"))
	if msg := e.Error.(rpcError).Message; e.Result != nil || msg != "unknown tool: old_tool. "+mcpToolsUpdatedNote {
		t.Fatalf("error response: %+v", e)
	}
}

// Goes through the real /api/mcp handler and the dev database: a client that hasn't loaded
// the current tools gets the reconnect note on tool calls, and loses it after tools/list.
func TestToolsUpdatedNoteE2E(t *testing.T) {
	if os.Getenv("VELOCITY_E2E_MCP") != "1" {
		t.Skip("writes a throwaway user to the dev database; set VELOCITY_E2E_MCP=1 to run")
	}
	loadDotEnv(t, "../../.env")
	if !strings.Contains(os.Getenv("DATABASE_URL"), "dev_velocity") {
		t.Skip("refusing to run anywhere but the dev database")
	}
	if err := database.Connect(); err != nil {
		t.Fatalf("db: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(NewMCPHandler().Handle))
	defer srv.Close()
	c := dtNewUser(t, srv, "toolsversion")

	hasNote := func() bool {
		t.Helper()
		c.t = t
		out := c.rpc("tools/call", map[string]any{"name": "whoami", "arguments": map[string]any{}})
		blocks, _ := out["result"].(map[string]any)["content"].([]any)
		for _, b := range blocks {
			if m, _ := b.(map[string]any); m["text"] == mcpToolsUpdatedNote {
				return true
			}
		}
		return false
	}

	if hasNote() {
		t.Fatal("a client on the current tools was told to reconnect")
	}
	if _, err := database.GetPool().Exec(context.Background(), `UPDATE user_mcp_tokens SET tools_version='old' WHERE user_id=$1`, c.userID); err != nil {
		t.Fatal(err)
	}
	if !hasNote() {
		t.Fatal("a client on old tools was not told to reconnect")
	}
	c.rpc("tools/list", map[string]any{})
	if hasNote() {
		t.Fatal("the note stayed after the client loaded the tools again")
	}
}
