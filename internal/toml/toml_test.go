package toml

import (
	"testing"
)

func TestSimpleKeyValue(t *testing.T) {
	data := []byte("name = \"test\"\nversion = 1.0\n")
	var m map[string]any
	if err := Unmarshal(data, &m); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if m["name"] != "test" {
		t.Errorf("name = %v", m["name"])
	}
}

func TestSection(t *testing.T) {
	data := []byte("[hooks]\nPreToolUse = \"/path/to/hook.sh\"\n")
	var m map[string]any
	if err := Unmarshal(data, &m); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	hooks, ok := m["hooks"].(map[string]any)
	if !ok {
		t.Fatal("hooks section not found")
	}
	if hooks["PreToolUse"] != "/path/to/hook.sh" {
		t.Errorf("PreToolUse = %v", hooks["PreToolUse"])
	}
}

func TestCodexConfigTOML(t *testing.T) {
	data := []byte(`[hooks]
PreToolUse = "powershell -File hook.ps1 PreToolUse"
SessionStart = "powershell -File hook.ps1 SessionStart"

[advanced]
allowlist_enabled = false
`)
	var m map[string]any
	if err := Unmarshal(data, &m); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	hooks := m["hooks"].(map[string]any)
	if hooks["PreToolUse"] != "powershell -File hook.ps1 PreToolUse" {
		t.Errorf("PreToolUse = %v", hooks["PreToolUse"])
	}
	adv := m["advanced"].(map[string]any)
	if adv["allowlist_enabled"] != false {
		t.Errorf("allowlist_enabled = %v", adv["allowlist_enabled"])
	}
}

func TestMarshal(t *testing.T) {
	m := map[string]any{
		"hooks": map[string]any{
			"PreToolUse": "sh /path/to/hook.sh",
		},
		"version": int64(1),
	}
	data, err := Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("empty marshal output")
	}
	t.Logf("output:\n%s", string(data))
}
