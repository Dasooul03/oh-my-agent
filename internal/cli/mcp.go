package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Dasooul03/oh-my-agent/internal/mcp"
)

func init() {
	serveCmd := &Command{
		Use:   "serve",
		Short: "Start the oma MCP server (stdio JSON-RPC)",
		Long:  `Runs a stdio-based MCP server that exposes audit and policy tools. Reads JSON-RPC requests from stdin and writes responses to stdout. Intended to be configured as an MCP server in agent settings (Claude Desktop, OpenCode, etc.).`,
		Run: func(args []string) error {
			fmt.Fprintf(os.Stderr, "oma MCP server starting...\n")
			return mcp.Serve()
		},
	}

	installMCpCmd := &Command{
		Use:   "install [--agents claude,opencode]",
		Short: "Install oma MCP server config for agents",
		Run: func(args []string) error {
			exePath, _ := os.Executable()
			if exePath == "" {
				exePath = "oma"
			}

			detected, err := detectAgents()
			if err != nil {
				return fmt.Errorf("detect agents: %w", err)
			}

			installed := 0
			for _, da := range detected {
				switch da.ID {
				case "claude":
					if err := installClaudeMCPSetting(exePath); err != nil {
						fmt.Printf("  [claude] WARN: %v\n", err)
						continue
					}
				case "opencode":
					if err := installOpenCodeMCPSetting(exePath); err != nil {
						fmt.Printf("  [opencode] WARN: %v\n", err)
						continue
					}
				default:
					fmt.Printf("  [%s] MCP install not supported (use config manually)\n", da.ID)
					continue
				}
				fmt.Printf("  [%s] MCP server configured\n", da.ID)
				installed++
			}
			if installed == 0 {
				fmt.Println("No supported agents detected.")
			}
			return nil
		},
	}

	uninstallMCpCmd := &Command{
		Use:   "uninstall [--agents claude,opencode]",
		Short: "Remove oma MCP server config from agents",
		Run: func(args []string) error {
			removed := 0
			for _, path := range []string{
				filepath.Join(os.Getenv("USERPROFILE"), ".claude", "mcp.json"),
				filepath.Join(os.Getenv("USERPROFILE"), ".config", "opencode", "mcp.json"),
			} {
				if _, err := os.Stat(path); err == nil {
					if err := os.Remove(path); err != nil {
						fmt.Printf("  WARN: remove %s: %v\n", path, err)
					} else {
						fmt.Printf("  Removed %s\n", path)
						removed++
					}
				}
			}
			if removed == 0 {
				fmt.Println("No oma MCP server config found.")
			}
			return nil
		},
	}

	mcpCmd := &Command{
		Use:   "mcp",
		Short: "MCP server management (pipeline B: active query via MCP protocol)",
		Sub:   []*Command{serveCmd, installMCpCmd, uninstallMCpCmd},
	}

	Register(Root(), mcpCmd)
}

func installClaudeMCPSetting(exePath string) error {
	claudeDir := filepath.Join(os.Getenv("USERPROFILE"), ".claude")
	if err := os.MkdirAll(claudeDir, 0755); err != nil {
		return err
	}

	mcpConfig := map[string]any{
		"mcpServers": map[string]any{
			"oma": map[string]any{
				"command": exePath,
				"args":    []string{"mcp", "serve"},
			},
		},
	}

	cfgPath := filepath.Join(claudeDir, "mcp.json")
	data, _ := marshalJSON(mcpConfig)
	return os.WriteFile(cfgPath, data, 0644)
}

func installOpenCodeMCPSetting(exePath string) error {
	cfgDir := filepath.Join(os.Getenv("USERPROFILE"), ".config", "opencode")
	if err := os.MkdirAll(cfgDir, 0755); err != nil {
		return err
	}

	cfgPath := filepath.Join(cfgDir, "mcp.json")
	mcpConfig := map[string]any{
		"mcpServers": map[string]any{
			"oma": map[string]any{
				"command": exePath,
				"args":    []string{"mcp", "serve"},
			},
		},
	}
	data, _ := marshalJSON(mcpConfig)
	return os.WriteFile(cfgPath, data, 0644)
}
