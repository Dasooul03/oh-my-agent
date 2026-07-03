package yaml

import (
	"testing"
)

func TestSimpleMapping(t *testing.T) {
	data := []byte("name: test\nversion: 1.0\n")
	var m map[string]any
	if err := Unmarshal(data, &m); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if m["name"] != "test" {
		t.Errorf("name = %v, want test", m["name"])
	}
	if v, ok := m["version"].(float64); !ok || v != 1.0 {
		t.Errorf("version = %v (type %T), want float64(1.0)", m["version"], m["version"])
	}
}

func TestNestedMapping(t *testing.T) {
	data := []byte("hooks:\n  PreToolUse: /path/to/hook.sh\n  PostToolUse: /path/to/post.sh\n")
	var m map[string]any
	if err := Unmarshal(data, &m); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	hooks, ok := m["hooks"].(map[string]any)
	if !ok {
		t.Fatal("hooks is not a mapping")
	}
	if hooks["PreToolUse"] != "/path/to/hook.sh" {
		t.Errorf("PreToolUse = %v", hooks["PreToolUse"])
	}
}

func TestOpenCodeHooksYAML(t *testing.T) {
	data := []byte(`hooks:
  PreToolUse:
    - command: powershell -File hook.ps1
      timeout: 5000
  PostToolUse:
    - command: powershell -File hook.ps1
      timeout: 5000
`)
	var m map[string]any
	if err := Unmarshal(data, &m); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	hooks, ok := m["hooks"].(map[string]any)
	if !ok {
		t.Fatal("hooks not found")
	}
	pre, ok := hooks["PreToolUse"].([]any)
	if !ok {
		t.Fatal("PreToolUse not a list")
	}
	if len(pre) != 1 {
		t.Fatalf("expected 1 item, got %d", len(pre))
	}
	entry, ok := pre[0].(map[string]any)
	if !ok {
		t.Fatal("hook entry not a mapping")
	}
	if entry["command"] != "powershell -File hook.ps1" {
		t.Errorf("command = %v", entry["command"])
	}
}

func TestBoolValues(t *testing.T) {
	data := []byte("enabled: true\ndisabled: false\n")
	var m map[string]any
	if err := Unmarshal(data, &m); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if m["enabled"] != true {
		t.Errorf("enabled = %v, want true", m["enabled"])
	}
	if m["disabled"] != false {
		t.Errorf("disabled = %v, want false", m["disabled"])
	}
}

func TestQuotedString(t *testing.T) {
	data := []byte("command: \"powershell -File hook.ps1\"\n")
	var m map[string]any
	if err := Unmarshal(data, &m); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if m["command"] != "powershell -File hook.ps1" {
		t.Errorf("command = %v", m["command"])
	}
}
