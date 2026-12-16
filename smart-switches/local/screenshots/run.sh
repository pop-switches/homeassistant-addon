#!/usr/bin/env bash
# Starts mockha + the Go server (temp DB, seeded) + the Gatsby dev server, with no Docker.
# Usage: local/screenshots/run.sh start|stop   (run from anywhere)
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
TMP="${SCREENSHOT_TMP:-/tmp/ss-screens}"
mkdir -p "$TMP"

case "${1:-}" in
start)
  [ -d "$ROOT/site/node_modules" ] || (cd "$ROOT/site" && npm ci --no-audit --no-fund)
  (cd "$ROOT/mockha" && go build -o "$TMP/mockha" .)
  (cd "$ROOT/server" && go build -o "$TMP/server" .)
  rm -f "$TMP/sw.db"
  nohup "$TMP/mockha" --port=8123 >"$TMP/mockha.log" 2>&1 </dev/null & echo $! >"$TMP/mockha.pid"
  sleep 1
  SWITCHES_DB="$TMP/sw.db" LOCAL=true SUPERVISOR_HOST=localhost:8123 SUPERVISOR_TOKEN=mock \
    nohup "$TMP/server" >"$TMP/server.log" 2>&1 </dev/null & echo $! >"$TMP/server.pid"
  wait_for() { for _ in $(seq 1 120); do curl -sf -o /dev/null "$1" && return 0; sleep 2; done; echo "timed out waiting for $1 (see $TMP/*.log)"; exit 1; }
  wait_for localhost:8124/api/config
  curl -sf -X PUT localhost:8124/api/config -H 'content-type: application/json' \
    --data @"$ROOT/local/screenshots/seed.json" >/dev/null
  cd "$ROOT/site"
  GATSBY_TELEMETRY_DISABLED=1 nohup npx gatsby develop -p 7128 >"$TMP/gatsby.log" 2>&1 </dev/null &
  echo $! >"$TMP/gatsby.pid"
  wait_for localhost:7128/
  echo "ready: http://localhost:7128/ (logs in $TMP)"
  ;;
stop)
  for n in gatsby server mockha; do
    [ -f "$TMP/$n.pid" ] && kill "$(cat "$TMP/$n.pid")" 2>/dev/null || true
  done
  pkill -f "gatsby develop -p 7128" 2>/dev/null || true
  ;;
*) echo "usage: $0 start|stop"; exit 1 ;;
esac
