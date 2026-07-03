package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Dasooul03/oh-my-agent/internal/agent"
)

func init() {
	doctorCmd := &Command{
		Use:   "doctor",
		Short: "Run self-diagnostics: check agent detection, hooks, audit, policy",
		Run: func(args []string) error {
			cat, err := agent.LoadCatalog(catalogPath())
			if err != nil {
				cat, err = agent.LoadCatalog("catalog.json")
				if err != nil {
					return fmt.Errorf("load catalog: %w", err)
				}
			}

			fmt.Println("=== oma doctor ===")
			fmt.Println()

			// 1. Agent detection
			fmt.Println("--- Agent Detection ---")
			detected := cat.Detect()
			if len(detected) == 0 {
				fmt.Println("  No agents found on PATH.")
			}
			for _, da := range detected {
				fmt.Printf("  [%s] %s v%s\n", da.ID, da.Def.DisplayName, da.Version)
				fmt.Printf("        Path: %s\n", da.Path)
				if len(da.Def.Limitations) > 0 {
					for _, l := range da.Def.Limitations {
						fmt.Printf("        鈿? %s\n", l)
					}
				}

				// Check hook config file
				hookPath, err := da.ResolveHookPath()
				if err == nil {
					if _, err := os.Stat(hookPath); err == nil {
						data, _ := os.ReadFile(hookPath)
						if len(data) > 0 {
							fmt.Printf("        Hooks: %s (exists, %d bytes)\n", hookPath, len(data))
						}
					} else {
						fmt.Printf("        Hooks: %s (not found)\n", hookPath)
					}
				}
			}

			// 2. Audit directory
			fmt.Println()
			fmt.Println("--- Audit ---")
			auditDir, err := sinkAuditDir()
			if err != nil {
				fmt.Printf("  Error: %v\n", err)
			} else {
				if entries, err := os.ReadDir(auditDir); err == nil {
					totalSize := int64(0)
					for _, e := range entries {
						if info, err := e.Info(); err == nil {
							totalSize += info.Size()
						}
					}
					fmt.Printf("  Directory: %s\n", auditDir)
					fmt.Printf("  Files: %d, Total size: %d bytes\n", len(entries), totalSize)
				} else {
					fmt.Printf("  Directory: %s (not yet created)\n", auditDir)
				}
			}

			// 3. Policy
			fmt.Println()
			fmt.Println("--- Policy ---")
			policyPath := defaultPolicyPath()
			if _, err := os.Stat(policyPath); err == nil {
				fmt.Printf("  File: %s (exists)\n", policyPath)
			} else {
				fmt.Printf("  File: %s (not found 鈥?run 'oma policy init')\n", policyPath)
			}

			// 4. Binary
			fmt.Println()
			fmt.Println("--- Binary ---")
			exe, err := os.Executable()
			if err == nil {
				fmt.Printf("  Path: %s\n", exe)
			}

			fmt.Println()
			fmt.Println("=== Done ===")
			return nil
		},
	}

	Register(Root(), doctorCmd)
}

// Helper functions to avoid import cycles
func sinkAuditDir() (string, error) {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".oma", "audit"), nil
}

func defaultPolicyPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".oma", "policy.yaml")
}
