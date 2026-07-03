package event

import (
	"testing"
)

func TestDecodeClaude_PreToolUse(t *testing.T) {
	raw := []byte(`{
		"event": "PreToolUse",
		"session_id": "sess-abc",
		"cwd": "/home/user/project",
		"tool_name": "bash",
		"tool_input": {"command": "ls -la"},
		"is_blocked": false
	}`)
	evt, err := DecodeClaude(raw)
	if err != nil {
		t.Fatalf("DecodeClaude: %v", err)
	}

	if evt.Agent != "claude" {
		t.Errorf("Agent = %q, want %q", evt.Agent, "claude")
	}
	if evt.Event != "tool.before" {
		t.Errorf("Event = %q, want %q", evt.Event, "tool.before")
	}
	if evt.SessionID != "sess-abc" {
		t.Errorf("SessionID = %q, want %q", evt.SessionID, "sess-abc")
	}
	if evt.Tool.Name != "bash" {
		t.Errorf("Tool.Name = %q, want %q", evt.Tool.Name, "bash")
	}
	if evt.Tool.Blocked != false {
		t.Errorf("Tool.Blocked = %v, want false", evt.Tool.Blocked)
	}
}

func TestDecodeClaude_Blocked(t *testing.T) {
	raw := []byte(`{
		"event": "PreToolUse",
		"session_id": "sess-def",
		"cwd": "/home/user/project",
		"tool_name": "bash",
		"tool_input": {"command": "rm -rf /"},
		"is_blocked": true,
		"block_reason": "policy: deny rm -rf"
	}`)
	evt, err := DecodeClaude(raw)
	if err != nil {
		t.Fatalf("DecodeClaude: %v", err)
	}
	if !evt.Tool.Blocked {
		t.Errorf("Tool.Blocked = false, want true")
	}
	if evt.Tool.Reason != "policy: deny rm -rf" {
		t.Errorf("Tool.Reason = %q, want %q", evt.Tool.Reason, "policy: deny rm -rf")
	}
}

func TestDecodeClaude_UnknownEvent(t *testing.T) {
	raw := []byte(`{
		"event": "UnknownEvent",
		"session_id": "sess-ghi"
	}`)
	evt, err := DecodeClaude(raw)
	if err != nil {
		t.Fatalf("DecodeClaude: %v", err)
	}
	if evt.Event != "UnknownEvent" {
		t.Errorf("Event = %q, want %q (passthrough)", evt.Event, "UnknownEvent")
	}
}
