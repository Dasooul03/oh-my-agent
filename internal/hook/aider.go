package hook

import (
	"fmt"

	"github.com/Dasooul03/oh-my-agent/internal/agent"
)

// AiderInstaller is a no-op installer 鈥?Aider has no native hook support.
// Ingestion is done via readonly parsing of ~/.aider.chat.history.md.
type AiderInstaller struct{}

func (a *AiderInstaller) Install(da *agent.DetectedAgent, eventType, shimPath, scope string) error {
	return fmt.Errorf("aider has no native hooks; use 'oma audit ingest-aider' instead")
}

func (a *AiderInstaller) Uninstall(da *agent.DetectedAgent, scope string) error {
	return nil
}

func (a *AiderInstaller) Status(da *agent.DetectedAgent, scope string) (map[string]string, error) {
	return nil, nil
}
