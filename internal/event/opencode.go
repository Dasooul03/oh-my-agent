package event

import (
	"encoding/json"
	"time"
)

// OpenCodeHookPayload represents the JSON/YAML that OpenCode sends to its hook.
// OpenCode hooks receive the event as JSON on stdin.
// See: https://opencode.ai/docs/hooks
type OpenCodeHookPayload struct {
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

func DecodeOpenCode(raw []byte) (*Event, error) {
	var p OpenCodeHookPayload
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
		Agent:     "opencode",
		Event:     mapOpenCodeEvent(p.Event),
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
	}
	return e, nil
}

func mapOpenCodeEvent(e string) string {
	m := map[string]string{
		"PreToolUse":     "tool.before",
		"PostToolUse":    "tool.after",
		"session.start":  "session.start",
		"session.resume": "session.resume",
	}
	if v, ok := m[e]; ok {
		return v
	}
	return e
}
