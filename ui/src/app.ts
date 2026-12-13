import {
  App,
  applyDocumentTheme,
  applyHostStyleVariables,
} from "@modelcontextprotocol/ext-apps";

interface TaskItem {
  id: string;
  title: string;
  status: "pending" | "running" | "done" | "failed";
  detail?: string;
  updatedAt: string;
}

interface MissionState {
  projectName: string;
  tasks: TaskItem[];
  sentinelSnapshot: { found: boolean; rawText?: string };
  telegramEnabled: boolean;
  lastAlert?: string;
  updatedAt: string;
}

let currentState: MissionState = {
  projectName: "Antigravity Workspace",
  tasks: [],
  sentinelSnapshot: { found: false },
  telegramEnabled: false,
  updatedAt: "",
};

const app = new App({ name: "AGY Mission Control", version: "1.0.0" }, {});

function esc(str: string): string {
  return str
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

function setBannerNotice(msg: string, isError = false): void {
  const el = document.getElementById("notice");
  if (!el) return;
  el.textContent = msg;
  el.className = isError ? "notice err" : "notice ok";
  el.style.display = msg ? "block" : "none";
}

function renderState(next?: unknown): void {
  if (next && typeof next === "object" && "tasks" in (next as Record<string, unknown>)) {
    currentState = next as MissionState;
  }

  const projectEl = document.getElementById("project-name");
  if (projectEl) projectEl.textContent = currentState.projectName || "Antigravity Workspace";

  const tgBadge = document.getElementById("tg-badge");
  if (tgBadge) {
    tgBadge.textContent = currentState.telegramEnabled ? "TELEGRAM READY" : "TELEGRAM OFFLINE";
    tgBadge.className = currentState.telegramEnabled ? "pill pill-on" : "pill pill-off";
  }

  const tasks = currentState.tasks || [];
  const running = tasks.filter((t) => t.status === "running" || t.status === "pending").length;
  const done = tasks.filter((t) => t.status === "done").length;
  const failed = tasks.filter((t) => t.status === "failed").length;

  const setNum = (id: string, val: number) => {
    const node = document.getElementById(id);
    if (node) node.textContent = String(val);
  };
  setNum("cnt-running", running);
  setNum("cnt-done", done);
  setNum("cnt-failed", failed);

  const listEl = document.getElementById("task-list");
  if (listEl) {
    if (tasks.length === 0) {
      listEl.innerHTML = `<div class="empty">No active missions logged yet. Call <code>log_task_event</code> or trigger a workflow.</div>`;
    } else {
      listEl.innerHTML = tasks
        .map(
          (t) => `
          <div class="task-row" data-id="${esc(t.id)}">
            <button class="status-btn st-${esc(t.status)}" data-toggle="${esc(t.id)}" title="Toggle done/running">
              ${esc(t.status.toUpperCase())}
            </button>
            <div class="task-body">
              <div class="task-title">${esc(t.title)}</div>
              ${t.detail ? `<div class="task-detail">${esc(t.detail)}</div>` : ""}
            </div>
          </div>`
        )
        .join("");

      listEl.querySelectorAll<HTMLButtonElement>("button[data-toggle]").forEach((btn) => {
        btn.addEventListener("click", async () => {
          const id = btn.dataset.toggle;
          if (!id) return;
          try {
            const res = await app.callServerTool({ name: "app_toggle_task", arguments: { id } });
            if (res.structuredContent) renderState(res.structuredContent);
          } catch (err) {
            setBannerNotice(String(err), true);
          }
        });
      });
    }
  }

  const snapEl = document.getElementById("sentinel-box");
  if (snapEl) {
    snapEl.textContent = currentState.sentinelSnapshot?.found
      ? currentState.sentinelSnapshot.rawText || ""
      : "No .agy_sentinel/SESSION_SNAPSHOT.md found yet. Install agy-sentinel-plugin to sync live snapshots.";
  }

  if (currentState.lastAlert) {
    setBannerNotice(currentState.lastAlert, false);
  }
}

async function callAppAction(toolName: string, noticeOk: string): Promise<void> {
  try {
    const res = await app.callServerTool({ name: toolName, arguments: {} });
    if (res.isError) {
      const txt = res.content?.map((c) => ("text" in c ? c.text : "")).join(" ") || "Action failed";
      setBannerNotice(txt, true);
      return;
    }
    if (res.structuredContent) renderState(res.structuredContent);
    if (noticeOk) setBannerNotice(noticeOk, false);
  } catch (err) {
    setBannerNotice(String(err), true);
  }
}

// Register handlers BEFORE connect() per Antigravity MCP Apps spec
app.ontoolinput = () => {
  setBannerNotice("Syncing Mission Control...", false);
};

app.ontoolresult = (result) => {
  setBannerNotice("", false);
  if (result?.structuredContent) {
    renderState(result.structuredContent);
  }
};

app.onhostcontextchanged = (ctx) => {
  if (ctx.theme) applyDocumentTheme(ctx.theme);
  if (ctx.styles?.variables) applyHostStyleVariables(ctx.styles.variables);
};

async function boot(): Promise<void> {
  document.getElementById("btn-refresh")?.addEventListener("click", () => {
    void callAppAction("app_get_state", "State refreshed.");
  });
  document.getElementById("btn-clear")?.addEventListener("click", () => {
    void callAppAction("app_clear_done", "Cleared completed tasks.");
  });
  document.getElementById("btn-tg")?.addEventListener("click", () => {
    void callAppAction("app_test_telegram", "Telegram ping sent.");
  });

  await app.connect();
  const ctx = app.getHostContext();
  if (ctx?.theme) applyDocumentTheme(ctx.theme);
  if (ctx?.styles?.variables) applyHostStyleVariables(ctx.styles.variables);

  // Pull initial state when opened directly from sidebar / "+" menu
  if (!currentState.updatedAt) {
    await callAppAction("app_get_state", "");
  } else {
    renderState();
  }
}

void boot();
