#!/usr/bin/env bash
set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo "[1/2] Building self-contained MCP App HTML..."
cd "$REPO_DIR/ui"
if [ ! -d node_modules ]; then
  npm install --no-audit --no-fund
fi
npm run build

echo "[2/2] Compiling Go binary..."
cd "$REPO_DIR"
mkdir -p bin
go build -ldflags="-s -w" -o bin/agy-mission-control ./cmd/agy-mission-control
echo "Built $REPO_DIR/bin/agy-mission-control ($(du -h bin/agy-mission-control | cut -f1))"
