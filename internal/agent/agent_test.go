package agent

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestLoadCatalog(t *testing.T) {
	c, err := LoadCatalog(filepath.Join("..", "..", "catalog.json"))
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	if len(c.Agents) != 5 {
		t.Fatalf("expected 5 agents, got %d", len(c.Agents))
	}
	for name, def := range c.Agents {
		if def.Binary == "" {
			t.Errorf("agent %q: missing binary", name)
		}
		if def.HookConfig.Format == "" {
			t.Errorf("agent %q: missing hook config format", name)
		}
		if len(def.HookConfig.EventMap) == 0 {
			t.Errorf("agent %q: empty event map", name)
		}
	}
	// Aider-specific checks
	aider := c.Agents["aider"]
	if aider.DisplayName != "Aider" {
		t.Errorf("aider display name = %q, want Aider", aider.DisplayName)
	}
	if len(aider.Limitations) == 0 {
		t.Error("aider should have limitations (readonly ingestion)")
	}
}

func TestDetect(t *testing.T) {
	c, err := LoadCatalog(filepath.Join("..", "..", "catalog.json"))
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	agents := c.Detect()
	for _, a := range agents {
		if a.Path == "" {
			t.Errorf("detected agent %q has empty path", a.ID)
		}
		if a.Version == "" {
			t.Logf("agent %q found at %s but version could not be probed", a.ID, a.Path)
		}
	}
}

func TestProbeVersion(t *testing.T) {
	// Try to find go in common locations if not on PATH.
	goPath, err := exec.LookPath("go")
	if err != nil {
		// Check common install paths
		candidates := []string{
			"C:\\Programs\\go\\bin\\go.exe",
			"C:\\Program Files\\Go\\bin\\go.exe",
			"C:\\tools\\go\\bin\\go.exe",
		}
		for _, c := range candidates {
			if _, err := os.Stat(c); err == nil {
				goPath = c
				break
			}
		}
	}
	if goPath == "" {
		t.Skip("go not found on PATH or common locations")
	}
	v := probeVersion(goPath, "version", "go(\\S+)")
	if v == "" {
		t.Fatal("expected go version to be detected")
	}
	t.Logf("probed go version: %s", v)
}
