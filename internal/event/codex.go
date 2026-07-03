package event

import (
	"encoding/json"
	"time"
)

// CodexHookPayload represents the JSON that Codex CLI sends to its hook.
// Codex hooks are bash-only as of #16732 鈥?only applies to bash tool calls.
// See: https://github.com/openai/codex/issues/16732
type CodexHookPayload struct {
	Event     string `json:"event"`
	SessionID string `json:"session_id"`
	Cwd       string `json:"cwd"`
	ToolName  string `json:"tool_name,omitempty"`
	ToolInput any    `json:"tool_input,omitempty"`
	ToolOutput string `json:"tool_output,omitempty"`
	ToolError  string `json:"tool_error,omitempty"`
	Blocked   bool   `json:"blocked"`
	Reason    string `json:"reason,omitempty"`
}

func DecodeCodex(raw []byte) (*Event, error) {
	var p CodexHookPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}

	input := map[string]any{}
	if p.ToolInput != nil {
		switch v := p.ToolInput.(type) {
		case map[string]any:
			input = v
		}
	}

	e := &Event{
		Timestamp: time.Now().UTC(),
		Agent:     "codex",
		Event:     mapCodexEvent(p.Event),
		SessionID: p.SessionID,
		Cwd:       p.Cwd,
		Tool: ToolCall{
			Name:    p.ToolName,
			Input:   input,
			Output:  p.ToolOutput,
			Error:   p.ToolError,
			Blocked: p.Blocked,
			Reason:  p.Reason,
		},
		Raw: raw,
		// Codex limitation: apply_patch has no hook (#16732)
	}
	return e, nil
}

func mapCodexEvent(e string) string {
	m := map[string]string{
		"PreToolUse":   "tool.before",
		"SessionStart": "session.start",
	}
	if v, ok := m[e]; ok {
		return v
	}
	return e
}
