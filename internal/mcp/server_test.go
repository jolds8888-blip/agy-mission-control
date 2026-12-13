package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/jolds8888-blip/agy-mission-control/internal/state"
	"github.com/jolds8888-blip/agy-mission-control/internal/telegram"
)

func TestMissionControlMCPAndTelegram(t *testing.T) {
	tmp := t.TempDir()
	sentinelDir := filepath.Join(tmp, ".agy_sentinel")
	if err := os.MkdirAll(sentinelDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sentinelDir, "SESSION_SNAPSHOT.md"), []byte("# Snapshot\nAll tests green"), 0o644); err != nil {
		t.Fatal(err)
	}

	var tgCalls atomic.Int32
	tgMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/botTEST_TOKEN/sendMessage" {
			tgCalls.Add(1)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer tgMock.Close()

	tg := telegram.NewClient(telegram.Config{
		Token:   "TEST_TOKEN",
		ChatID:  "123456",
		BaseURL: tgMock.URL,
	})
	store, err := state.NewStore(tmp, tmp, tg.Configured())
	if err != nil {
		t.Fatal(err)
	}
	srv := NewServer(store, tg, func() string { return "<html><body>Mission UI</body></html>" }, "1.0.0")
	ctx := context.Background()

	// 1. Initialize declares resources + tools capabilities
	initResp := srv.Handle(ctx, rpcRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "initialize"})
	initMap := initResp.Result.(map[string]any)
	caps := initMap["capabilities"].(map[string]any)
	if _, ok := caps["resources"]; !ok {
		t.Fatal("missing resources capability")
	}

	// 2. Resources read returns text/html;profile=mcp-app
	readParams, _ := json.Marshal(map[string]string{"uri": AppResourceURI})
	readResp := srv.Handle(ctx, rpcRequest{JSONRPC: "2.0", ID: json.RawMessage("2"), Method: "resources/read", Params: readParams})
	contents := readResp.Result.(map[string]any)["contents"].([]map[string]any)
	if contents[0]["mimeType"] != AppMimeType {
		t.Fatalf("unexpected mimeType: %v", contents[0]["mimeType"])
	}

	// 3. Log task with notify=true triggers Go Telegram HTTP POST
	callParams, _ := json.Marshal(map[string]any{
		"name": "log_task_event",
		"arguments": map[string]any{
			"id":     "render-1",
			"title":  "Render 1080p Final",
			"status": "done",
			"notify": true,
		},
	})
	callResp := srv.Handle(ctx, rpcRequest{JSONRPC: "2.0", ID: json.RawMessage("3"), Method: "tools/call", Params: callParams})
	snap := callResp.Result.(map[string]any)["structuredContent"].(state.MissionState)
	if len(snap.Tasks) != 1 || !snap.SentinelSnapshot.Found {
		t.Fatalf("unexpected mission state: %+v", snap)
	}
	if tgCalls.Load() != 1 {
		t.Fatalf("expected 1 Telegram API call, got %d", tgCalls.Load())
	}

	// 4. Verify Telegram bot command formatting
	reply := telegram.HandleBotCommand("/status", store)
	if reply == "" {
		t.Fatal("expected non-empty /status reply")
	}

	// 5. Toggle and clear done tasks
	togParams, _ := json.Marshal(map[string]any{"name": "app_toggle_task", "arguments": map[string]any{"id": "render-1"}})
	srv.Handle(ctx, rpcRequest{JSONRPC: "2.0", ID: json.RawMessage("4"), Method: "tools/call", Params: togParams})
	srv.Handle(ctx, rpcRequest{JSONRPC: "2.0", ID: json.RawMessage("5"), Method: "tools/call", Params: togParams})
	clrParams, _ := json.Marshal(map[string]any{"name": "app_clear_done", "arguments": map[string]any{}})
	clrResp := srv.Handle(ctx, rpcRequest{JSONRPC: "2.0", ID: json.RawMessage("6"), Method: "tools/call", Params: clrParams})
	snapAfter := clrResp.Result.(map[string]any)["structuredContent"].(state.MissionState)
	if len(snapAfter.Tasks) != 0 {
		t.Fatalf("expected 0 tasks after clear, got %d", len(snapAfter.Tasks))
	}
}
