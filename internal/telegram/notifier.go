// Package telegram implements a zero-dependency Go Bot API client and command poller.
package telegram

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jolds8888-blip/agy-mission-control/internal/state"
)

// Config holds Telegram credentials loaded from environment or .env.
type Config struct {
	Token   string
	ChatID  string
	BaseURL string
}

// Client sends async notifications and optionally handles /status & /tasks bot commands.
type Client struct {
	cfg  Config
	http *http.Client
}

// LoadConfig reads TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID from env or optional .env file.
func LoadConfig(envPaths ...string) Config {
	envMap := map[string]string{}
	for _, p := range envPaths {
		parseDotEnv(p, envMap)
	}
	get := func(k string) string {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
		return strings.TrimSpace(envMap[k])
	}
	return Config{
		Token:   get("TELEGRAM_BOT_TOKEN"),
		ChatID:  get("TELEGRAM_CHAT_ID"),
		BaseURL: "https://api.telegram.org",
	}
}

func parseDotEnv(path string, dst map[string]string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		dst[strings.TrimSpace(k)] = v
	}
}

// NewClient constructs a Telegram Bot API client with safe HTTP timeouts.
func NewClient(cfg Config) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.telegram.org"
	}
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: 35 * time.Second},
	}
}

// Configured reports whether both bot token and target chat ID are present.
func (c *Client) Configured() bool {
	return c.cfg.Token != "" && c.cfg.ChatID != ""
}

// SendMessage pushes a text alert to the configured Telegram chat.
func (c *Client) SendMessage(ctx context.Context, text string) error {
	if !c.Configured() {
		return fmt.Errorf("telegram not configured: set TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID")
	}
	body, _ := json.Marshal(map[string]any{
		"chat_id":                  c.cfg.ChatID,
		"text":                     text,
		"disable_web_page_preview": true,
	})
	url := fmt.Sprintf("%s/bot%s/sendMessage", strings.TrimRight(c.cfg.BaseURL, "/"), c.cfg.Token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("telegram sendMessage status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return nil
}

// SendPhoto uploads a local PNG/JPG image (such as a QA contact sheet) with a caption.
func (c *Client) SendPhoto(ctx context.Context, imagePath string, caption string) error {
	if !c.Configured() {
		return fmt.Errorf("telegram not configured: set TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID")
	}
	f, err := os.Open(imagePath)
	if err != nil {
		return err
	}
	defer f.Close()

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("chat_id", c.cfg.ChatID)
	if caption != "" {
		_ = mw.WriteField("caption", caption)
	}
	fw, err := mw.CreateFormFile("photo", filepath.Base(imagePath))
	if err != nil {
		return err
	}
	if _, err := io.Copy(fw, f); err != nil {
		return err
	}
	_ = mw.Close()

	url := fmt.Sprintf("%s/bot%s/sendPhoto", strings.TrimRight(c.cfg.BaseURL, "/"), c.cfg.Token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("telegram sendPhoto status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return nil
}

type updateEnvelope struct {
	OK     bool `json:"ok"`
	Result []struct {
		UpdateID int64 `json:"update_id"`
		Message  *struct {
			Chat struct {
				ID int64 `json:"id"`
			} `json:"chat"`
			Text string `json:"text"`
		} `json:"message"`
	} `json:"result"`
}

// PollLoop listens for /status, /tasks, and /snapshot commands from the authorized chat ID.
func (c *Client) PollLoop(ctx context.Context, store *state.Store) {
	if !c.Configured() {
		return
	}
	var offset int64
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		url := fmt.Sprintf("%s/bot%s/getUpdates?timeout=25&offset=%d", strings.TrimRight(c.cfg.BaseURL, "/"), c.cfg.Token, offset)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			time.Sleep(2 * time.Second)
			continue
		}
		resp, err := c.http.Do(req)
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}
		var env updateEnvelope
		_ = json.NewDecoder(resp.Body).Decode(&env)
		_ = resp.Body.Close()

		for _, upd := range env.Result {
			if upd.UpdateID >= offset {
				offset = upd.UpdateID + 1
			}
			if upd.Message == nil {
				continue
			}
			// Enforce authorized chat_id so strangers cannot query workspace telemetry
			if fmt.Sprintf("%d", upd.Message.Chat.ID) != c.cfg.ChatID {
				continue
			}
			reply := HandleBotCommand(strings.TrimSpace(upd.Message.Text), store)
			if reply != "" {
				_ = c.SendMessage(ctx, reply)
			}
		}
	}
}

// HandleBotCommand formats a clean Telegram status response for supported slash commands.
func HandleBotCommand(text string, store *state.Store) string {
	snap := store.Snapshot("")
	cmd := strings.Fields(strings.ToLower(text))
	if len(cmd) == 0 {
		return ""
	}
	switch cmd[0] {
	case "/start", "/help":
		return "AGY Mission Control online.\nCommands:\n/status - Project & task summary\n/tasks - Full task list\n/snapshot - Latest agy-sentinel snapshot"
	case "/status", "/tasks":
		var b strings.Builder
		fmt.Fprintf(&b, "Mission Control: %s\n", snap.ProjectName)
		if len(snap.Tasks) == 0 {
			b.WriteString("No tasks logged yet.")
			return b.String()
		}
		limit := len(snap.Tasks)
		if cmd[0] == "/status" && limit > 8 {
			limit = 8
		}
		for i := 0; i < limit; i++ {
			t := snap.Tasks[i]
			fmt.Fprintf(&b, "- [%s] %s (%s)\n", strings.ToUpper(t.Status), t.Title, t.ID)
		}
		return strings.TrimSpace(b.String())
	case "/snapshot":
		if !snap.SentinelSnapshot.Found {
			return "No .agy_sentinel/SESSION_SNAPSHOT.md found in workspace."
		}
		return snap.SentinelSnapshot.RawText
	default:
		return ""
	}
}
