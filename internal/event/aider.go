package event

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// AiderChatHistory represents a parsed aider chat history file.
type AiderChatHistory struct {
	Sessions []AiderSession
}

type AiderSession struct {
	StartTime time.Time
	Messages  []AiderMessage
}

type AiderMessage struct {
	Role    string // "user" or "aider"
	Content string
	Time    time.Time
}

// AiderToolCall represents a tool call extracted from aider output.
type AiderToolCall struct {
	Tool    string
	Args    string
	Content string
}

// ParseAiderHistory parses ~/.aider.chat.history.md and returns all events.
func ParseAiderHistory(path string) ([]Event, error) {
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("home dir: %w", err)
		}
		path = filepath.Join(home, ".aider.chat.history.md")
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	defer f.Close()

	var events []Event
	scanner := bufio.NewScanner(f)

	sessionStart := time.Time{}
	sessionID := ""
	inAiderBlock := false
	var currentAiderContent strings.Builder

	sessionRe := regexp.MustCompile(`^# aider chat (started|continued) at (\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2})`)
	messageRe := regexp.MustCompile(`^#### (.+?):\s*(.*)`)
	toolCallRe := regexp.MustCompile(`^\s*/(\w[\w-]*)\s*(.*)`)

	for scanner.Scan() {
		line := scanner.Text()

		// Detect new session
		if matches := sessionRe.FindStringSubmatch(line); matches != nil {
			if sessionID != "" {
				// Flush any pending aider block
				if inAiderBlock {
					content := currentAiderContent.String()
					extractToolCalls(content, sessionID, sessionStart, &events, toolCallRe)
					currentAiderContent.Reset()
					inAiderBlock = false
				}
			}
			sessionStart, _ = time.Parse("2006-01-02 15:04:05", matches[2])
			sessionID = fmt.Sprintf("aider-%d", sessionStart.Unix())
			events = append(events, Event{
				Timestamp: sessionStart,
				Agent:     "aider",
				Event:     "session.start",
				SessionID: sessionID,
			})
			continue
		}

		if sessionID == "" {
			continue
		}

		// Detect message boundaries
		if msgMatches := messageRe.FindStringSubmatch(line); msgMatches != nil {
			// Flush previous aider block
			if inAiderBlock {
				content := currentAiderContent.String()
				extractToolCalls(content, sessionID, sessionStart, &events, toolCallRe)
				currentAiderContent.Reset()
				inAiderBlock = false
			}

			role := strings.ToLower(strings.TrimSpace(msgMatches[1]))
			if role == "aider" || strings.HasPrefix(role, "aider") {
				inAiderBlock = true
				if len(msgMatches) >= 3 {
					currentAiderContent.WriteString(msgMatches[2])
					currentAiderContent.WriteString("\n")
				}
			}
			continue
		}

		// Accumulate aider output
		if inAiderBlock {
			currentAiderContent.WriteString(line)
			currentAiderContent.WriteString("\n")
		}
	}

	// Flush last block
	if inAiderBlock {
		content := currentAiderContent.String()
		extractToolCalls(content, sessionID, sessionStart, &events, toolCallRe)
	}

	return events, scanner.Err()
}

func extractToolCalls(content, sessionID string, sessionStart time.Time, events *[]Event, toolCallRe *regexp.Regexp) {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		if matches := toolCallRe.FindStringSubmatch(line); matches != nil {
			toolName := matches[1]
			args := strings.TrimSpace(matches[2])

			input := map[string]any{}
			if args != "" {
				input["command"] = args
			}

			*events = append(*events, Event{
				Timestamp: time.Now().UTC(),
				Agent:     "aider",
				Event:     "tool.before",
				SessionID: sessionID,
				Tool: ToolCall{
					Name:  toolName,
					Input: input,
				},
			})
		}
	}
}
