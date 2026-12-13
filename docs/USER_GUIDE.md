<div align="center">

<p align="center">
  <img src="../assets/telegram-setup-guide.png" alt="AGY Mission Control Telegram Setup Guide" width="100%" />
</p>

<h1>📘 AGY Mission Control - Complete User Guide</h1>

<p>
  <strong>A friendly, zero-guesswork guide to opening the side-pane dashboard, connecting your private Telegram Bot in 3 minutes, and checking builds from your phone.</strong>
</p>

<p>
  <a href="https://github.com/jolds8888-blip/agy-mission-control"><img src="https://img.shields.io/badge/Repository-agy--mission--control-06b6d4?style=for-the-badge&logo=github" alt="Repository"></a>
  <a href="https://github.com/jolds8888-blip"><img src="https://img.shields.io/badge/Author-@jolds8888--blip-0f172a?style=for-the-badge&logo=github" alt="Author"></a>
  <a href="../README.md"><img src="https://img.shields.io/badge/Back_to-README-10b981?style=for-the-badge" alt="Back to README"></a>
</p>

</div>

---

## 🧭 Table of Contents

1. [What This Plugin Does (Plain English)](#-1-what-this-plugin-does-plain-english)
2. [How to Connect Telegram Notifications in 3 Minutes](#-2-how-to-connect-telegram-notifications-in-3-minutes)
3. [Using Mission Control Inside Antigravity 2.0](#-3-using-mission-control-inside-antigravity-20)
4. [Controlling &amp; Checking Status from Your Phone](#-4-controlling--checking-status-from-your-phone)
5. [Copy-Paste Prompts for Your AI Agent](#-5-copy-paste-prompts-for-your-ai-agent)
6. [Common Beginner Mistakes &amp; Quick Fixes](#-6-common-beginner-mistakes--quick-fixes)

---

## 💡 1. What This Plugin Does (Plain English)

When you run long tasks in Antigravity 2.0 (building binaries, rendering videos, running long tests, or orchestrating subagents), you usually have to sit in front of the IDE scrolling logs.

**AGY Mission Control** solves that with two tools bundled into one tiny Go binary:

| Component | Where It Lives | What You Get |
| :--- | :--- | :--- |
| **Live Side-Pane Dashboard** | Inside Antigravity (`aux_pane`, sidebar, or inline chat) | Active / Done / Failed task counters, interactive task toggles, `Test Telegram` button, and live `.agy_sentinel/SESSION_SNAPSHOT.md` sync |
| **Telegram Push + Bot Server** | Your local machine -> Telegram Bot API (`https://api.telegram.org`) | Instant push messages &amp; screenshots (`notify_telegram`), plus `/status`, `/tasks`, and `/snapshot` bot commands from anywhere |

> [!NOTE]
> **100% Private &amp; Direct:** There is no third-party relay server or SaaS login. Your local Go binary talks directly to `api.telegram.org` using your own bot token and checks your numeric `TELEGRAM_CHAT_ID` so strangers cannot query your workspace.

---

## 📱 2. How to Connect Telegram Notifications in 3 Minutes

You do **not** need programming experience to set this up. Follow these 4 tiny steps once:

### Step 1: Create Your Private Bot with `@BotFather`
1. Open Telegram and search for **`@BotFather`** (verified blue checkmark).
2. Tap **Start** and send `/newbot`.
3. Pick any display name (for example: `My Antigravity Monitor`).
4. Pick a username ending in `bot` (for example: `my_agy_monitor_bot`).
5. Copy the **HTTP API Token** `@BotFather` sends you. It looks like:
   `1234567890:AAHxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`

### Step 2: Tap "Start" Inside Your New Bot Chat (Crucial!)
> [!IMPORTANT]
> Telegram blocks bots from messaging you first! Before testing notifications, click the link to your brand-new bot inside `@BotFather`'s reply (for example `t.me/my_agy_monitor_bot`) and tap **Start** (or send `/start`). Without this click, Telegram will return error `403: bot can't initiate conversation with a user`.

### Step 3: Get Your Numeric `TELEGRAM_CHAT_ID`
1. In Telegram, search for **`@userinfobot`** (or `@getmyid_bot`).
2. Tap **Start**.
3. Copy your numeric **`Id`** (for example: `987654321`). Do **not** include `@` or letters, only digits.

### Step 4: Save Credentials Locally in `~/.gemini/config/.env`
Put your token and ID in Antigravity's global `.env` file so **every workspace** on your computer can send notifications automatically without committing secrets into any Git repository:

```bash
mkdir -p ~/.gemini/config
cat << 'EOF' > ~/.gemini/config/.env
TELEGRAM_BOT_TOKEN=1234567890:AAH_REPLACE_WITH_YOUR_BOT_TOKEN
TELEGRAM_CHAT_ID=987654321
EOF
chmod 600 ~/.gemini/config/.env
```

> [!TIP]
> **Lookup Order:** Mission Control searches `.env` in your current workspace, `~/.gemini/config/.env`, and `~/.env` (plus OS environment variables). Storing secrets in `~/.gemini/config/.env` is recommended so you configure it once globally.

---

## 🖥️ 3. Using Mission Control Inside Antigravity 2.0

After running `./scripts/install.sh` from the [agy-mission-control](https://github.com/jolds8888-blip/agy-mission-control) folder (which builds the dashboard + binary and symlinks `~/.gemini/config/plugins/agy-mission-control`):

1. **Reload Antigravity plugins / start a fresh chat** so Antigravity picks up `mission_control` from `mcp_config.json`.
2. **Open the Dashboard** in any of three ways:
   - Click **Mission Control** in the left sidebar or side-pane `+` entrypoint menu.
   - Or simply ask your AI agent in chat: `"Open Mission Control"` (the agent calls `open_mission_control`).
3. **Verify Telegram Live:**
   - Check the top-right status pill inside the dashboard: it should say **`TELEGRAM READY`** (green) instead of `TELEGRAM OFFLINE`.
   - Click the **`Test Telegram`** button right inside the UI! You should receive `"AGY Mission Control ping: Go bridge active."` in your Telegram within 1 second.
4. **Interact with Your Tasks:**
   - Click any task's colored status badge (`RUNNING`, `PENDING`, `DONE`, `FAILED`) to toggle it between `running` and `done`.
   - Click **`Refresh`** to pull the newest `.agy_sentinel/SESSION_SNAPSHOT.md` and task state.
   - Click **`Clear Done`** to archive finished items off the board.

---

## 🛰️ 4. Controlling &amp; Checking Status from Your Phone

Push notifications (`log_task_event` and `notify_telegram`) work automatically whenever your AI agent finishes or reports a milestone.

If you **also** want to message your bot from your phone (`/status`, `/tasks`, `/snapshot`) while away from your keyboard, start the lightweight standalone listener in a terminal tab:

```bash
cd /path/to/agy-mission-control
./bin/agy-mission-control --cwd=/path/to/your/project --telegram-daemon
```

> [!NOTE]
> Running `--telegram-daemon` as a single terminal process avoids Telegram `getUpdates` conflicts across multiple open Antigravity windows. By default it reads workspace snapshots from `--cwd` and persists state under `~/.cache/agy-mission-control` (or any custom `--data_dir`). For single-window setups, you can instead set `AGY_MC_POLL_TELEGRAM=1` inside the MCP server environment.

### Supported Telegram Bot Commands
| Command | What the Bot Replies With |
| :--- | :--- |
| `/help` or `/start` | Online greeting + list of available commands |
| `/status` | Current project name + up to 8 latest tasks with `[STATUS]` |
| `/tasks` | Complete list of all logged tasks in the active project |
| `/snapshot` | Full raw text of `.agy_sentinel/SESSION_SNAPSHOT.md` from your workspace |

---

## 💬 5. Copy-Paste Prompts for Your AI Agent

Once the plugin is active in Antigravity, you never need to memorize tool names. Just talk normally:

- *"Open Mission Control and pin our current build steps as tracked tasks."*
- *"Run the test suite, update Mission Control when finished, and send me a Telegram message if anything fails."*
- *"Render the contact sheet PNG and send it to my Telegram using `notify_telegram` so I can inspect it on my phone."*

Under the hood, Antigravity uses:
- `open_mission_control` - opens/refreshes the visual panel
- `log_task_event` - adds/updates a task (`pending`, `running`, `done`, `failed`) and optionally sets `notify: true`
- `notify_telegram` - sends any text message and optional local PNG/JPG image (`imagePath`) directly to your Telegram chat

---

## 🛠️ 6. Common Beginner Mistakes &amp; Quick Fixes

| Symptom / Error | Cause | 10-Second Fix |
| :--- | :--- | :--- |
| Badge shows **`TELEGRAM OFFLINE`** | `~/.gemini/config/.env` missing or misspelled key names | Make sure the file has exact uppercase keys `TELEGRAM_BOT_TOKEN=...` and `TELEGRAM_CHAT_ID=...`, then reopen/reload the MCP server |
| `telegram sendMessage status 403` | You created the bot in `@BotFather` but never tapped **Start** in the bot's own chat | Open `t.me/<your_bot_username>` in Telegram, press **Start**, and click **Test Telegram** again |
| `telegram sendMessage status 401` | Invalid or revoked Bot Token | Check for extra spaces or quotes in `.env`, or run `/token` in `@BotFather` to regenerate |
| `telegram sendMessage status 400: chat not found` | Wrong `TELEGRAM_CHAT_ID` (for example your bot's ID instead of your personal user ID) | Message `@userinfobot` and copy **your own** numeric `Id` |
| `/snapshot` says no snapshot found | `agy-sentinel-plugin` is not active in this folder yet | Install [`agy-sentinel-plugin`](https://github.com/jolds8888-blip/agy-sentinel-plugin) or run its snapshot hook in the workspace |

---

<div align="center">

### Made by [@jolds8888-blip](https://github.com/jolds8888-blip)

If this guide helped you automate your Antigravity workflow, consider starring the repository:  
**[github.com/jolds8888-blip/agy-mission-control](https://github.com/jolds8888-blip/agy-mission-control)**

<sub>Looking for custom Go microservices, Telegram bots, or Antigravity MCP Apps? Reach out via <a href="https://github.com/jolds8888-blip">@jolds8888-blip</a>.</sub>

</div>
