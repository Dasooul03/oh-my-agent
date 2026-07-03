package sink

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Dasooul03/oh-my-agent/internal/event"
)

const auditRelDir = ".oma" + string(os.PathSeparator) + "audit"

func AuditDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home dir: %w", err)
	}
	return filepath.Join(home, auditRelDir), nil
}

func todayPath() (string, error) {
	dir, err := AuditDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, time.Now().UTC().Format("2006-01-02")+".jsonl"), nil
}

func Append(evt *event.Event) error {
	path, err := todayPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create audit dir: %w", err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("open audit file: %w", err)
	}
	defer f.Close()

	data, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	if _, err := f.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("write audit event: %w", err)
	}
	return nil
}

// ListFiles returns audit file paths sorted by name (ascending).
func ListFiles() ([]string, error) {
	dir, err := AuditDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".jsonl") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	return files, nil
}

type Filter struct {
	Agent    string
	ToolName string
	Event    string
	Since    time.Time
	Until    time.Time
	Pattern  string // raw string search
}

func (f Filter) Match(evt *event.Event) bool {
	if f.Agent != "" && evt.Agent != f.Agent {
		return false
	}
	if f.ToolName != "" && evt.Tool.Name != f.ToolName {
		return false
	}
	if f.Event != "" && evt.Event != f.Event {
		return false
	}
	if !f.Since.IsZero() && evt.Timestamp.Before(f.Since) {
		return false
	}
	if !f.Until.IsZero() && evt.Timestamp.After(f.Until) {
		return false
	}
	if f.Pattern != "" {
		data, _ := json.Marshal(evt)
		if !strings.Contains(strings.ToLower(string(data)), strings.ToLower(f.Pattern)) {
			return false
		}
	}
	return true
}

// Query reads all audit files and returns matching events.
func Query(filter Filter) ([]event.Event, error) {
	files, err := ListFiles()
	if err != nil {
		return nil, err
	}

	var results []event.Event
	for _, path := range files {
		func() {
			f, err := os.Open(path)
			if err != nil {
				return
			}
			defer f.Close()

			scanner := bufio.NewScanner(f)
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if line == "" {
					continue
				}
				var evt event.Event
				if err := json.Unmarshal([]byte(line), &evt); err != nil {
					continue
				}
				if filter.Match(&evt) {
					results = append(results, evt)
				}
			}
		}()
	}
	return results, nil
}


// Grep searches audit log files for a regex pattern in the raw JSON.
func Grep(pattern string) ([]event.Event, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid pattern: %w", err)
	}

	files, err := ListFiles()
	if err != nil {
		return nil, err
	}

	var results []event.Event
	for _, path := range files {
		func() {
			f, err := os.Open(path)
			if err != nil {
				return
			}
			defer f.Close()

			scanner := bufio.NewScanner(f)
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if line == "" {
					continue
				}
				if re.MatchString(line) {
					var evt event.Event
					if err := json.Unmarshal([]byte(line), &evt); err == nil {
						results = append(results, evt)
					}
				}
			}
		}()
	}
	return results, nil
}
