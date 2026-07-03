package event

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseAiderHistory(t *testing.T) {
	content := `# aider chat started at 2026-07-03 09:00:00

#### user: list files

#### aider (deepseek): 

/bash ls -la

#### aider:

/edit src/main.go

#### user: what is the weather?

#### aider (deepseek):

/run curl wttr.in
`

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test_history.md")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	events, err := ParseAiderHistory(path)
	if err != nil {
		t.Fatalf("ParseAiderHistory: %v", err)
	}

	if len(events) == 0 {
		t.Fatal("expected events, got 0")
	}

	// Check session start
	foundStart := false
	toolCalls := 0
	for _, e := range events {
		if e.Event == "session.start" {
			foundStart = true
		}
		if e.Tool.Name != "" {
			toolCalls++
		}
	}

	if !foundStart {
		t.Error("expected session.start event")
	}

	if toolCalls < 2 {
		t.Errorf("expected at least 2 tool calls, got %d", toolCalls)
		for _, e := range events {
			t.Logf("  event: agent=%s event=%s tool=%s", e.Agent, e.Event, e.Tool.Name)
		}
	}
}

func TestParseAiderHistory_FileNotFound(t *testing.T) {
	_, err := ParseAiderHistory(filepath.Join(t.TempDir(), "nonexistent.md"))
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestParseAiderHistory_ToolCallPatterns(t *testing.T) {
	content := `# aider chat started at 2026-07-03 10:00:00

#### aider:

/bash ls -la
/git commit -m "fix"
/read-only src/main.go
/add tests/
/undo
/model claude-3-opus
`

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "tools.md")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	events, err := ParseAiderHistory(path)
	if err != nil {
		t.Fatalf("ParseAiderHistory: %v", err)
	}

	tools := map[string]bool{}
	for _, e := range events {
		if e.Tool.Name != "" {
			tools[e.Tool.Name] = true
		}
	}

	for _, tool := range []string{"bash", "git", "read-only", "add", "undo", "model"} {
		if !tools[tool] {
			t.Errorf("expected tool %q to be parsed", tool)
		}
	}
}

func TestParseAiderHistory_MultipleSessions(t *testing.T) {
	content := `# aider chat started at 2026-07-03 09:00:00

#### aider:

/bash ls

# aider chat continued at 2026-07-03 10:00:00

#### user: hi

#### aider:

/git status
`

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "multi.md")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	events, err := ParseAiderHistory(path)
	if err != nil {
		t.Fatalf("ParseAiderHistory: %v", err)
	}

	sessions := map[string]bool{}
	for _, e := range events {
		if e.Event == "session.start" {
			sessions[e.SessionID] = true
		}
	}

	if len(sessions) != 2 {
		t.Errorf("expected 2 sessions, got %d", len(sessions))
	}
}

func TestParseAiderHistory_AllLinesAfterToolCallAreIncluded(t *testing.T) {
	content := `# aider chat started at 2026-07-03 09:00:00

#### aider:

/bash ls
total 42
drwxr-xr-x
`

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "output.md")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	events, err := ParseAiderHistory(path)
	if err != nil {
		t.Fatalf("ParseAiderHistory: %v", err)
	}

	foundBash := false
	for _, e := range events {
		if e.Tool.Name == "bash" && strings.Contains(e.Tool.Input["command"].(string), "ls") {
			foundBash = true
			break
		}
	}
	if !foundBash {
		t.Error("expected bash ls tool call")
	}
}
