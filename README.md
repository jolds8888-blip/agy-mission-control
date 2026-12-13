<div align="center">

<p align="center">
  <img src="assets/hero-banner.png" alt="AGY Mission Control Banner" width="100%" />
</p>

<h1>📡 AGY Mission Control</h1>

<p>
  <strong>Interactive Antigravity 2.0 MCP App Side-Pane Dashboard + Pure Go Telegram Notification &amp; Remote Status Server</strong>
</p>

<p>
  <a href="#-architecture"><img src="https://img.shields.io/badge/Architecture-MCP_App_+_Go-0f172a?style=for-the-badge" alt="Architecture"></a>
  <a href="docs/USER_GUIDE.md"><img src="https://img.shields.io/badge/User_Guide-Beginner_Friendly-0284c7?style=for-the-badge&logo=bookstack&logoColor=white" alt="User Guide"></a>
  <a href="#-60-second-quickstart"><img src="https://img.shields.io/badge/Quickstart-1_Command-06b6d4?style=for-the-badge" alt="Quickstart"></a>
  <a href="https://github.com/jolds8888-blip/agy-mission-control/actions"><img src="https://img.shields.io/badge/CI-Go_Test_&_UI_Build-10b981?style=for-the-badge&logo=githubactions&logoColor=white" alt="CI Status"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-f59e0b?style=for-the-badge" alt="MIT License"></a>
</p>

<p>
  <img src="https://img.shields.io/badge/Backend-Pure_Go_1.22_Stdlib-0284c7?style=flat-square" alt="Go Stdlib">
  <img src="https://img.shields.io/badge/UI-@modelcontextprotocol%2Fext--apps-0d9488?style=flat-square" alt="MCP Apps SDK">
  <img src="https://img.shields.io/badge/Telegram-Push_Alerts_+_Bot_Commands-10b981?style=flat-square" alt="Telegram">
</p>

</div>

---

## 🎯 Why This Project Exists

Long autonomous builds, video renders, and multi-agent runs happen in the background - and checking progress across logs or leaving your desk means missing failures or finished jobs.

**`agy-mission-control`** embeds a live **Antigravity 2.0 MCP App UI** directly inside your side pane and left sidebar, backed by a **single zero-dependency Go binary** with built-in **Telegram Bot integration**:

1. **Interactive MCP App UI (`ui://mission-control/dashboard.html`)** - self-contained single-file HTML bundled with `@modelcontextprotocol/ext-apps` and embedded into the Go binary via `//go:embed`. Adapts automatically to Antigravity dark/light host CSS variables.
2. **Pure Go MCP + Telegram Server (`internal/telegram`)** - sends instant push alerts and local QA images (`sendMessage` / `sendPhoto`) using Go `net/http` with zero third-party Go dependencies, and supports remote `/status`, `/tasks`, and `/snapshot` queries.
3. **Native Sync with `agy-sentinel-plugin`** - automatically reads `.agy_sentinel/SESSION_SNAPSHOT.md` so you see both live missions and your latest workspace snapshot in one panel.

---

## 🎬 Live Preview

<table>
  <tr>
    <td width="46%" align="center">
      <strong>Side-Pane MCP App Dashboard</strong><br/><br/>
      <img src="assets/dashboard-preview.png" alt="Mission Control Side-Pane UI" width="100%"/><br/><br/>
      <sub>Renders inside Antigravity chat, side pane (<code>aux_pane</code>), and left sidebar (<code>global</code>).</sub>
    </td>
    <td width="54%" align="center">
      <strong>Zero-Dependency Go Telegram Bridge</strong><br/><br/>
      <img src="assets/code-card-preview.png" alt="Go Telegram Client Code" width="100%"/><br/><br/>
      <sub>Clean Go <code>net/http</code> Bot API client compiled into a single ~7 MB static binary.</sub>
    </td>
  </tr>
</table>

---

## 🏗️ Architecture

