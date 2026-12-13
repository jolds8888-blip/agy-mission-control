package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/jolds8888-blip/agy-mission-control/internal/mcp"
	"github.com/jolds8888-blip/agy-mission-control/internal/state"
	"github.com/jolds8888-blip/agy-mission-control/internal/telegram"
)

const version = "1.0.0"

func main() {
	dataDir := flag.String("data_dir", "", "Persistent plugin data directory (e.g. ${PLUGIN_DATA})")
	workDir := flag.String("cwd", "", "Workspace directory to inspect .agy_sentinel/ snapshots")
	htmlOverride := flag.String("html", os.Getenv("MISSION_CONTROL_APP_HTML"), "Optional local HTML file path for rapid UI iteration")
	tgDaemon := flag.Bool("telegram-daemon", false, "Run only the standalone Telegram bot long-poller")
	flag.Parse()

	cwd := *workDir
	if cwd == "" {
		cwd, _ = os.Getwd()
	}

	home, _ := os.UserHomeDir()
	tgCfg := telegram.LoadConfig(
		filepath.Join(cwd, ".env"),
		filepath.Join(home, ".gemini", "config", ".env"),
		filepath.Join(home, ".env"),
	)
	tgClient := telegram.NewClient(tgCfg)

	store, err := state.NewStore(*dataDir, cwd, tgClient.Configured())
	if err != nil {
		log.Fatalf("mission-control store error: %v", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if *tgDaemon {
		if !tgClient.Configured() {
			fmt.Fprintln(os.Stderr, "Set TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID before starting --telegram-daemon.")
			os.Exit(1)
		}
		log.Println("AGY Mission Control Telegram daemon listening for /status, /tasks, /snapshot...")
		tgClient.PollLoop(ctx, store)
		return
	}

	// Optional background Telegram command poller inside MCP process when token is present
	if tgClient.Configured() && os.Getenv("AGY_MC_POLL_TELEGRAM") == "1" {
		go tgClient.PollLoop(ctx, store)
	}

	htmlLoader := func() string {
		if *htmlOverride != "" {
			if raw, err := os.ReadFile(*htmlOverride); err == nil {
				return string(raw)
			}
		}
		return embeddedAppHTML
	}

	srv := mcp.NewServer(store, tgClient, htmlLoader, version)
	if err := srv.ServeStdio(ctx, os.Stdin, os.Stdout); err != nil {
		log.Fatalf("mcp serve error: %v", err)
	}
}
