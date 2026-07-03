package hook

import "github.com/Dasooul03/oh-my-agent/internal/agent"

// Installer writes hook configurations for a given agent.
type Installer interface {
	// Install installs a hook for the given event type, pointing to the shim script.
	// scope: "global" (user home) or "project" (cwd/.claude etc.)
	Install(a *agent.DetectedAgent, eventType, shimPath, scope string) error

	// Uninstall removes hooks previously installed by oma.
	Uninstall(a *agent.DetectedAgent, scope string) error

	// Status reports whether hooks are currently installed.
	Status(a *agent.DetectedAgent, scope string) (map[string]string, error)
}
