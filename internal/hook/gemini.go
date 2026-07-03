package hook

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Dasooul03/oh-my-agent/internal/agent"
)

type geminiSettings struct {
	Hooks *geminiHooks `json:"hooks,omitempty"`
}

type geminiHooks struct {
	BeforeTool string `json:"BeforeTool,omitempty"`
	AfterTool  string `json:"AfterTool,omitempty"`
	SessionStart string `json:"SessionStart,omitempty"`
}

// GeminiInstaller manages Gemini CLI hook config in ~/.gemini/settings.json
type GeminiInstaller struct{}

func (g *GeminiInstaller) Install(a *agent.DetectedAgent, eventType, shimPath, scope string) error {
	cfgPath, err := a.ResolveHookPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(cfgPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	settings := geminiSettings{}
	if data, err := os.ReadFile(cfgPath); err == nil {
		json.Unmarshal(data, &settings)
	}
	if settings.Hooks == nil {
		settings.Hooks = &geminiHooks{}
	}

	switch eventType {
	case "BeforeTool":
		settings.Hooks.BeforeTool = shimPath
	case "AfterTool":
		settings.Hooks.AfterTool = shimPath
	case "SessionStart":
		settings.Hooks.SessionStart = shimPath
	default:
		return fmt.Errorf("unsupported gemini hook event: %s", eventType)
	}

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cfgPath, data, 0644)
}

func (g *GeminiInstaller) Uninstall(a *agent.DetectedAgent, scope string) error {
	cfgPath, err := a.ResolveHookPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		return nil
	}
	return os.WriteFile(cfgPath, []byte("{}\n"), 0644)
}

func (g *GeminiInstaller) Status(a *agent.DetectedAgent, scope string) (map[string]string, error) {
	cfgPath, err := a.ResolveHookPath()
	if err != nil {
		return nil, err
	}
	result := map[string]string{}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return result, nil
	}
	var s geminiSettings
	if err := json.Unmarshal(data, &s); err != nil {
		return result, nil
	}
	if s.Hooks != nil {
		if s.Hooks.BeforeTool != "" {
			result["BeforeTool"] = s.Hooks.BeforeTool
		}
		if s.Hooks.AfterTool != "" {
			result["AfterTool"] = s.Hooks.AfterTool
		}
		if s.Hooks.SessionStart != "" {
			result["SessionStart"] = s.Hooks.SessionStart
		}
	}
	return result, nil
}
