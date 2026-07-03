// Package yaml is a minimal YAML parser supporting the subset needed by oma.
package yaml

import (
	"fmt"
	"strconv"
	"strings"
)

func Unmarshal(data []byte, out any) error {
	doc, err := parse(string(data))
	if err != nil {
		return err
	}
	return convert(doc, out)
}

type node struct {
	kind  nodeKind
	scalar string
	mapVal map[string]node
	listVal []node
}

type nodeKind int

const (
	nodeMap  nodeKind = iota
	nodeList
	nodeStr
	nodeNum
	nodeBool
	nodeNull
)

func parse(input string) (node, error) {
	lines := strings.Split(input, "\n")
	p := parser{lines: lines}
	p.parse()
	if p.err != nil {
		return node{}, p.err
	}
	if len(p.doc) == 0 {
		return node{kind: nodeNull}, nil
	}
	return p.doc[0], nil
}

type parser struct {
	lines []string
	pos   int
	doc   []node
	err   error
}

func (p *parser) next() (string, int, bool) {
	for p.pos < len(p.lines) {
		line := p.lines[p.pos]
		p.pos++
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || trimmed[0] == '#' {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		return trimmed, indent, true
	}
	return "", 0, false
}

func (p *parser) peek() (string, int, bool) {
	old := p.pos
	s, ind, ok := p.next()
	p.pos = old
	return s, ind, ok
}

func (p *parser) parse() {
	for {
		s, _, ok := p.peek()
		if !ok {
			break
		}
		if strings.HasPrefix(s, "- ") || s == "-" {
			n := p.parseSeqNode(0)
			p.doc = append(p.doc, n)
		} else if strings.Contains(s, ":") {
			n := p.parseMapNode(0)
			if n.kind != nodeNull {
				p.doc = append(p.doc, n)
			}
		} else {
			break
		}
	}
}

func (p *parser) parseMapNode(minIndent int) node {
	n := node{kind: nodeMap, mapVal: make(map[string]node)}

	for {
		line, indent, ok := p.peek()
		if !ok {
			break
		}
		if indent < minIndent {
			break
		}
		if strings.HasPrefix(line, "- ") || line == "-" {
			break
		}
		// Check it's a key: value line
		ci := strings.Index(line, ":")
		if ci < 0 {
			break
		}

		p.next()
		key := strings.TrimSpace(line[:ci])
		rest := strings.TrimSpace(line[ci+1:])

		val := node{}
		if rest == "" {
			// Check for sub-nodes on next lines
			if nextLine, nextIndent, nextOk := p.peek(); nextOk && nextIndent > indent {
				// Try sub-mapping or sub-list
				if strings.HasPrefix(strings.TrimLeft(nextLine, " "), "- ") || strings.TrimSpace(nextLine) == "-" {
					val = p.parseSeqNode(indent + 1)
				} else {
					val = p.parseMapNode(indent + 1)
				}
			} else {
				val = node{kind: nodeNull}
			}
		} else {
			val = p.parseScalar(rest)
		}

		n.mapVal[key] = val
	}
	return n
}

func (p *parser) parseSeqNode(minIndent int) node {
	n := node{kind: nodeList}

	for {
		line, indent, ok := p.peek()
		if !ok {
			break
		}
		if indent < minIndent {
			break
		}
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "- ") && trimmed != "-" {
			break
		}
		p.next()

		valStr := ""
		if len(trimmed) > 2 {
			valStr = strings.TrimSpace(trimmed[2:])
		}

		if valStr == "" {
			// Sub-node on next lines
			if nextLine, nextIndent, nextOk := p.peek(); nextOk && nextIndent > indent {
				if strings.Contains(strings.TrimSpace(nextLine), ":") {
					n.listVal = append(n.listVal, p.parseMapNode(indent + 1))
				} else {
					n.listVal = append(n.listVal, p.parseSeqNode(indent + 1))
				}
			} else {
				n.listVal = append(n.listVal, node{kind: nodeNull})
			}
		} else if strings.Contains(valStr, ":") && !isQuoted(valStr) {
			// Inline key: value 鈥?this is a multi-key mapping item
			// Content indent = line indent + 2 (for "- ")
			contentIndent := indent + 2
			sub := p.parseMappingFromItem(valStr, contentIndent)
			n.listVal = append(n.listVal, sub)
		} else {
			n.listVal = append(n.listVal, p.parseScalar(valStr))
		}
	}
	return n
}

