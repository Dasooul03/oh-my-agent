package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type Catalog struct {
	Agents map[string]AgentDef `json:"agents"`
}

type HookConfigDef struct {
	Path      string            `json:"path"`
	Format    string            `json:"format"`
	EventMap  map[string]string `json:"event_map"`
	HookKey   []string          `json:"hook_key_path"`
}

type AgentDef struct {
	DisplayName   string        `json:"display_name"`
	Binary        string        `json:"binary"`
	VersionFlag   string        `json:"version_flag"`
	VersionRegex  string        `json:"version_regex"`
	FallbackPaths []string      `json:"fallback_paths,omitempty"`
	HookConfig    HookConfigDef `json:"hook_config"`
	Platforms     []string      `json:"platforms"`
	Limitations   []string      `json:"limitations,omitempty"`
}

type DetectedAgent struct {
	ID      string   `json:"-"`
	Def     AgentDef
	Path    string   `json:"path"`
	Version string   `json:"version"`
}

func LoadCatalog(path string) (*Catalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read catalog: %w", err)
	}
	var c Catalog
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse catalog: %w", err)
	}
	return &c, nil
}

func (c *Catalog) Detect() []DetectedAgent {
	var result []DetectedAgent
	for id, def := range c.Agents {
		path, err := exec.LookPath(def.Binary)
		if err != nil {
			// Try fallback paths: user-configured paths in catalog, then standard platform paths
			path = findFallback(def.FallbackPaths)
			if path == "" {
				path = findStandardPlatformPath(id)
			}
			if path == "" {
				continue
			}
		}
		version := probeVersion(path, def.VersionFlag, def.VersionRegex)
		result = append(result, DetectedAgent{
			ID:      id,
			Def:     def,
			Path:    path,
			Version: version,
		})
	}
	return result
}

// findFallback checks a list of candidate paths and returns the first executable found.
func findFallback(candidates []string) string {
	for _, p := range candidates {
		expanded := os.ExpandEnv(p)
		if fi, err := os.Stat(expanded); err == nil && !fi.IsDir() {
			return expanded
		}
	}
	return ""
}

// findStandardPlatformPath checks well-known install locations per agent and platform.
// These are the paths set by official installers, not machine-specific guesses.
func findStandardPlatformPath(agentID string) string {
	home, _ := os.UserHomeDir()
	localAppData := os.Getenv("LOCALAPPDATA")
	appData := os.Getenv("APPDATA")

	switch agentID {
	case "codex":
		// Official Codex CLI installer locations per platform
		candidates := []string{
			filepath.Join(localAppData, "OpenAI", "Codex", "bin", "codex.exe"),                    // Windows
			filepath.Join(home, ".codex", ".sandbox-bin", "codex"),                                 // Windows/Linux fallback
			filepath.Join(home, "Library", "Application Support", "Codex", "bin", "codex"),         // macOS
		}
		for _, p := range candidates {
			if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
				return p
			}
		}

	case "opencode":
		// OpenCode npm package + desktop app locations
		npmPrefix := npmGlobalPrefix()
		candidates := []string{
			filepath.Join(npmPrefix, "opencode.exe"),                        // Windows npm global
			filepath.Join(npmPrefix, "opencode"),                             // Unix npm global
			filepath.Join(npmPrefix, "opencode.cmd"),                         // Windows npm global cmd
			filepath.Join(appData, "npm", "opencode.exe"),                    // Default npm prefix Windows
			filepath.Join(appData, "npm", "opencode.cmd"),
			filepath.Join(localAppData, "Programs", "@opencode-aidesktop", "OpenCode.exe"), // Desktop app
			filepath.Join(home, ".npm-global", "bin", "opencode"),            // Common Linux alternative
			filepath.Join(home, ".npm-global", "bin", "opencode.cmd"),
		}
		for _, p := range candidates {
			if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
				return p
			}
		}

	case "gemini":
		candidates := []string{
			filepath.Join(appData, "npm", "gemini.exe"),
			filepath.Join(appData, "npm", "gemini.cmd"),
			filepath.Join(home, ".npm-global", "bin", "gemini"),
		}
		for _, p := range candidates {
			if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
				return p
			}
		}

	case "aider":
		// Aider is pip-installed; check common Python script locations
		candidates := []string{
			filepath.Join(home, ".local", "bin", "aider"),                   // Linux/macOS pip --user
			filepath.Join(appData, "Python", "Scripts", "aider.exe"),        // Windows Python Scripts
			filepath.Join(localAppData, "Programs", "Python", "Scripts", "aider.exe"), // Windows Python
			"/usr/local/bin/aider",
		}
		for _, p := range candidates {
			if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
				return p
			}
		}
	}
	return ""
}

// npmGlobalPrefix returns the npm global install prefix, or a sensible default.
func npmGlobalPrefix() string {
	// Try `npm prefix -g` first
	cmd := exec.Command("npm", "prefix", "-g")
	out, err := cmd.Output()
	if err == nil {
		return strings.TrimSpace(string(out))
	}
	// Fallback to common defaults
	appData := os.Getenv("APPDATA")
	home, _ := os.UserHomeDir()
	if appData != "" {
		return filepath.Join(appData, "npm")
	}
	if home != "" {
		return filepath.Join(home, ".npm-global")
	}
	return "/usr/local"
}

func probeVersion(path, flag, pattern string) string {
	args := strings.Fields(flag)
	cmd := exec.Command(path, args...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return strings.TrimSpace(string(out))
	}
	matches := re.FindStringSubmatch(string(out))
	if len(matches) >= 2 {
		return matches[1]
	}
	return strings.TrimSpace(string(out))
}

func (a *DetectedAgent) ResolveHookPath() (string, error) {
	p := a.Def.HookConfig.Path
	if strings.HasPrefix(p, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("cannot resolve home dir: %w", err)
		}
		p = filepath.Join(home, p[1:])
	}
	return p, nil
}
