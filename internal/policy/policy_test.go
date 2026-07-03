package policy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if len(cfg.Deny) == 0 {
		t.Fatal("default config has no deny rules")
	}
	if cfg.Deny[0].Tool != "bash" {
		t.Errorf("first deny tool = %q, want bash", cfg.Deny[0].Tool)
	}
}

func TestParseSaveRoundTrip(t *testing.T) {
	cfg := DefaultConfig()
	tmp := filepath.Join(t.TempDir(), "policy.yaml")
	if err := SaveConfig(tmp, cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	data, err := os.ReadFile(tmp)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	t.Logf("saved policy:\n%s", string(data))

	loaded, err := ParseConfig(data)
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	if len(loaded.Deny) != len(cfg.Deny) {
		t.Errorf("deny rules: got %d, want %d", len(loaded.Deny), len(cfg.Deny))
	}
	for i, r := range loaded.Deny {
		if r.Pattern != cfg.Deny[i].Pattern {
			t.Errorf("deny[%d].Pattern = %q, want %q", i, r.Pattern, cfg.Deny[i].Pattern)
		}
	}
}

func TestMatch(t *testing.T) {
	cfg := DefaultConfig()

	// Should block rm -rf
	result := cfg.Match("bash", map[string]any{"command": "rm -rf /"})
	if result.Result != Block {
		t.Errorf("expected Block for rm -rf, got %v", result.Result)
	}

	// Should allow ls
	result = cfg.Match("bash", map[string]any{"command": "ls -la"})
	if result.Result != Allow {
		t.Errorf("expected Allow for ls, got %v", result.Result)
	}

	// Should block git push --force
	result = cfg.Match("bash", map[string]any{"command": "git push --force origin main"})
	if result.Result != Block {
		t.Errorf("expected Block for git push --force, got %v", result.Result)
	}

	// Should be case-insensitive (Claude sends "Bash")
	result = cfg.Match("Bash", map[string]any{"command": "rm -rf /"})
	if result.Result != Block {
		t.Errorf("expected Block for Bash (case-insensitive), got %v", result.Result)
	}
}
