import { build } from "esbuild";
import fs from "node:fs";
import path from "node:path";

const result = await build({
  entryPoints: ["src/app.ts"],
  bundle: true,
  minify: true,
  format: "esm",
  write: false,
});

const jsBundle = result.outputFiles[0].text;
const html = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>AGY Mission Control</title>
<style>
  :root {
    --mc-bg: var(--color-background-primary, #0b111a);
    --mc-card: var(--color-background-secondary, #111927);
    --mc-text: var(--color-text-primary, #e6edf3);
    --mc-muted: var(--color-text-secondary, #8b949e);
    --mc-border: var(--color-border-primary, rgba(34, 211, 238, 0.24));
    --mc-accent: #06b6d4;
    --mc-green: #10b981;
    --mc-amber: #f59e0b;
    --mc-red: #ef4444;
  }
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body {
    background: var(--mc-bg);
    color: var(--mc-text);
    font-family: var(--font-sans, -apple-system, BlinkMacSystemFont, "Segoe UI", Inter, sans-serif);
    padding: 14px;
    line-height: 1.4;
  }
  .topbar {
    display: flex; align-items: center; justify-content: space-between;
    gap: 8px; flex-wrap: wrap; margin-bottom: 12px;
  }
  .brand { font-size: 15px; font-weight: 800; letter-spacing: 0.02em; color: #22d3ee; }
  .proj { font-size: 12px; color: var(--mc-muted); }
  .pill {
    font-size: 10.5px; font-weight: 700; padding: 4px 10px; border-radius: 999px;
    font-family: monospace;
  }
  .pill-on { background: rgba(16,185,129,0.16); color: #34d399; border: 1px solid rgba(16,185,129,0.4); }
  .pill-off { background: rgba(148,163,184,0.14); color: var(--mc-muted); border: 1px solid rgba(148,163,184,0.3); }
  .kpis {
    display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; margin-bottom: 12px;
  }
  .kpi {
    background: var(--mc-card); border: 1px solid var(--mc-border); border-radius: 10px;
    padding: 10px 12px;
  }
  .kpi-val { font-size: 20px; font-weight: 800; font-family: monospace; color: #22d3ee; }
  .kpi-lbl { font-size: 10.5px; color: var(--mc-muted); text-transform: uppercase; }
  .actions { display: flex; gap: 8px; flex-wrap: wrap; margin-bottom: 12px; }
  button.act {
    background: rgba(6, 182, 212, 0.14); color: #22d3ee;
    border: 1px solid rgba(34, 211, 238, 0.35); border-radius: 8px;
    padding: 6px 11px; font-size: 11.5px; font-weight: 600; cursor: pointer;
  }
  button.act:hover { background: rgba(6, 182, 212, 0.24); }
  .notice {
    display: none; font-size: 11.5px; padding: 8px 10px; border-radius: 8px; margin-bottom: 10px;
  }
  .notice.ok { background: rgba(16,185,129,0.14); color: #34d399; border: 1px solid rgba(16,185,129,0.35); }
  .notice.err { background: rgba(239,68,68,0.14); color: #f87171; border: 1px solid rgba(239,68,68,0.35); }
  .section-title {
    font-size: 11px; font-weight: 700; text-transform: uppercase; letter-spacing: 0.06em;
    color: var(--mc-muted); margin: 10px 0 6px;
  }
  .card {
    background: var(--mc-card); border: 1px solid var(--mc-border); border-radius: 10px;
    padding: 10px;
  }
  .task-row {
    display: flex; align-items: flex-start; gap: 10px; padding: 7px 4px;
    border-bottom: 1px solid rgba(255,255,255,0.06);
  }
  .task-row:last-child { border-bottom: none; }
  .status-btn {
    font-size: 10px; font-weight: 800; padding: 3px 8px; border-radius: 6px; border: none;
    cursor: pointer; font-family: monospace; min-width: 68px;
  }
  .st-running, .st-pending { background: rgba(6,182,212,0.2); color: #22d3ee; }
  .st-done { background: rgba(16,185,129,0.2); color: #34d399; }
  .st-failed { background: rgba(239,68,68,0.22); color: #f87171; }
  .task-title { font-size: 12.5px; font-weight: 600; }
  .task-detail { font-size: 11px; color: var(--mc-muted); margin-top: 2px; }
  .empty { font-size: 12px; color: var(--mc-muted); padding: 8px 2px; }
  pre#sentinel-box {
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 11px; color: var(--mc-muted); white-space: pre-wrap; word-break: break-word;
  }
</style>
</head>
<body>
  <div class="topbar">
    <div>
      <div class="brand">AGY MISSION CONTROL</div>
      <div class="proj" id="project-name">Antigravity Workspace</div>
    </div>
    <span class="pill pill-off" id="tg-badge">TELEGRAM OFFLINE</span>
  </div>

  <div class="kpis">
    <div class="kpi"><div class="kpi-val" id="cnt-running">0</div><div class="kpi-lbl">Active</div></div>
    <div class="kpi"><div class="kpi-val" id="cnt-done">0</div><div class="kpi-lbl">Done</div></div>
    <div class="kpi"><div class="kpi-val" id="cnt-failed">0</div><div class="kpi-lbl">Failed</div></div>
  </div>

  <div class="actions">
    <button class="act" id="btn-refresh">Refresh</button>
    <button class="act" id="btn-tg">Test Telegram</button>
    <button class="act" id="btn-clear">Clear Done</button>
  </div>

  <div class="notice" id="notice"></div>

  <div class="section-title">Tracked Missions &amp; Background Jobs</div>
  <div class="card" id="task-list"><div class="empty">Connecting to Mission Control...</div></div>

  <div class="section-title">Sentinel Session Snapshot (.agy_sentinel)</div>
  <div class="card"><pre id="sentinel-box">Loading snapshot...</pre></div>

  <script type="module">${jsBundle}</script>
</body>
</html>
`;

const outPath = path.resolve("../cmd/agy-mission-control/dist/app.html");
fs.mkdirSync(path.dirname(outPath), { recursive: true });
fs.writeFileSync(outPath, html, "utf-8");
console.log("Built self-contained MCP App HTML:", outPath, `(${Buffer.byteLength(html)} bytes)`);
