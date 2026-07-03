// Package mcp implements a minimal stdio MCP (Model Context Protocol) server.
// Protocol: JSON-RPC 2.0 over stdin/stdout.
package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Dasooul03/oh-my-agent/internal/event"
	"github.com/Dasooul03/oh-my-agent/internal/policy"
	"github.com/Dasooul03/oh-my-agent/internal/sink"
)

// JSON-RPC types
type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id"`
	Result  any    `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolDef struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	InputSchema inputSchema  `json:"inputSchema"`
}

type inputSchema struct {
	Type       string                  `json:"type"`
	Properties map[string]schemaProp   `json:"properties"`
}

type schemaProp struct {
	Type        string   `json:"type"`
	Description string   `json:"description,omitempty"`
}

// Serve runs the MCP server, reading JSON-RPC from stdin and writing to stdout.
func Serve() error {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			continue
		}
		resp := handle(req)
		data, _ := json.Marshal(resp)
		fmt.Println(string(data))
	}
	return scanner.Err()
}

func handle(req request) response {
	switch req.Method {
	case "initialize":
		return response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]any{
					"tools": map[string]any{},
				},
				"serverInfo": map[string]string{
					"name":    "oma",
					"version": "0.1.0",
				},
			},
		}

	case "tools/list":
		return response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string][]toolDef{
				"tools": {
					{
						Name:        "oma_audit_recent",
						Description: "Get recent audit events across all agents",
						InputSchema: inputSchema{
							Type: "object",
							Properties: map[string]schemaProp{
								"agent": {Type: "string", Description: "Filter by agent (claude, gemini, opencode, codex)"},
								"since": {Type: "string", Description: "Time range like 24h, 7d"},
							},
						},
					},
					{
						Name:        "oma_audit_search",
						Description: "Search audit logs for a pattern",
						InputSchema: inputSchema{
							Type: "object",
							Properties: map[string]schemaProp{
								"query": {Type: "string", Description: "Search pattern (plain text or regex)"},
							},
						},
					},
					{
						Name:        "oma_who_changed",
						Description: "Find which agent last touched a file path",
						InputSchema: inputSchema{
							Type: "object",
							Properties: map[string]schemaProp{
								"path":  {Type: "string", Description: "File path to check"},
								"since": {Type: "string", Description: "Time range like 24h, 7d"},
							},
						},
					},
					{
						Name:        "oma_policy_status",
						Description: "Show current policy rules and recent blocks",
						InputSchema: inputSchema{
							Type:       "object",
							Properties: map[string]schemaProp{},
						},
					},
					{
						Name:        "oma_handoff",
						Description: "Generate a cross-agent handoff summary for a session",
						InputSchema: inputSchema{
							Type: "object",
							Properties: map[string]schemaProp{
								"session_id": {Type: "string", Description: "Session ID to generate handoff for"},
							},
						},
					},
				},
			},
		}

	case "tools/call":
		return handleToolCall(req)

	default:
		return response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &rpcError{Code: -32601, Message: fmt.Sprintf("unknown method: %s", req.Method)},
		}
	}
}

type toolCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

func handleToolCall(req request) response {
	var params toolCallParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return response{
			JSONRPC: "2.0", ID: req.ID,
			Error: &rpcError{Code: -32602, Message: "invalid params"},
		}
	}

	switch params.Name {
	case "oma_audit_recent":
		return callAuditRecent(req.ID, params.Arguments)
	case "oma_audit_search":
		return callAuditSearch(req.ID, params.Arguments)
	case "oma_who_changed":
		return callWhoChanged(req.ID, params.Arguments)
	case "oma_policy_status":
		return callPolicyStatus(req.ID)
	case "oma_handoff":
		return callHandoff(req.ID, params.Arguments)
	default:
		return response{
			JSONRPC: "2.0", ID: req.ID,
			Error: &rpcError{Code: -32601, Message: fmt.Sprintf("unknown tool: %s", params.Name)},
		}
	}
}

func callAuditRecent(id any, args json.RawMessage) response {
	agent := ""
	since := 24 * time.Hour

	if args != nil {
		var m map[string]any
		if json.Unmarshal(args, &m) == nil {
			if a, ok := m["agent"].(string); ok {
				agent = a
			}
			if s, ok := m["since"].(string); ok {
				if d, err := time.ParseDuration(s); err == nil {
					since = d
				}
			}
		}
	}

	filter := sink.Filter{
		Agent: agent,
		Since: time.Now().UTC().Add(-since),
	}
	results, err := sink.Query(filter)
	if err != nil {
		return respError(id, -32603, err.Error())
	}

	type briefEvent struct {
		Time    string `json:"time"`
		Agent   string `json:"agent"`
		Event   string `json:"event"`
		Tool    string `json:"tool"`
		Blocked bool   `json:"blocked"`
		Reason  string `json:"reason,omitempty"`
	}
	var events []briefEvent
	for _, e := range results {
		events = append(events, briefEvent{
			Time:    e.Timestamp.Format(time.RFC3339),
			Agent:   e.Agent,
			Event:   e.Event,
			Tool:    e.Tool.Name,
			Blocked: e.Tool.Blocked,
			Reason:  e.Tool.Reason,
		})
	}
	return response{JSONRPC: "2.0", ID: id, Result: map[string]any{"events": events, "count": len(events)}}
}

func callAuditSearch(id any, args json.RawMessage) response {
	query := ""
	if args != nil {
		var m map[string]any
		if json.Unmarshal(args, &m) == nil {
			if q, ok := m["query"].(string); ok {
				query = q
			}
		}
	}
	if query == "" {
		return respError(id, -32602, "query is required")
	}

	results, err := sink.Grep(query)
	if err != nil {
		return respError(id, -32603, err.Error())
	}
	return response{JSONRPC: "2.0", ID: id, Result: map[string]any{"matches": len(results)}}
}

func callWhoChanged(id any, args json.RawMessage) response {
	path := ""
	since := 7 * 24 * time.Hour

	if args != nil {
		var m map[string]any
		if json.Unmarshal(args, &m) == nil {
			if p, ok := m["path"].(string); ok {
				path = p
			}
			if s, ok := m["since"].(string); ok {
				if d, err := time.ParseDuration(s); err == nil {
					since = d
				}
			}
		}
	}

	filter := sink.Filter{
		Pattern: path,
		Since:   time.Now().UTC().Add(-since),
	}
	results, _ := sink.Query(filter)

	agents := map[string]int{}
	var lastChange string
	for _, e := range results {
		agents[e.Agent]++
		if e.Tool.Name == "edit" || e.Tool.Name == "write" || e.Tool.Name == "bash" {
			lastChange = fmt.Sprintf("%s by %s at %s", e.Tool.Name, e.Agent, e.Timestamp.Format(time.RFC3339))
		}
	}

	return response{JSONRPC: "2.0", ID: id, Result: map[string]any{
		"path":       path,
		"agents":     agents,
		"total_events": len(results),
		"last_change": lastChange,
	}}
}

func callPolicyStatus(id any) response {
	cfg, err := policy.LoadConfig(policy.DefaultPolicyPath())
	if err != nil {
		return respError(id, -32603, "no policy file: "+err.Error())
	}

	// Get recent blocked events
	filter := sink.Filter{Since: time.Now().UTC().Add(-24 * time.Hour)}
	results, _ := sink.Query(filter)
	recentBlocks := 0
	for _, e := range results {
		if e.Tool.Blocked {
			recentBlocks++
		}
	}

	return response{JSONRPC: "2.0", ID: id, Result: map[string]any{
		"deny_rules":    len(cfg.Deny),
		"ask_rules":     len(cfg.Ask),
		"recent_blocks": recentBlocks,
		"policy_file":   policy.DefaultPolicyPath(),
	}}
}

func callHandoff(id any, args json.RawMessage) response {
	sessionID := ""
	if args != nil {
		var m map[string]any
		if json.Unmarshal(args, &m) == nil {
			if s, ok := m["session_id"].(string); ok {
				sessionID = s
			}
		}
	}
	if sessionID == "" {
		return respError(id, -32602, "session_id is required")
	}

	results, _ := sink.Query(sink.Filter{})
	var session []event.Event
	for _, e := range results {
		if e.SessionID == sessionID {
			session = append(session, e)
		}
	}

	if len(session) == 0 {
		return response{JSONRPC: "2.0", ID: id, Result: map[string]any{
			"session_id": sessionID,
			"found":      false,
		}}
	}

	return response{JSONRPC: "2.0", ID: id, Result: map[string]any{
		"session_id": sessionID,
		"found":      true,
		"events":     len(session),
		"tools":      countTools(session),
	}}
}

func countTools(events []event.Event) map[string]int {
	m := map[string]int{}
	for _, e := range events {
		m[e.Tool.Name]++
	}
	return m
}

func respError(id any, code int, msg string) response {
	return response{
		JSONRPC: "2.0", ID: id,
		Error: &rpcError{Code: code, Message: msg},
	}
}

func Run(args []string) error {
	return Serve()
}
