// Package mcp implements the Antigravity MCP stdio JSON-RPC server + MCP App UI resources.
package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jolds8888-blip/agy-mission-control/internal/state"
	"github.com/jolds8888-blip/agy-mission-control/internal/telegram"
)

const (
	AppResourceURI = "ui://mission-control/dashboard.html"
	AppMimeType    = "text/html;profile=mcp-app"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Server dispatches MCP tool calls, serves the MCP App HTML resource, and bridges Telegram alerts.
type Server struct {
	store    *state.Store
	tg       *telegram.Client
	htmlFn   func() string
	version  string
}

// NewServer constructs an MCP Server instance.
func NewServer(store *state.Store, tg *telegram.Client, htmlFn func() string, version string) *Server {
	return &Server{store: store, tg: tg, htmlFn: htmlFn, version: version}
}

// ServeStdio reads newline-delimited JSON-RPC requests from r and writes responses to w.
func (s *Server) ServeStdio(ctx context.Context, r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	enc := json.NewEncoder(w)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &rpcError{Code: -32700, Message: "parse error"},
			})
			continue
		}
		// Notifications have no ID; do not send a JSON-RPC reply
		if len(req.ID) == 0 || string(req.ID) == "null" {
			continue
		}
		resp := s.Handle(ctx, req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// Handle routes one JSON-RPC request and returns a structured MCP response.
func (s *Server) Handle(ctx context.Context, req rpcRequest) rpcResponse {
	switch req.Method {
	case "initialize":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]any{
					"tools":     map[string]any{},
					"resources": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    "agy-mission-control",
					"version": s.version,
				},
			},
		}
	case "ping":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "resources/list":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"resources": []map[string]any{
					{
						"uri":      AppResourceURI,
						"name":     "AGY Mission Control Dashboard",
						"mimeType": AppMimeType,
						"_meta": map[string]any{
							"ui": map[string]any{"prefersBorder": false},
						},
					},
				},
			},
		}
	case "resources/read":
		var p struct {
			URI string `json:"uri"`
		}
		_ = json.Unmarshal(req.Params, &p)
		if p.URI != AppResourceURI {
			return rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32602, Message: "unknown resource uri"},
			}
		}
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"contents": []map[string]any{
					{
						"uri":      AppResourceURI,
						"mimeType": AppMimeType,
						"text":     s.htmlFn(),
					},
				},
			},
		}
	case "tools/list":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": toolDefinitions()},
		}
	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "invalid params"}}
		}
		res, err := s.callTool(ctx, p.Name, p.Arguments)
		if err != nil {
			return rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"isError": true,
					"content": []map[string]any{{"type": "text", "text": err.Error()}},
				},
			}
		}
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: res}
	default:
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "method not found"},
		}
	}
}

func toolDefinitions() []map[string]any {
	paneMeta := map[string]any{
		"ui": map[string]any{"resourceUri": AppResourceURI},
		"com.google.antigravity/ui": map[string]any{
			"entrypoints": []map[string]any{
				{"type": "aux_pane", "title": "Mission Control"},
				{"type": "global", "title": "Mission Control"},
			},
		},
	}
	inlineMeta := map[string]any{
		"ui": map[string]any{"resourceUri": AppResourceURI},
	}
	appOnlyMeta := map[string]any{
		"ui": map[string]any{"visibility": []string{"app"}},
	}

	return []map[string]any{
		{
			"name":        "open_mission_control",
			"description": "Open or refresh the interactive Mission Control dashboard in Antigravity's side pane or sidebar.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"cwd": map[string]any{"type": "string", "description": "Optional workspace path to inspect .agy_sentinel snapshots."},
				},
			},
			"_meta": paneMeta,
		},
		{
			"name":        "log_task_event",
			"description": "Create or update a tracked task on Mission Control and optionally send a Telegram notification.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"title", "status"},
				"properties": map[string]any{
					"id":      map[string]any{"type": "string"},
					"title":   map[string]any{"type": "string"},
					"status":  map[string]any{"type": "string", "enum": []string{"pending", "running", "done", "failed"}},
					"detail":  map[string]any{"type": "string"},
					"notify":  map[string]any{"type": "boolean", "description": "Send Telegram push notification when true."},
				},
			},
			"_meta": inlineMeta,
		},
		{
			"name":        "notify_telegram",
			"description": "Send a text message and optional image preview to the configured Telegram chat via Go Bot API.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"message"},
				"properties": map[string]any{
					"message":   map[string]any{"type": "string"},
					"imagePath": map[string]any{"type": "string", "description": "Optional local PNG/JPG path to attach."},
				},
			},
		},
		{
			"name":        "app_get_state",
			"description": "App-only tool to fetch live MissionState for dashboard refreshes.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
			"_meta":       appOnlyMeta,
		},
		{
			"name":        "app_toggle_task",
			"description": "App-only tool called by UI buttons to toggle a task between running and done.",
			"inputSchema": map[string]any{
				"type":       "object",
				"required":   []string{"id"},
				"properties": map[string]any{"id": map[string]any{"type": "string"}},
			},
			"_meta": appOnlyMeta,
		},
		{
			"name":        "app_clear_done",
			"description": "App-only tool called by UI to remove completed tasks from the board.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
			"_meta":       appOnlyMeta,
		},
		{
			"name":        "app_test_telegram",
			"description": "App-only tool called by UI to trigger a live Telegram ping.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
			"_meta":       appOnlyMeta,
		},
	}
}

