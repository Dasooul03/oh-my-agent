package mcp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHandleInitialize(t *testing.T) {
	req := request{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
	}
	resp := handle(req)
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}
	if resp.Result == nil {
		t.Fatal("expected result")
	}
	m := resp.Result.(map[string]any)
	if m["protocolVersion"] != "2024-11-05" {
		t.Errorf("protocolVersion = %q, want 2024-11-05", m["protocolVersion"])
	}
}

func TestHandleToolsList(t *testing.T) {
	req := request{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/list",
	}
	resp := handle(req)
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}
	data, _ := json.Marshal(resp.Result)
	var resultMap map[string]any
	json.Unmarshal(data, &resultMap)
	toolsRaw := resultMap["tools"].([]any)
	if len(toolsRaw) != 5 {
		t.Fatalf("expected 5 tools, got %d", len(toolsRaw))
	}
	names := []string{"oma_audit_recent", "oma_audit_search", "oma_who_changed", "oma_policy_status", "oma_handoff"}
	for i, name := range names {
		tool := toolsRaw[i].(map[string]any)
		if tool["name"] != name {
			t.Errorf("tool[%d].name = %q, want %q", i, tool["name"], name)
		}
	}
}

func TestHandleUnknownMethod(t *testing.T) {
	req := request{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "bogus",
	}
	resp := handle(req)
	if resp.Error == nil {
		t.Fatal("expected error")
	}
	if resp.Error.Code != -32601 {
		t.Errorf("error code = %d, want -32601", resp.Error.Code)
	}
}

func TestHandleToolCallUnknown(t *testing.T) {
	params, _ := json.Marshal(toolCallParams{Name: "bogus_tool"})
	req := request{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params:  params,
	}
	resp := handle(req)
	if resp.Error == nil {
		t.Fatal("expected error")
	}
	if resp.Error.Code != -32601 {
		t.Errorf("error code = %d, want -32601", resp.Error.Code)
	}
}

func TestMarshalRoundTrip(t *testing.T) {
	req := request{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/list",
	}
	resp := handle(req)
	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(data), "oma_audit_recent") {
		t.Errorf("response should contain oma_audit_recent")
	}
}
