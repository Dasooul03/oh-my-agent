package event

import (
	"encoding/json"
	"time"
)

// ClaudeHookPayload represents the JSON that Claude Code sends to its hook script.
// See: https://docs.anthropic.com/en/docs/claude-code/settings/#hooks
type ClaudeHookPayload struct {
	Event     string `json:"event"`
	SessionID string `json:"session_id"`
	Cwd       string `json:"cwd"`
	ToolName  string `json:"tool_name,omitempty"`
	ToolInput any    `json:"tool_input,omitempty"`
	ToolOutput string `json:"tool_output,omitempty"`
	ToolError  string `json:"tool_error,omitempty"`
	IsBlocked  bool   `json:"is_blocked"`
	BlockReason string `json:"block_reason,omitempty"`
}

func DecodeClaude(raw []byte) (*Event, error) {
	var p ClaudeHookPayload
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
		Agent:     "claude",
		Event:     mapClaudeEvent(p.Event),
		SessionID: p.SessionID,
		Cwd:       p.Cwd,
		Tool: ToolCall{
			Name:    p.ToolName,
			Input:   input,
			Output:  p.ToolOutput,
			Error:   p.ToolError,
			Blocked: p.IsBlocked,
			Reason:  p.BlockReason,
		},
		Raw: raw,
	}
	return e, nil
}

func mapClaudeEvent(e string) string {
	m := map[string]string{
		"PreToolUse":           "tool.before",
		"PostToolUse":          "tool.after",
		"SessionStart":         "session.start",
		"UserPromptSubmit":     "prompt.user",
		"AssistantMessage":     "assistant.message",
		"PermissionRequest":    "policy.permission",
	}
	if v, ok := m[e]; ok {
		return v
	}
	return e
}