func strArg(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	v, _ := args[key].(string)
	return strings.TrimSpace(v)
}

func boolArg(args map[string]any, key string) bool {
	if args == nil {
		return false
	}
	v, _ := args[key].(bool)
	return v
}

func (s *Server) callTool(ctx context.Context, name string, args map[string]any) (map[string]any, error) {
	switch name {
	case "open_mission_control":
		snap := s.store.Snapshot(strArg(args, "cwd"))
		summary := fmt.Sprintf("Mission Control (%s): %d tracked tasks. Telegram configured: %v.",
			snap.ProjectName, len(snap.Tasks), snap.TelegramEnabled)
		return map[string]any{
			"content":           []map[string]any{{"type": "text", "text": summary}},
			"structuredContent": snap,
		}, nil

	case "log_task_event":
		item, err := s.store.UpsertTask(strArg(args, "id"), strArg(args, "title"), strArg(args, "status"), strArg(args, "detail"))
		if err != nil {
			return nil, err
		}
		if boolArg(args, "notify") && s.tg != nil && s.tg.Configured() {
			note := fmt.Sprintf("[%s] %s", strings.ToUpper(item.Status), item.Title)
			if item.Detail != "" {
				note += "\n" + item.Detail
			}
			if err := s.tg.SendMessage(ctx, note); err != nil {
				_ = s.store.RecordAlert("Telegram error: " + err.Error())
			} else {
				_ = s.store.RecordAlert("Sent: " + item.Title)
			}
		}
		snap := s.store.Snapshot("")
		return map[string]any{
			"content":           []map[string]any{{"type": "text", "text": fmt.Sprintf("Logged task %s [%s]", item.Title, item.Status)}},
			"structuredContent": snap,
		}, nil

	case "notify_telegram":
		msg := strArg(args, "message")
		if msg == "" {
			return nil, fmt.Errorf("message is required")
		}
		img := strArg(args, "imagePath")
		if s.tg == nil || !s.tg.Configured() {
			return nil, fmt.Errorf("telegram not configured (set TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID)")
		}
		var err error
		if img != "" {
			if _, statErr := os.Stat(img); statErr != nil {
				return nil, statErr
			}
			err = s.tg.SendPhoto(ctx, img, msg)
		} else {
			err = s.tg.SendMessage(ctx, msg)
		}
		if err != nil {
			_ = s.store.RecordAlert("Telegram error: " + err.Error())
			return nil, err
		}
		_ = s.store.RecordAlert("Sent: " + msg)
		return map[string]any{
			"content": []map[string]any{{"type": "text", "text": "Telegram notification delivered."}},
		}, nil

	case "app_get_state":
		snap := s.store.Snapshot("")
		return map[string]any{
			"content":           []map[string]any{{"type": "text", "text": "ok"}},
			"structuredContent": snap,
		}, nil

	case "app_toggle_task":
		ok, err := s.store.ToggleTask(strArg(args, "id"))
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("task not found")
		}
		snap := s.store.Snapshot("")
		return map[string]any{
			"content":           []map[string]any{{"type": "text", "text": "toggled"}},
			"structuredContent": snap,
		}, nil

	case "app_clear_done":
		n, err := s.store.ClearDone()
		if err != nil {
			return nil, err
		}
		snap := s.store.Snapshot("")
		return map[string]any{
			"content":           []map[string]any{{"type": "text", "text": fmt.Sprintf("cleared %d", n)}},
			"structuredContent": snap,
		}, nil

	case "app_test_telegram":
		if s.tg == nil || !s.tg.Configured() {
			return nil, fmt.Errorf("Set TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID in .env or mcp_config env.")
		}
		if err := s.tg.SendMessage(ctx, "AGY Mission Control ping: Go bridge active."); err != nil {
			return nil, err
		}
		_ = s.store.RecordAlert("Sent test ping to Telegram.")
		snap := s.store.Snapshot("")
		return map[string]any{
			"content":           []map[string]any{{"type": "text", "text": "ping delivered"}},
			"structuredContent": snap,
		}, nil

	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}