```mermaid
flowchart LR
    A["🤖 Antigravity 2.0\nAgent / Side Pane / Sidebar"] <-->|"JSON-RPC 2.0 (stdio)\n+ ui:// Single-File HTML"| B["⚡ Go Binary\nagy-mission-control"]
    B <-->|"Atomic JSON"| C["💾 ${PLUGIN_DATA}\nmission_state.json"]
    D["🛡️ agy-sentinel-plugin\n.agy_sentinel/SESSION_SNAPSHOT.md"] -->|"Auto-Read"| B
    B <-->|"net/http Bot API\nPush + /status /tasks"| E["📱 Telegram\nAuthorized Chat ID"]
```

---

## ⚡ 60-Second Quickstart

### 1. Build &amp; Install into Antigravity 2.0
Requirements: **Go 1.22+** and **Node.js 20+**.

```bash
git clone git@github.com:jolds8888-blip/agy-mission-control.git
cd agy-mission-control

# Bundles the single-file UI, compiles Go binary to bin/, and links ~/.gemini/config/plugins/
./scripts/install.sh
```

### 2. Enable Telegram Notifications (3 Minutes, Beginner-Friendly)

> **New to Telegram bots?** Read the full step-by-step **[Complete User Guide (`docs/USER_GUIDE.md`)](docs/USER_GUIDE.md)** (how to get a token from `@BotFather`, find your numeric ID via `@userinfobot`, why clicking **Start** inside your new bot chat is mandatory, and phone commands).

Create a global Antigravity `.env` file (`~/.gemini/config/.env`) so every project works out of the box:
```env
TELEGRAM_BOT_TOKEN=123456:ABC-your-bot-token
TELEGRAM_CHAT_ID=123456789
```

<p align="center">
  <a href="docs/USER_GUIDE.md">
    <img src="assets/telegram-setup-guide.png" alt="3-Minute Telegram Setup Guide" width="92%" />
  </a>
</p>

To also reply to `/status`, `/tasks`, and `/snapshot` commands from your phone:
```bash
./bin/agy-mission-control --cwd=/path/to/your/project --telegram-daemon
```

### 3. Available MCP Tools
| Tool | Visibility | Description |
| :--- | :--- | :--- |
| `open_mission_control` | `model` + UI (`aux_pane`, `global`) | Opens or refreshes the interactive Mission Control dashboard |
| `log_task_event` | `model` + inline UI | Logs/updates a mission (`pending` / `running` / `done` / `failed`) and optionally notifies Telegram |
| `notify_telegram` | `model` | Sends a text alert + optional PNG/JPG screenshot directly to Telegram |
| `app_toggle_task`, `app_clear_done`, `app_test_telegram` | `app` only | Interactive UI callbacks persisted directly by the Go server |

---

## 🔗 Part of the Antigravity &amp; AI Automation Suite

| Repository | Focus | Status |
| :--- | :--- | :--- |
| [`hybrid-vfx-skills`](https://github.com/jolds8888-blip/hybrid-vfx-skills) | Zero-GPU Beat-Synced Video FX Engine &amp; Two-Strike Playbook | **Live** |
| [`agy-sentinel-plugin`](https://github.com/jolds8888-blip/agy-sentinel-plugin) | Antigravity 2.0 Lifecycle Hooks, Log Compressor &amp; `agy-doctor` | **Live** |
| [`agy-mission-control`](https://github.com/jolds8888-blip/agy-mission-control) | MCP App Side-Pane Dashboard + Go Telegram Notification Server | **Live** |
| `ast-context-slicer` | Lightweight `tree-sitter` MCP Server for 80% Token Reduction | *Next* |

---

## 🤝 Custom Engineering &amp; Bespoke Automation

> Need custom **Go microservices, Telegram automation bots, Antigravity MCP Apps, or production AI agent tooling**?
> Explore more work on [@jolds8888-blip](https://github.com/jolds8888-blip) or reach out via the contact links on my GitHub profile for bespoke development.

<div align="center">
  <sub>Built with Go &amp; TypeScript by <a href="https://github.com/jolds8888-blip"><strong>jolds8888-blip</strong></a> • MIT License</sub>
</div>
