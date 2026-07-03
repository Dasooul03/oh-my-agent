// Package toml is a minimal TOML parser for the subset used by Codex config.toml.
// Supports: [sections], key = "value", key = true/false, inline tables, arrays.
package toml

import (
	"fmt"
	"strconv"
	"strings"
)

func Unmarshal(data []byte, out any) error {
	p := parser{lines: strings.Split(string(data), "\n")}
	p.parse()
	if p.err != nil {
		return p.err
	}
	// Copy into target
	if m, ok := out.(*map[string]any); ok {
		*m = p.result
	}
	return nil
}

type parser struct {
	lines  []string
	pos    int
	result map[string]any
	curSec map[string]any
	curKey string
	err    error
}

func (p *parser) parse() {
	p.result = make(map[string]any)
	for {
		line, ok := p.nextLine()
		if !ok {
			return
		}
		p.parseLine(line)
	}
}

func (p *parser) nextLine() (string, bool) {
	for p.pos < len(p.lines) {
		line := p.lines[p.pos]
		p.pos++
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
			continue
		}
		return line, true
	}
	return "", false
}

func (p *parser) parseLine(line string) {
	trimmed := strings.TrimSpace(line)

	// Section header [section] or [section.sub]
	if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
		secName := trimmed[1 : len(trimmed)-1]
		p.curKey = secName
		p.curSec = make(map[string]any)
		p.result[secName] = p.curSec
		return
	}

	// Key = value
	eqIdx := strings.Index(trimmed, "=")
	if eqIdx < 0 {
		return
	}
	key := strings.TrimSpace(trimmed[:eqIdx])
	val := strings.TrimSpace(trimmed[eqIdx+1:])
	parsed := p.parseValue(val)

	if p.curSec != nil {
		p.curSec[key] = parsed
	} else {
		p.result[key] = parsed
	}
}

func (p *parser) parseValue(val string) any {
	// Quoted string
	if (strings.HasPrefix(val, "\"") && strings.HasSuffix(val, "\"")) ||
		(strings.HasPrefix(val, "'") && strings.HasSuffix(val, "'")) {
		return val[1 : len(val)-1]
	}

	// Boolean
	if val == "true" {
		return true
	}
	if val == "false" {
		return false
	}

	// Number
	if f, err := strconv.ParseFloat(val, 64); err == nil {
		return f
	}
	if i, err := strconv.ParseInt(val, 10, 64); err == nil {
		return i
	}

	// Inline table { key = value, ... }
	if strings.HasPrefix(val, "{") && strings.HasSuffix(val, "}") {
		inner := val[1 : len(val)-1]
		m := make(map[string]any)
		for _, pair := range strings.Split(inner, ",") {
			pair = strings.TrimSpace(pair)
			if pair == "" {
				continue
			}
			eq := strings.Index(pair, "=")
			if eq < 0 {
				continue
			}
			k := strings.TrimSpace(pair[:eq])
			v := p.parseValue(strings.TrimSpace(pair[eq+1:]))
			m[k] = v
		}
		return m
	}

	// Array [ val, val, ... ]
	if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
		inner := val[1 : len(val)-1]
		var arr []any
		for _, item := range strings.Split(inner, ",") {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			arr = append(arr, p.parseValue(item))
		}
		return arr
	}

	// Unquoted string
	return val
}

func Marshal(m map[string]any) ([]byte, error) {
	var b strings.Builder
	for _, section := range []string{"hooks", "advanced", "mcp", "tools"} {
		val, ok := m[section]
		if !ok {
			continue
		}
		sub, ok := val.(map[string]any)
		if !ok {
			continue
		}
		b.WriteString(fmt.Sprintf("[%s]\n", section))
		for k, v := range sub {
			b.WriteString(fmt.Sprintf("%s = %s\n", k, tomlValue(v)))
		}
		b.WriteString("\n")
	}
	// Top-level keys
	for k, v := range m {
		if _, isSection := map[string]bool{"hooks": true, "advanced": true, "mcp": true, "tools": true}[k]; isSection {
			continue
		}
		b.WriteString(fmt.Sprintf("%s = %s\n", k, tomlValue(v)))
	}
	return []byte(b.String()), nil
}

func tomlValue(v any) string {
	switch x := v.(type) {
	case string:
		return fmt.Sprintf("%q", x)
	case bool:
		if x {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case map[string]any:
		var parts []string
		for k, kv := range x {
			parts = append(parts, fmt.Sprintf("%s = %s", k, tomlValue(kv)))
		}
		return "{ " + strings.Join(parts, ", ") + " }"
	case []any:
		var parts []string
		for _, item := range x {
			parts = append(parts, tomlValue(item))
		}
		return "[ " + strings.Join(parts, ", ") + " ]"
	default:
		return fmt.Sprintf("%v", v)
	}
}
