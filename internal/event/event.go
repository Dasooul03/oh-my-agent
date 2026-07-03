package event

import "time"

type ToolCall struct {
	Name    string            `json:"name"`
	Input   map[string]any    `json:"input,omitempty"`
	Output  string            `json:"output,omitempty"`
	Error   string            `json:"error,omitempty"`
	Blocked bool              `json:"blocked"`
	Reason  string            `json:"reason,omitempty"`
}

type Event struct {
	Timestamp time.Time `json:"ts"`
	Agent     string    `json:"agent"`
	Event     string    `json:"event"`
	SessionID string   `json:"session_id,omitempty"`
	Cwd       string   `json:"cwd,omitempty"`
	Tool      ToolCall `json:"tool"`
	Raw       []byte   `json:"-"` // original raw JSON from agent hook
}
