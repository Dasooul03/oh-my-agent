package cli

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Dasooul03/oh-my-agent/internal/event"
	"github.com/Dasooul03/oh-my-agent/internal/hook"
	"github.com/Dasooul03/oh-my-agent/internal/policy"
	"github.com/Dasooul03/oh-my-agent/internal/sink"
)

func init() {
	initCmd := &Command{
		Use:   "init",
		Short: "Generate a default oma policy in ~/.oma/policy.yaml",
		Run: func(args []string) error {
			path := policy.DefaultPolicyPath()
			if _, err := os.Stat(path); err == nil {
				return fmt.Errorf("policy file already exists at %s", path)
			}
			if err := policy.SaveConfig(path, policy.DefaultConfig()); err != nil {
				return fmt.Errorf("save policy: %w", err)
			}
			fmt.Printf("Created default policy: %s\n", path)
			return nil
		},
	}

	checkCmd := &Command{
		Use:   "check <agent> <event>",
		Short: "Check an event against policy (internal, exit 0=allow, 2=block)",
		Long: `Reads a hook event JSON from stdin and checks it against
the oma policy. Called by agent hook shims.

Exit codes:
  0 鈥?allow (no matching deny rule)
  2 鈥?block (matching deny rule, reason on stderr)`,
		Run: func(args []string) error {
			if len(args) < 2 {
				return fmt.Errorf("usage: oma policy check <agent> <event>")
			}
			agentName := args[0]
			eventType := args[1]

		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("read stdin: %w", err)
		}

		// Parse policy first
		cfg, policyErr := policy.LoadConfig(policy.DefaultPolicyPath())

		// Decode event
		var decoded *event.Event
		switch agentName {
		case "claude":
			decoded, _ = event.DecodeClaude(data)
		case "gemini":
			decoded, _ = event.DecodeGemini(data)
		case "opencode":
			decoded, _ = event.DecodeOpenCode(data)
		case "codex":
			decoded, _ = event.DecodeCodex(data)
		}

		// Fill in defaults
		if decoded == nil {
			now := time.Now().UTC()
			decoded = &event.Event{
				Timestamp: now,
				Agent:     agentName,
				Event:     eventType,
				Raw:       data,
			}
		}
		if decoded.Timestamp.IsZero() {
			decoded.Timestamp = time.Now().UTC()
		}
		if decoded.Agent == "" {
			decoded.Agent = agentName
		}
		if decoded.Event == "" {
			decoded.Event = eventType
		}

		// Match against policy and set block flag before audit
		if policyErr == nil {
			result := cfg.Match(decoded.Tool.Name, decoded.Tool.Input)
			if result.Result == policy.Block {
				decoded.Tool.Blocked = true
				decoded.Tool.Reason = result.Reason
				// Record blocked event to audit log
				_ = sink.Append(decoded)
				fmt.Fprintf(os.Stderr, "oma: blocked: %s\n", result.Reason)
				os.Exit(2)
				return nil
			}
		}

		// Record allowed event to audit log
		_ = sink.Append(decoded)
		return nil
		},
	}

	installPolicyCmd := &Command{
		Use:   "install [--agents claude,gemini,codex,opencode]",
		Short: "Install policy-check shims (replaces audit-only hooks with blocking hooks)",
		Run: func(args []string) error {
			detected, err := detectAgents()
			if err != nil {
				return fmt.Errorf("detect agents: %w", err)
			}
			if len(detected) == 0 {
				fmt.Println("No agents detected.")
				return nil
			}

			// Ensure policy file exists
			polPath := policy.DefaultPolicyPath()
			if _, err := os.Stat(polPath); os.IsNotExist(err) {
				fmt.Printf("No policy file found at %s\n", polPath)
				fmt.Println("Run 'oma policy init' first.")
				return nil
			}

			installers := map[string]hook.Installer{
				"claude":   &hook.ClaudeInstaller{},
				"gemini":   &hook.GeminiInstaller{},
				"codex":    &hook.CodexInstaller{},
				"opencode": &hook.OpenCodeInstaller{},
			}

			policyShim := getOmaExePath() + " policy check"

			eventMap := map[string][]string{
				"claude":   {"PreToolUse"},
				"gemini":   {"BeforeTool"},
				"codex":    {"PreToolUse"},
				"opencode": {"PreToolUse"},
			}

			installed := 0
			for _, da := range detected {
				inst, ok := installers[da.ID]
				if !ok {
					continue
				}
				events := eventMap[da.ID]
				for _, evt := range events {
					shimCmd := policyShim + " " + da.ID + " " + evt
					// For PowerShell shim, wrap in powershell -Command
					shimCmd = "powershell -ExecutionPolicy Bypass -Command \"" + shimCmd + "\""
					if err := inst.Install(&da, evt, shimCmd, "global"); err != nil {
						fmt.Printf("  [%s] WARN: install policy hook %s: %v\n", da.ID, evt, err)
					}
				}
				fmt.Printf("  [%s] policy hooks installed\n", da.ID)
				installed++
			}
			if installed > 0 {
				fmt.Printf("Policy enforcement active for %d agent(s).\n", installed)
			}
			return nil
		},
	}

	policyCmd := &Command{
		Use:   "policy",
		Short: "Policy management 鈥?define and enforce rules across agents",
		Sub:   []*Command{initCmd, installPolicyCmd, checkCmd},
	}

	Register(Root(), policyCmd)
}

func getOmaExePath() string {
	exe, err := os.Executable()
	if err == nil {
		return exe
	}
	return "oma"
}


