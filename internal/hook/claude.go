package hook

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Dasooul03/oh-my-agent/internal/agent"
)

type claudeSettings struct {
	Hooks *claudeHooks `json:"hooks,omitempty"`
}

type claudeHooks struct {
	PreToolUse       string `json:"PreToolUse,omitempty"`
	PostToolUse      string `json:"PostToolUse,omitempty"`
	SessionStart     string `json:"SessionStart,omitempty"`
	UserPromptSubmit string `json:"UserPromptSubmit,omitempty"`
}

// ClaudeInstaller manages Claude Code hook config in ~/.claude/settings.json
type ClaudeInstaller struct{}

func (c *ClaudeInstaller) Install(a *agent.DetectedAgent, eventType, shimPath, scope string) error {
	cfgPath, err := a.ResolveHookPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(cfgPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	settings := claudeSettings{}
	if data, err := os.ReadFile(cfgPath); err == nil {
		json.Unmarshal(data, &settings)
	}
	if settings.Hooks == nil {
		settings.Hooks = &claudeHooks{}
	}

	switch eventType {
	case "PreToolUse":
		settings.Hooks.PreToolUse = shimPath
	case "PostToolUse":
		settings.Hooks.PostToolUse = shimPath
	case "SessionStart":
		settings.Hooks.SessionStart = shimPath
	case "UserPromptSubmit":
		settings.Hooks.UserPromptSubmit = shimPath
	default:
		return fmt.Errorf("unsupported claude hook event: %s", eventType)
	}

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cfgPath, data, 0644)
}

func (c *ClaudeInstaller) Uninstall(a *agent.DetectedAgent, scope string) error {
	cfgPath, err := a.ResolveHookPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		return nil
	}
	return os.WriteFile(cfgPath, []byte("{}\n"), 0644)
}

func (c *ClaudeInstaller) Status(a *agent.DetectedAgent, scope string) (map[string]string, error) {
	cfgPath, err := a.ResolveHookPath()
	if err != nil {
		return nil, err
	}
	result := map[string]string{}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return result, nil // file doesn't exist = no hooks
	}
	var s claudeSettings
	if err := json.Unmarshal(data, &s); err != nil {
		return result, nil
	}
	if s.Hooks != nil {
		if s.Hooks.PreToolUse != "" {
			result["PreToolUse"] = s.Hooks.PreToolUse
		}
		if s.Hooks.PostToolUse != "" {
			result["PostToolUse"] = s.Hooks.PostToolUse
		}
		if s.Hooks.SessionStart != "" {
			result["SessionStart"] = s.Hooks.SessionStart
		}
		if s.Hooks.UserPromptSubmit != "" {
			result["UserPromptSubmit"] = s.Hooks.UserPromptSubmit
		}
	}
	return result, nil
}
