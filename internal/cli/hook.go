package cli

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Dasooul03/oh-my-agent/internal/event"
	"github.com/Dasooul03/oh-my-agent/internal/sink"
)

func init() {
	ingestCmd := &Command{
		Use:   "ingest <agent> <event>",
		Short: "Ingest a hook event from an agent shim (stdin JSON -> audit log)",
		Long:  `Reads the raw hook JSON from stdin, normalizes it via the per-agent decoder, and appends it to ~/.oma/audit/YYYY-MM-DD.jsonl. Called by agent hook shims.`,
		Run: func(args []string) error {
			if len(args) < 2 {
				return fmt.Errorf("usage: oma hook ingest <agent> <event>")
			}
			agentName := args[0]
			eventType := args[1]

			data, err := io.ReadAll(os.Stdin)
			if err != nil {
				return fmt.Errorf("read stdin: %w", err)
			}

			var evt *event.Event
			switch agentName {
			case "claude":
				evt, err = event.DecodeClaude(data)
			case "gemini":
				evt, err = event.DecodeGemini(data)
			case "opencode":
				evt, err = event.DecodeOpenCode(data)
			case "codex":
				evt, err = event.DecodeCodex(data)
			default:
				// Generic fallback
				evt = &event.Event{
					Timestamp: time.Now().UTC(),
					Agent:     agentName,
					Event:     eventType,
					Raw:       data,
				}
			}
			if err != nil {
				return fmt.Errorf("decode event for %q: %w", agentName, err)
			}
			if evt.Timestamp.IsZero() {
				evt.Timestamp = time.Now().UTC()
			}
			if evt.Agent == "" {
				evt.Agent = agentName
			}
			if evt.Event == "" {
				evt.Event = eventType
			}

			if err := sink.Append(evt); err != nil {
				return fmt.Errorf("write audit: %w", err)
			}
			return nil
		},
	}

	hookCmd := &Command{
		Use:   "hook",
		Short: "Hook commands (internal 鈥?called by agent hook shims)",
		Sub:   []*Command{ingestCmd},
	}

	Register(Root(), hookCmd)
}
