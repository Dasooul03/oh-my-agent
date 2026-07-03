package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/Dasooul03/oh-my-agent/internal/context"
	"github.com/Dasooul03/oh-my-agent/internal/hook"
)

func init() {
	briefCmd := &Command{
		Use:   "brief [--cwd DIR] [--since 24h]",
		Short: "Generate markdown summary of recent audit activity (for SessionStart hooks)",
		Run: func(args []string) error {
			cwd := ""
			since := 24 * time.Hour
			for i := 0; i < len(args); i++ {
				switch {
				case args[i] == "--cwd" && i+1 < len(args):
					i++
					cwd = args[i]
				case strings.HasPrefix(args[i], "--cwd="):
					cwd = strings.TrimPrefix(args[i], "--cwd=")
				case args[i] == "--since" && i+1 < len(args):
					i++
					if d, err := time.ParseDuration(args[i]); err == nil {
						since = d
					}
				case strings.HasPrefix(args[i], "--since="):
					if d, err := time.ParseDuration(strings.TrimPrefix(args[i], "--since=")); err == nil {
						since = d
					}
				}
			}
			brief, err := context.Brief(cwd, since)
			if err != nil {
				return fmt.Errorf("generate brief: %w", err)
			}
			fmt.Print(brief)
			return nil
		},
	}

	installCtxCmd := &Command{
		Use:   "install [--agents claude,gemini,codex,opencode]",
		Short: "Install SessionStart hooks that inject audit context brief",
		Run: func(args []string) error {
			targets := map[string]bool{
				"claude":   false,
				"gemini":   false,
				"codex":    false,
				"opencode": false,
			}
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

			installers := map[string]hook.Installer{
				"claude":   &hook.ClaudeInstaller{},
				"gemini":   &hook.GeminiInstaller{},
				"codex":    &hook.CodexInstaller{},
				"opencode": &hook.OpenCodeInstaller{},
			}

			eventMap := map[string][]string{
				"claude":   {"SessionStart", "UserPromptSubmit"},
				"gemini":   {"SessionStart"},
				"codex":    {"SessionStart"},
				"opencode": {"session.start"},
			}

			installed := 0
			for _, da := range detected {
				if !targets[da.ID] {
					continue
				}
				inst, ok := installers[da.ID]
				if !ok {
					continue
				}

				shimCmd := getOmaExePath() + " context brief --cwd . --since 24h"
				shimCmd = "powershell -ExecutionPolicy Bypass -Command \"" + shimCmd + "\""

				events := eventMap[da.ID]
				for _, evt := range events {
					if err := inst.Install(&da, evt, shimCmd, "global"); err != nil {
						fmt.Printf("  [%s] WARN: install context hook %s: %v\n", da.ID, evt, err)
					}
				}
				fmt.Printf("  [%s] context hooks installed (SessionStart injection)\n", da.ID)
				installed++
			}
			if installed == 0 {
				fmt.Println("No supported agents detected.")
			}
			return nil
		},
	}

	uninstallCtxCmd := &Command{
		Use:   "uninstall [--agents claude,gemini,codex,opencode]",
		Short: "Remove SessionStart context injection hooks",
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
						fmt.Printf("  [%s] context hooks removed\n", da.ID)
						removed++
					}
				}
			}
			if removed == 0 {
				fmt.Println("No agent context hooks to remove.")
			}
			return nil
		},
	}

	contextCmd := &Command{
		Use:   "context",
		Short: "Context feedback (pipeline A: SessionStart brief injection)",
		Sub:   []*Command{briefCmd, installCtxCmd, uninstallCtxCmd},
	}

	Register(Root(), contextCmd)
}
