package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Dasooul03/oh-my-agent/internal/event"
	"github.com/Dasooul03/oh-my-agent/internal/policy"
)

func TestRootHelp(t *testing.T) {
	err := Run([]string{"--help"})
	if err != nil {
		t.Fatalf("Run --help: %v", err)
	}
}

func TestHookIngest_Claude(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}

	input := `{"event":"PreToolUse","session_id":"test-cli-1","cwd":"/tmp","tool_name":"bash","tool_input":{"command":"echo hello"},"tool_output":"hello\n"}` + "\n"
	go func() {
		w.WriteString(input)
		w.Close()
	}()

	oldStdin := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = oldStdin }()

	err = Run([]string{"hook", "ingest", "claude", "PreToolUse"})
	if err != nil {
		t.Fatalf("hook ingest: %v", err)
	}

	home, _ := os.UserHomeDir()
	pattern := filepath.Join(home, ".oma", "audit", "*.jsonl")
	matches, err := filepath.Glob(pattern)
	if err != nil || len(matches) == 0 {
		t.Fatalf("no audit files found")
	}

	data, err := os.ReadFile(matches[len(matches)-1])
	if err != nil {
		t.Fatalf("read audit file: %v", err)
	}
	if !strings.Contains(string(data), "test-cli-1") {
		t.Errorf("audit file doesn't contain test session ID")
	}
}

func TestPolicyCheck_BlockedFlag(t *testing.T) {
	cfg := policy.DefaultConfig()

	// Test direct match
	result := cfg.Match("bash", map[string]any{"command": "rm -rf /"})
	if result.Result != policy.Block {
		t.Fatalf("expected Block, got %v", result.Result)
	}

	// Test decode+match
	data := []byte(`{"event":"PreToolUse","session_id":"block-test","tool_name":"bash","tool_input":{"command":"rm -rf /"}}`)
	evt, err := event.DecodeClaude(data)
	if err != nil {
		t.Fatalf("DecodeClaude: %v", err)
	}

	result = cfg.Match(evt.Tool.Name, evt.Tool.Input)
	if result.Result != policy.Block {
		t.Errorf("Match after decode: expected Block, got %v", result.Result)
		t.Errorf("  Tool.Name=%q, Tool.Input=%v", evt.Tool.Name, evt.Tool.Input)
	}

	// Verify the event can be correctly marked and serialized
	evt.Tool.Blocked = result.Result == policy.Block
	evt.Tool.Reason = result.Reason
	b, _ := json.Marshal(evt)
	if !strings.Contains(string(b), `"blocked":true`) {
		t.Errorf("serialized event should have blocked:true, got: %s", string(b))
	}
}
