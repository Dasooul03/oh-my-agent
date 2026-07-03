package hook

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Dasooul03/oh-my-agent/internal/agent"
	"github.com/Dasooul03/oh-my-agent/internal/toml"
)

// CodexInstaller manages Codex CLI hook config in ~/.codex/config.toml
// Codex hooks are bash-only as of #16732 鈥?only PreToolUse for bash works.
type CodexInstaller struct{}

func (c *CodexInstaller) Install(a *agent.DetectedAgent, eventType, shimPath, scope string) error {
	cfgPath, err := a.ResolveHookPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(cfgPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	// Read existing config
	config := map[string]any{}
	if data, err := os.ReadFile(cfgPath); err == nil {
		toml.Unmarshal(data, &config)
	}

	hooks, ok := config["hooks"].(map[string]any)
	if !ok {
		hooks = make(map[string]any)
		config["hooks"] = hooks
	}
	hooks[eventType] = shimPath

	data, err := toml.Marshal(config)
	if err != nil {
		return err
	}
	return os.WriteFile(cfgPath, data, 0644)
}

func (c *CodexInstaller) Uninstall(a *agent.DetectedAgent, scope string) error {
	cfgPath, err := a.ResolveHookPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		return nil
	}
	return os.WriteFile(cfgPath, []byte("# oma hooks removed\n"), 0644)
}

func (c *CodexInstaller) Status(a *agent.DetectedAgent, scope string) (map[string]string, error) {
	cfgPath, err := a.ResolveHookPath()
	if err != nil {
		return nil, err
	}
	result := map[string]string{}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return result, nil
	}
	var config map[string]any
	if err := toml.Unmarshal(data, &config); err != nil {
		return result, nil
	}
	hooks, ok := config["hooks"].(map[string]any)
	if !ok {
		return result, nil
	}
	for k, v := range hooks {
		if s, ok := v.(string); ok {
			result[k] = s
		}
	}
	return result, nil
}

// CodexLimitation returns a note about codex hook limitations.
func CodexLimitation() string {
	return "Codex hooks are bash-only (#16732) 鈥?apply_patch/edit has no hook support"
}
