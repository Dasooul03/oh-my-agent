package sink

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Dasooul03/oh-my-agent/internal/event"
)

func TestAppendAndRead(t *testing.T) {
	evt := &event.Event{
		Timestamp: time.Now().UTC(),
		Agent:     "claude",
		Event:     "tool.before",
		SessionID: "test-session-123",
		Cwd:       "/tmp/test",
		Tool: event.ToolCall{
			Name:  "bash",
			Input: map[string]any{"command": "echo hello"},
		},
	}

	if err := Append(evt); err != nil {
		t.Fatalf("Append: %v", err)
	}

	dir, err := AuditDir()
	if err != nil {
		t.Fatalf("AuditDir: %v", err)
	}
	today := time.Now().UTC().Format("2006-01-02") + ".jsonl"
	path := filepath.Join(dir, today)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("audit file is empty")
	}
	t.Logf("audit file content: %s", string(data))
}
