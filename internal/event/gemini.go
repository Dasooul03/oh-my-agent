package event

import (
	"encoding/json"
	"time"
)

// GeminiHookPayload represents the JSON that Gemini CLI sends to its hook script.
// See: https://googlecloudplatform.gemini/docs/hooks
type GeminiHookPayload struct {
	Event      string `json:"event"`
	SessionID  string `json:"session_id"`
	Cwd        string `json:"cwd"`
	ToolName   string `json:"tool_name,omitempty"`
	ToolInput  any    `json:"tool_input,omitempty"`
	ToolOutput string `json:"tool_output,omitempty"`
	ToolError  string `json:"tool_error,omitempty"`
	IsBlocked  bool   `json:"is_blocked"`
	BlockReason string `json:"block_reason,omitempty"`
	AgentName  string `json:"agent_name,omitempty"`
	ModelName  string `json:"model_name,omitempty"`
}

func DecodeGemini(raw []byte) (*Event, error) {
	var p GeminiHookPayload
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
		Agent:     "gemini",
		Event:     mapGeminiEvent(p.Event),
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

func mapGeminiEvent(e string) string {
	m := map[string]string{
		"BeforeTool":       "tool.before",
		"AfterTool":        "tool.after",
		"BeforeAgent":      "agent.before",
		"AfterAgent":       "agent.after",
		"SessionStart":     "session.start",
		"UserPromptSubmit": "prompt.user",
	}
	if v, ok := m[e]; ok {
		return v
	}
	return e
}
