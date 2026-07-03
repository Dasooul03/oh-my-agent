package context

import (
	"fmt"
	"strings"
	"time"

	"github.com/Dasooul03/oh-my-agent/internal/event"
	"github.com/Dasooul03/oh-my-agent/internal/sink"
)

// Brief generates a markdown summary of recent audit activity.
// Token budget: ~1500 tokens (~6000 chars for safety).
func Brief(cwd string, since time.Duration) (string, error) {
	filter := sink.Filter{
		Since: time.Now().UTC().Add(-since),
	}
	results, err := sink.Query(filter)
	if err != nil {
		return "", fmt.Errorf("query audit: %w", err)
	}

	// Filter by cwd if specified
	var filtered []event.Event
	for _, evt := range results {
		if cwd != "" && evt.Cwd != "" && !strings.Contains(evt.Cwd, cwd) {
			continue
		}
		filtered = append(filtered, evt)
	}

	if len(filtered) == 0 {
		return "## oma context\nNo recent activity in this worktree.\n", nil
	}

	// Count stats
	agents := map[string]int{}
	events := map[string]int{}
	tools := map[string]int{}
	blocked := 0
	var lastEvent *event.Event
	files := map[string]bool{}

	for _, evt := range filtered {
		agents[evt.Agent]++
		events[evt.Event]++
		if evt.Tool.Name != "" {
			tools[evt.Tool.Name]++
		}
		if evt.Tool.Blocked {
			blocked++
		}
		if cmd, ok := evt.Tool.Input["command"].(string); ok {
			// Extract filenames from command
			for _, word := range strings.Fields(cmd) {
				if strings.Contains(word, ".") && !strings.HasPrefix(word, "-") {
					files[word] = true
				}
			}
		}
		lastEvent = &evt
	}

	// Build markdown brief
	var b strings.Builder
	b.WriteString("## oma context (auto)\n\n")

	// Session summary line
	var agentParts []string
	for name, count := range agents {
		agentParts = append(agentParts, fmt.Sprintf("%s(%d)", name, count))
	}
	b.WriteString(fmt.Sprintf("- %d events across %s, %d blocked\n",
		len(filtered), strings.Join(agentParts, "/"), blocked))

	// Last action
	if lastEvent != nil {
		ago := time.Since(lastEvent.Timestamp).Truncate(time.Second)
		action := fmt.Sprintf("%s (%s)", lastEvent.Tool.Name, ago.String())
		if cmd, ok := lastEvent.Tool.Input["command"].(string); ok {
			action = fmt.Sprintf("%s `%s`", action, truncateStr(cmd, 60))
		}
		b.WriteString(fmt.Sprintf("- Last action (%s ago, %s): %s\n",
			formatDuration(ago), lastEvent.Agent, action))
		if lastEvent.Tool.Blocked {
			b.WriteString(fmt.Sprintf("  - 鉀?Blocked: %s\n", lastEvent.Tool.Reason))
		}
	}

	// Files touched
	if len(files) > 0 {
		var flist []string
		for f := range files {
			if len(flist) < 10 {
				flist = append(flist, f)
			}
		}
		b.WriteString(fmt.Sprintf("- Files touched: %s\n", strings.Join(flist, ", ")))
	}

	// Blocked events
	if blocked > 0 {
		b.WriteString("- Blocked actions:\n")
		for _, evt := range filtered {
			if evt.Tool.Blocked {
				b.WriteString(fmt.Sprintf("  - `%s` (%s): %s\n",
					evt.SessionID, evt.Agent, evt.Tool.Reason))
			}
		}
	}

	// Trim to token budget (~6000 chars)
	result := b.String()
	if len(result) > 6000 {
		result = result[:6000] + "\n... (truncated)\n"
	}

	return result, nil
}

func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func formatDuration(d time.Duration) string {
	if d >= 24*time.Hour {
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
	if d >= time.Hour {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	if d >= time.Minute {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%ds", int(d.Seconds()))
}
