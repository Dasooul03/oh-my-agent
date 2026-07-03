package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Dasooul03/oh-my-agent/internal/agent"
	"github.com/Dasooul03/oh-my-agent/internal/event"
	"github.com/Dasooul03/oh-my-agent/internal/hook"
	"github.com/Dasooul03/oh-my-agent/internal/sink"
)

var catalogPath = func() string {
	// Resolve relative to the binary location.
	exe, _ := os.Executable()
	if exe != "" {
		return filepath.Join(filepath.Dir(exe), "catalog.json")
	}
	return "catalog.json"
}

func detectAgents() ([]agent.DetectedAgent, error) {
	cat, err := agent.LoadCatalog(catalogPath())
	if err != nil {
		// Try relative to cwd
		cat, err = agent.LoadCatalog("catalog.json")
		if err != nil {
			return nil, fmt.Errorf("load catalog: %w", err)
		}
	}
	return cat.Detect(), nil
}

func init() {
	installCmd := &Command{
		Use:   "install [--agents claude,gemini,codex,opencode]",
		Short: "Install audit hooks for one or more agents",
		Long: `Detects agents on PATH and installs oma hook shims into each agent's
hook configuration file (settings.json, config.toml, hooks.yaml).

Hooks pipe the agent's tool call events to oma for unified audit logging.`,
		Run: func(args []string) error {
			targets := map[string]bool{
				"claude":   false,
				"gemini":   false,
				"codex":    false,
				"opencode": false,
			}
			// Parse --agents flag from remaining args
			agentsFilter := ""
			for i, a := range args {
				if a == "--agents" && i+1 < len(args) {
					agentsFilter = args[i+1]
					break
				}
				if strings.HasPrefix(a, "--agents=") {
					agentsFilter = strings.TrimPrefix(a, "--agents=")
					break
				}
			}
			if agentsFilter != "" {
				for _, name := range strings.Split(agentsFilter, ",") {
					name = strings.TrimSpace(name)
					if _, ok := targets[name]; ok {
						targets[name] = true
					}
				}
			} else {
				// Default: all agents
				for k := range targets {
					targets[k] = true
				}
			}

			detected, err := detectAgents()
			if err != nil {
				return fmt.Errorf("detect agents: %w", err)
			}
			if len(detected) == 0 {
				fmt.Println("No AI coding agents detected on PATH.")
				fmt.Println("Install one of: claude, gemini, codex, opencode")
				return nil
			}

			// Find the shim template
			shimDir := filepath.Join(filepath.Dir(catalogPath()), "shim")
			if _, err := os.Stat(shimDir); os.IsNotExist(err) {
				shimDir = filepath.Join("shim")
			}

			installers := map[string]hook.Installer{
				"claude":   &hook.ClaudeInstaller{},
				"gemini":   &hook.GeminiInstaller{},
				"codex":    &hook.CodexInstaller{},
				"opencode": &hook.OpenCodeInstaller{},
			}

			var eventMap = map[string][]string{
				"claude":   {"PreToolUse", "PostToolUse"},
				"gemini":   {"BeforeTool", "AfterTool", "SessionStart"},
				"codex":    {"PreToolUse"},
				"opencode": {"PreToolUse", "PostToolUse"},
			}

			installed := 0
			for _, da := range detected {
				if !targets[da.ID] {
					continue
				}

				shimPath, err := createAgentShim(da, shimDir)
				if err != nil {
					fmt.Printf("  [%s] WARN: create shim: %v\n", da.ID, err)
					continue
				}

				inst, ok := installers[da.ID]
				if !ok {
					fmt.Printf("  [%s] SKIP: no installer for agent type\n", da.ID)
					continue
				}

				events := eventMap[da.ID]
				for _, evt := range events {
					if err := inst.Install(&da, evt, shimPath, "global"); err != nil {
						fmt.Printf("  [%s] WARN: install hook %s: %v\n", da.ID, evt, err)
					}
				}

				limitations := ""
				if len(da.Def.Limitations) > 0 {
					limitations = " (" + strings.Join(da.Def.Limitations, "; ") + ")"
				}
				fmt.Printf("  [%s] %s v%s at %s%s\n", da.ID, da.Def.DisplayName, da.Version, da.Path, limitations)
				installed++
			}

			if installed == 0 {
				fmt.Println("No matching agents found. Use --agents to specify which to install.")
				return nil
			}
			fmt.Printf("\nInstalled hooks for %d agent(s). Audit events will be written to %s\n",
				installed, getAuditDirDisplay())
			return nil
		},
	}

	uninstallCmd := &Command{
		Use:   "uninstall [--agents claude,gemini,codex,opencode]",
		Short: "Remove audit hooks installed by oma",
		Run: func(args []string) error {
			detected, err := detectAgents()
			if err != nil {
				return fmt.Errorf("detect agents: %w", err)
			}
			installers := map[string]hook.Installer{
				"claude":   &hook.ClaudeInstaller{},
				"gemini":   &hook.GeminiInstaller{},
				"codex":    &hook.CodexInstaller{},
				"opencode": &hook.OpenCodeInstaller{},
			}
			removed := 0
			for _, da := range detected {
				if inst, ok := installers[da.ID]; ok {
					if err := inst.Uninstall(&da, "global"); err != nil {
						fmt.Printf("  [%s] WARN: uninstall: %v\n", da.ID, err)
					} else {
						fmt.Printf("  [%s] hooks removed\n", da.ID)
						removed++
					}
				}
			}
			if removed == 0 {
				fmt.Println("No agent hooks to remove.")
			}
			return nil
		},
	}

	logCmd := &Command{
		Use:   "log [--agent X] [--since 24h] [--tool bash] [--event tool.before]",
		Short: "Show audit log entries",
		Run: func(args []string) error {
			filter := sink.Filter{}
			for i := 0; i < len(args); i++ {
				switch {
				case args[i] == "--agent" && i+1 < len(args):
					i++
					filter.Agent = args[i]
				case strings.HasPrefix(args[i], "--agent="):
					filter.Agent = strings.TrimPrefix(args[i], "--agent=")
				case args[i] == "--tool" && i+1 < len(args):
					i++
					filter.ToolName = args[i]
				case strings.HasPrefix(args[i], "--tool="):
					filter.ToolName = strings.TrimPrefix(args[i], "--tool=")
				case args[i] == "--event" && i+1 < len(args):
					i++
					filter.Event = args[i]
				case strings.HasPrefix(args[i], "--event="):
					filter.Event = strings.TrimPrefix(args[i], "--event=")
				case args[i] == "--since" && i+1 < len(args):
					i++
					d, err := time.ParseDuration(args[i])
					if err == nil {
						filter.Since = time.Now().UTC().Add(-d)
					}
				case strings.HasPrefix(args[i], "--since="):
					d, err := time.ParseDuration(strings.TrimPrefix(args[i], "--since="))
					if err == nil {
						filter.Since = time.Now().UTC().Add(-d)
					}
				}
			}

			results, err := sink.Query(filter)
			if err != nil {
				return fmt.Errorf("query audit: %w", err)
			}
			if len(results) == 0 {
				fmt.Println("No matching audit entries.")
				return nil
			}
			fmt.Printf("Found %d entries:\n\n", len(results))
			for _, evt := range results {
				ts := evt.Timestamp.Format("15:04:05")
				blocked := ""
				if evt.Tool.Blocked {
					blocked = " BLOCKED"
				}
				fmt.Printf("  %s  %-8s %-15s %s%s\n",
					ts, evt.Agent, evt.Event, evt.Tool.Name, blocked)
				if evt.Tool.Name != "" && len(evt.Tool.Input) > 0 {
					cmd, _ := evt.Tool.Input["command"].(string)
					if cmd != "" {
						fmt.Printf("         command: %s\n", truncate(cmd, 80))
					}
				}
			}
			return nil
		},
	}

	grepCmd := &Command{
		Use:   "grep <pattern>",
		Short: "Search audit logs for a pattern (regex)",
		Run: func(args []string) error {
			if len(args) < 1 {
				return fmt.Errorf("usage: oma audit grep <pattern>")
			}
			results, err := sink.Grep(args[0])
			if err != nil {
				return fmt.Errorf("grep: %w", err)
			}
			if len(results) == 0 {
				fmt.Println("No matches found.")
				return nil
			}
			fmt.Printf("Found %d matches:\n\n", len(results))
			for _, evt := range results {
				ts := evt.Timestamp.Format("15:04:05")
				fmt.Printf("  %s  %-8s %-15s %s\n", ts, evt.Agent, evt.Event, evt.Tool.Name)
			}
			return nil
		},
	}

	replayCmd := &Command{
		Use:   "replay <session-id>",
		Short: "Replay a session timeline from audit logs",
		Run: func(args []string) error {
			if len(args) < 1 {
				return fmt.Errorf("usage: oma audit replay <session-id>")
			}
			sessionID := args[0]
			results, err := sink.Query(sink.Filter{})
			if err != nil {
				return fmt.Errorf("query audit: %w", err)
			}
			var session []event.Event
			for _, evt := range results {
				if evt.SessionID == sessionID {
					session = append(session, evt)
				}
			}
			if len(session) == 0 {
				fmt.Printf("No events found for session %q\n", sessionID)
				return nil
			}
			fmt.Printf("Session %s 鈥?%d events\n\n", sessionID, len(session))
			for _, evt := range session {
				ts := evt.Timestamp.Format("15:04:05")
				fmt.Printf("  %s  %-8s %-15s ", ts, evt.Agent, evt.Event)
				if evt.Tool.Name != "" {
					fmt.Printf("%s", evt.Tool.Name)
					if cmd, _ := evt.Tool.Input["command"].(string); cmd != "" {
						fmt.Printf(" %s", truncate(cmd, 60))
					}
				}
				fmt.Println()
			}
			return nil
		},
	}

	ingestAiderCmd := &Command{
		Use:   "ingest-aider [--history PATH]",
		Short: "Read-only ingest aider chat history into the audit log",
		Long: `Parses ~/.aider.chat.history.md and appends tool call events to the audit log.
Aider has no native hook support, so this readonly ingestion is the only way to
track aider activity in the oma audit timeline.

By default reads ~/.aider.chat.history.md. Use --history to specify a custom path.`,
		Run: func(args []string) error {
			path := ""
			for i := 0; i < len(args); i++ {
				if args[i] == "--history" && i+1 < len(args) {
					i++
					path = args[i]
				}
				if strings.HasPrefix(args[i], "--history=") {
					path = strings.TrimPrefix(args[i], "--history=")
				}
			}
			events, err := event.ParseAiderHistory(path)
			if err != nil {
				return fmt.Errorf("parse aider history: %w", err)
			}
			if len(events) == 0 {
				fmt.Println("No aider events found to ingest.")
				return nil
			}
			ingested := 0
			for _, evt := range events {
				if err := sink.Append(&evt); err != nil {
					fmt.Printf("  WARN: append event: %v\n", err)
					continue
				}
				ingested++
			}
			fmt.Printf("Ingested %d aider events into audit log.\n", ingested)
			return nil
		},
	}

	auditCmd := &Command{
		Use:   "audit",
		Short: "Audit log management",
		Sub:   []*Command{installCmd, uninstallCmd, logCmd, grepCmd, replayCmd, ingestAiderCmd},
	}

	Register(Root(), auditCmd)
}

func createAgentShim(da agent.DetectedAgent, shimDir string) (string, error) {
	// Read the shim template
	shimTemplate := filepath.Join(shimDir, "hook.ps1")
	templateData, err := os.ReadFile(shimTemplate)
	if err != nil {
		return "", fmt.Errorf("read shim template: %w", err)
	}

	// Determine where to put the agent-specific shim
	targetDir := filepath.Join(getOhmHome(), "shims")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", fmt.Errorf("create shims dir: %w", err)
	}

	shimPath := filepath.Join(targetDir, da.ID+".ps1")

	// Generate shim with agent name baked in
	content := strings.ReplaceAll(string(templateData), "{{AGENT}}", da.ID)
	if err := os.WriteFile(shimPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("write shim: %w", err)
	}

	return shimPath, nil
}

func getOhmHome() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".oma")
}

func getAuditDirDisplay() string {
	d, err := sink.AuditDir()
	if err != nil {
		return "~/.oma/audit/"
	}
	return d
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