// parseMappingFromItem parses a multi-key mapping from a list item.
// Example:
//   - tool: bash
//     pattern: "rm -rf"
//     reason: "deny rm -rf"
func (p *parser) parseMappingFromItem(firstVal string, itemIndent int) node {
	sub := node{kind: nodeMap, mapVal: make(map[string]node)}

	// Parse the first key:value pair from the current item
	ci := strings.Index(firstVal, ":")
	if ci < 0 {
		return sub
	}
	k := strings.TrimSpace(firstVal[:ci])
	v := strings.TrimSpace(firstVal[ci+1:])
	if v == "" {
		if nextLine, nextIndent, nextOk := p.peek(); nextOk && nextIndent > itemIndent {
			if strings.HasPrefix(strings.TrimLeft(nextLine, " "), "- ") {
				sub.mapVal[k] = p.parseSeqNode(itemIndent + 1)
			} else {
				sub.mapVal[k] = p.parseMapNode(itemIndent + 1)
			}
		} else {
			sub.mapVal[k] = node{kind: nodeNull}
		}
	} else {
		sub.mapVal[k] = p.parseScalar(v)
	}

	// Parse sibling keys at the same indent level
	for {
		nextLine, nextIndent, nextOk := p.peek()
		if !nextOk {
			break
		}
		if nextIndent < itemIndent {
			break
		}
		if nextIndent > itemIndent {
			break
		}
		nextTrim := strings.TrimSpace(nextLine)
		if nextTrim == "" || strings.HasPrefix(nextTrim, "#") {
			p.pos++
			continue
		}
		// Stop if next line is a new list item, or not a key:value line
		if strings.HasPrefix(nextTrim, "- ") || nextTrim == "-" {
			break
		}
		ci := strings.Index(nextTrim, ":")
		if ci < 0 {
			break
		}
		p.next()
		sk := strings.TrimSpace(nextTrim[:ci])
		sv := strings.TrimSpace(nextTrim[ci+1:])
		if sv == "" {
			if nl, ni, nok := p.peek(); nok && ni > nextIndent {
				if strings.HasPrefix(strings.TrimLeft(nl, " "), "- ") {
					sub.mapVal[sk] = p.parseSeqNode(ni)
				} else {
					sub.mapVal[sk] = p.parseMapNode(ni)
				}
			} else {
				sub.mapVal[sk] = node{kind: nodeNull}
			}
		} else {
			sub.mapVal[sk] = p.parseScalar(sv)
		}
	}
	return sub
}

func (p *parser) parseScalar(s string) node {
	if s == "" || s == "~" || s == "null" {
		return node{kind: nodeNull}
	}
	// Remove surrounding quotes
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return node{kind: nodeStr, scalar: s[1 : len(s)-1]}
		}
	}
	if s == "true" || s == "yes" || s == "on" {
		return node{kind: nodeBool, scalar: "true"}
	}
	if s == "false" || s == "no" || s == "off" {
		return node{kind: nodeBool, scalar: "false"}
	}
	if _, err := strconv.ParseFloat(s, 64); err == nil {
		return node{kind: nodeNum, scalar: s}
	}
	if _, err := strconv.ParseInt(s, 10, 64); err == nil {
		return node{kind: nodeNum, scalar: s}
	}
	return node{kind: nodeStr, scalar: s}
}

func isQuoted(s string) bool {
	if len(s) < 2 {
		return false
	}
	return (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')
}

func convert(n node, out any) error {
	switch v := out.(type) {
	case *map[string]any:
		if n.kind != nodeMap {
			return fmt.Errorf("expected mapping, got %v", n.kind)
		}
		*v = make(map[string]any)
		for k, child := range n.mapVal {
			val, err := toAny(child)
			if err != nil {
				return fmt.Errorf("key %q: %w", k, err)
			}
			(*v)[k] = val
		}
		return nil
	default:
		_ = v
		return fmt.Errorf("unsupported target type %T", out)
	}
}

func toAny(n node) (any, error) {
	switch n.kind {
	case nodeStr:
		return n.scalar, nil
	case nodeNum:
		if i, err := strconv.ParseInt(n.scalar, 10, 64); err == nil {
			return i, nil
		}
		if f, err := strconv.ParseFloat(n.scalar, 64); err == nil {
			return f, nil
		}
		return n.scalar, nil
	case nodeBool:
		return n.scalar == "true", nil
	case nodeNull:
		return nil, nil
	case nodeMap:
		m := make(map[string]any)
		for k, child := range n.mapVal {
			val, err := toAny(child)
			if err != nil {
				return nil, fmt.Errorf("key %q: %w", k, err)
			}
			m[k] = val
		}
		return m, nil
	case nodeList:
		s := make([]any, len(n.listVal))
		for i, child := range n.listVal {
			val, err := toAny(child)
			if err != nil {
				return nil, fmt.Errorf("[%d]: %w", i, err)
			}
			s[i] = val
		}
		return s, nil
	default:
		return nil, fmt.Errorf("unknown node kind %v", n.kind)
	}
}
