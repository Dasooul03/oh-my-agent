package policy

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Dasooul03/oh-my-agent/internal/yaml"
)

// Rule defines a single policy rule.
type Rule struct {
	Tool    string `yaml:"tool"`
	Pattern string `yaml:"pattern,omitempty"`
	Glob    string `yaml:"glob,omitempty"`
	Reason  string `yaml:"reason,omitempty"`
}

// Config is the top-level policy configuration.
type Config struct {
	Deny []Rule `yaml:"deny"`
	Ask  []Rule `yaml:"ask,omitempty"`
}

// Result of a policy check.
type Result int

const (
	Allow Result = iota
	Block
)

func (r Result) String() string {
	if r == Allow {
		return "allow"
	}
	return "block"
}

// MatchResult contains the outcome of a policy check.
type MatchResult struct {
	Result Result
	Rule   *Rule
	Reason string
}

// DefaultConfig returns a sensible default policy.
func DefaultConfig() *Config {
	return &Config{
		Deny: []Rule{
			{Tool: "bash", Pattern: "rm -rf", Reason: "deny rm -rf"},
			{Tool: "bash", Pattern: "git push --force", Reason: "deny force push"},
		},
		Ask: []Rule{
			{Tool: "edit", Glob: "**/.env*", Reason: "ask before editing .env files"},
			{Tool: "write", Glob: "**/.env*", Reason: "ask before writing .env files"},
		},
	}
}

// LoadConfig reads and parses a policy YAML file.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read policy file: %w", err)
	}
	return ParseConfig(data)
}

// ParseConfig parses policy YAML bytes.
func ParseConfig(data []byte) (*Config, error) {
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		// Try as JSON fallback
		return nil, fmt.Errorf("parse policy: %w", err)
	}

	cfg := &Config{}
	if denyRaw, ok := raw["deny"].([]any); ok {
		for _, item := range denyRaw {
			if r, ok := item.(map[string]any); ok {
				rule := Rule{}
				if t, ok := r["tool"].(string); ok {
					rule.Tool = t
				}
				if p, ok := r["pattern"].(string); ok {
					rule.Pattern = p
				}
				if g, ok := r["glob"].(string); ok {
					rule.Glob = g
				}
				if re, ok := r["reason"].(string); ok {
					rule.Reason = re
				}
				if rule.Reason == "" && rule.Pattern != "" {
					rule.Reason = fmt.Sprintf("deny: %s %s", rule.Tool, rule.Pattern)
				}
				cfg.Deny = append(cfg.Deny, rule)
			}
		}
	}
	if askRaw, ok := raw["ask"].([]any); ok {
		for _, item := range askRaw {
			if r, ok := item.(map[string]any); ok {
				rule := Rule{}
				if t, ok := r["tool"].(string); ok {
					rule.Tool = t
				}
				if p, ok := r["pattern"].(string); ok {
					rule.Pattern = p
				}
				if g, ok := r["glob"].(string); ok {
					rule.Glob = g
				}
				if re, ok := r["reason"].(string); ok {
					rule.Reason = re
				}
				cfg.Ask = append(cfg.Ask, rule)
			}
		}
	}
	return cfg, nil
}

// SaveConfig writes a config to a YAML file.
func SaveConfig(path string, cfg *Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(cfg.Render()), 0644)
}

func (c *Config) Render() string {
	var b strings.Builder
	b.WriteString("# oma policy\n# deny rules block matching tool calls\n")
	b.WriteString("deny:\n")
	for _, r := range c.Deny {
		b.WriteString(fmt.Sprintf("  - tool: %s\n", r.Tool))
		if r.Pattern != "" {
			b.WriteString(fmt.Sprintf("    pattern: %q\n", r.Pattern))
		}
		if r.Glob != "" {
			b.WriteString(fmt.Sprintf("    glob: %q\n", r.Glob))
		}
		if r.Reason != "" {
			b.WriteString(fmt.Sprintf("    reason: %q\n", r.Reason))
		}
	}
	if len(c.Ask) > 0 {
		b.WriteString("ask:\n")
		for _, r := range c.Ask {
			b.WriteString(fmt.Sprintf("  - tool: %s\n", r.Tool))
			if r.Pattern != "" {
				b.WriteString(fmt.Sprintf("    pattern: %q\n", r.Pattern))
			}
			if r.Glob != "" {
				b.WriteString(fmt.Sprintf("    glob: %q\n", r.Glob))
			}
			if r.Reason != "" {
				b.WriteString(fmt.Sprintf("    reason: %q\n", r.Reason))
			}
		}
	}
	return b.String()
}

// Match checks an event against the policy.
// Returns the first matching rule.
func (c *Config) Match(toolName string, args map[string]any) *MatchResult {
	if c == nil {
		return &MatchResult{Result: Allow}
	}

	command := ""
	if args != nil {
		if c, ok := args["command"].(string); ok {
			command = c
		}
	}

	for _, rule := range c.Deny {
		if rule.Tool != "" && !strings.EqualFold(rule.Tool, toolName) {
			continue
		}
		if rule.Pattern != "" && !strings.Contains(command, rule.Pattern) {
			continue
		}
		reason := rule.Reason
		if reason == "" {
			reason = fmt.Sprintf("policy: deny %s (pattern: %s)", toolName, rule.Pattern)
		}
		return &MatchResult{Result: Block, Rule: &rule, Reason: reason}
	}

	return &MatchResult{Result: Allow}
}

// DefaultPolicyPath returns the default policy file location.
func DefaultPolicyPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".oma", "policy.yaml")
}
