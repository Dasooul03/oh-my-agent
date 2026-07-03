package hook

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Dasooul03/oh-my-agent/internal/agent"
	"github.com/Dasooul03/oh-my-agent/internal/yaml"
)

type opencodeHooks struct {
	Hooks map[string][]opencodeHookEntry `yaml:"hooks"`
}

type opencodeHookEntry struct {
	Command string `yaml:"command"`
	Timeout int    `yaml:"timeout,omitempty"`
}

// OpenCodeInstaller manages OpenCode hook config in ~/.config/opencode/hook/hooks.yaml
type OpenCodeInstaller struct{}

func (o *OpenCodeInstaller) Install(a *agent.DetectedAgent, eventType, shimPath, scope string) error {
	cfgPath, err := a.ResolveHookPath()
	if err != nil {
		return err
	}

	// Read existing config
	config := opencodeHooks{Hooks: make(map[string][]opencodeHookEntry)}
	if data, err := os.ReadFile(cfgPath); err == nil {
		var raw map[string]any
		if err := yaml.Unmarshal(data, &raw); err == nil {
			if h, ok := raw["hooks"].(map[string]any); ok {
				for k, v := range h {
					if list, ok := v.([]any); ok {
						for _, item := range list {
							if entry, ok := item.(map[string]any); ok {
								oe := opencodeHookEntry{}
								if cmd, ok := entry["command"].(string); ok {
									oe.Command = cmd
								}
								if timeout, ok := entry["timeout"]; ok {
									if t, ok := timeout.(float64); ok {
										oe.Timeout = int(t)
									}
								}
								config.Hooks[k] = append(config.Hooks[k], oe)
							}
						}
					}
				}
			}
		}
	}

	// Add or update the event
	entry := opencodeHookEntry{Command: shimPath, Timeout: 10000}
	found := false
	for i, e := range config.Hooks[eventType] {
		if e.Command == shimPath {
			config.Hooks[eventType][i] = entry
			found = true
			break
		}
	}
	if !found {
		config.Hooks[eventType] = append(config.Hooks[eventType], entry)
	}

	return writeOpenCodeHooks(cfgPath, config)
}

func writeOpenCodeHooks(cfgPath string, config opencodeHooks) error {
	dir := filepath.Dir(cfgPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	// Render YAML manually (minimal)
	var b []byte
	b = append(b, []byte("hooks:\n")...)
	for event, entries := range config.Hooks {
		b = append(b, []byte(fmt.Sprintf("  %s:\n", event))...)
		for _, e := range entries {
			b = append(b, []byte(fmt.Sprintf("    - command: %s\n", e.Command))...)
			if e.Timeout > 0 {
				b = append(b, []byte(fmt.Sprintf("      timeout: %d\n", e.Timeout))...)
			}
		}
	}
	return os.WriteFile(cfgPath, b, 0644)
}

func (o *OpenCodeInstaller) Uninstall(a *agent.DetectedAgent, scope string) error {
	cfgPath, err := a.ResolveHookPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		return nil
	}
	return os.Remove(cfgPath)
}

func (o *OpenCodeInstaller) Status(a *agent.DetectedAgent, scope string) (map[string]string, error) {
	cfgPath, err := a.ResolveHookPath()
	if err != nil {
		return nil, err
	}
	result := map[string]string{}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return result, nil
	}
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return result, nil
	}
	hooks, ok := raw["hooks"].(map[string]any)
	if !ok {
		return result, nil
	}
	for k, v := range hooks {
		if list, ok := v.([]any); ok && len(list) > 0 {
			if entry, ok := list[0].(map[string]any); ok {
				if cmd, ok := entry["command"].(string); ok {
					result[k] = cmd
				}
			}
		}
	}
	return result, nil
}
