#!/usr/bin/env bash
set -euo pipefail

echo "===================================="
echo "   EduMatch Startup Script (Linux)  "
echo "===================================="

ROOT_DIR="$(cd "$(dirname "$0")" && pwd)"

echo "Starting Go Backend..."
(cd "$ROOT_DIR/backend" && go run ./cmd/api/main.go) &
BACKEND_PID=$!

echo "Starting Vite Frontend..."
(cd "$ROOT_DIR/frontend" && npm run dev) &
FRONTEND_PID=$!

trap 'echo "Stopping services..."; kill "$BACKEND_PID" "$FRONTEND_PID" 2>/dev/null || true' INT TERM
wait
