package cli

import (
	"flag"
	"fmt"
	"os"
)

type Command struct {
	Use     string
	Short   string
	Long    string
	Run     func(args []string) error
	Sub     []*Command
	Flags   *flag.FlagSet
}

func (c *Command) lookup(name string) *Command {
	for _, sub := range c.Sub {
		cmdName, _, _ := stringsCut(sub.Use, " ")
		if cmdName == name {
			return sub
		}
	}
	return nil
}

func stringsCut(s, sep string) (string, string, bool) {
	if i := indexOf(s, sep); i >= 0 {
		return s[:i], s[i+len(sep):], true
	}
	return s, "", false
}

func indexOf(s, sep string) int {
	n := len(sep)
	if n == 0 {
		return 0
	}
	for i := 0; i <= len(s)-n; i++ {
		if s[i:i+n] == sep {
			return i
		}
	}
	return -1
}

func (c *Command) isLeaf() bool {
	return len(c.Sub) == 0
}

func (c *Command) help() {
		fmt.Fprintf(os.Stderr, "Usage: oma")
	if c.Use != "" {
		fmt.Fprintf(os.Stderr, " %s", c.Use)
	}
	if !c.isLeaf() {
		fmt.Fprintf(os.Stderr, " <command>")
	}
	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr)
	if c.Long != "" {
		fmt.Fprintln(os.Stderr, c.Long)
	} else if c.Short != "" {
		fmt.Fprintln(os.Stderr, c.Short)
	}
	if !c.isLeaf() {
		fmt.Fprintln(os.Stderr)
		fmt.Fprintln(os.Stderr, "Commands:")
		for _, sub := range c.Sub {
			name, _, _ := stringsCut(sub.Use, " ")
			fmt.Fprintf(os.Stderr, "  %-20s %s\n", name, sub.Short)
		}
	}
}

var root = &Command{
	Use:   "",
	Short: "Oh-My-Agent 鈥?cross-agent audit, policy, and context feedback",
	Long: `oma is a cross-agent governance layer for AI coding agents.
It provides unified audit logging, policy enforcement, and context
feedback injection across Claude Code, Gemini CLI, OpenCode, and Codex.`,
}

func Register(parent *Command, sub *Command) {
	parent.Sub = append(parent.Sub, sub)
}

func Root() *Command {
	return root
}

func Run(args []string) error {
	if len(args) == 0 {
		root.help()
		return nil
	}
	return dispatch(root, args)
}

func dispatch(parent *Command, args []string) error {
	name := args[0]
	rest := args[1:]

	if name == "--help" || name == "-h" {
		parent.help()
		return nil
	}

	cmd := parent.lookup(name)
	if cmd == nil {
		return fmt.Errorf("unknown command: %s\nRun 'oma --help' for usage.", name)
	}

	// If the command is a leaf (has a Run function), execute it
	if cmd.Run != nil {
		if cmd.Flags != nil {
			if err := cmd.Flags.Parse(rest); err != nil {
				return err
			}
			rest = cmd.Flags.Args()
		}
		return cmd.Run(rest)
	}

	// Otherwise, check for subcommands
	if len(rest) == 0 || rest[0] == "--help" || rest[0] == "-h" {
		cmd.help()
		return nil
	}
	return dispatch(cmd, rest)
}

func init() {
	if root.Sub == nil {
		root.Sub = make([]*Command, 0)
	}
}
