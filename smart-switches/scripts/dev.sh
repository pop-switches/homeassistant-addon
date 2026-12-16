#!/bin/bash
# Run the whole stack natively (no Docker): mock Home Assistant, the Go server
# and the Gatsby dev server. Ctrl-C (or any exit) stops all three.
#
#   mockha  http://127.0.0.1:8123
#   server  http://127.0.0.1:8125   (admin port, open this one; it proxies the site)
#           http://127.0.0.1:8124   (device port, only the routes switches call)
#   site    http://127.0.0.1:7128
#
# Optional env: DATA_DIR (default local/data), MOCKHA_PORT, SERVER_PORT (device), ADMIN_PORT, SITE_PORT.

set -euo pipefail

SCRIPT_DIR=$( cd -- "$( dirname -- "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )
ROOT="${SCRIPT_DIR}/.."

MOCKHA_PORT="${MOCKHA_PORT:-8123}"
SERVER_PORT="${SERVER_PORT:-8124}"
ADMIN_PORT="${ADMIN_PORT:-8125}"
SITE_PORT="${SITE_PORT:-7128}"
DATA_DIR="${DATA_DIR:-${ROOT}/local/data}"

mkdir -p "${DATA_DIR}" "${ROOT}/.dev"
LOG_DIR="${ROOT}/.dev"

PIDS=()
LAST_PID=
MOCKHA_PID=
SITE_PID=

cleanup() {
    trap - EXIT INT TERM
    echo
    echo "Stopping dev processes..."
    for pid in "${PIDS[@]:-}"; do
        [[ -n "${pid}" ]] || continue
        # Each child runs in its own process group (set -m), so kill the group
        # to also take down grandchildren (npm -> gatsby, etc.).
        kill -TERM -- "-${pid}" 2>/dev/null || kill -TERM "${pid}" 2>/dev/null || true
    done
    wait 2>/dev/null || true
}
trap cleanup EXIT INT TERM

set -m # job control: background jobs get their own process groups

start() {
    local name="$1"; shift
    echo "Starting ${name} (log: .dev/${name}.log)"
    "$@" > "${LOG_DIR}/${name}.log" 2>&1 &
    LAST_PID=$!
    PIDS+=("${LAST_PID}")
}

wait_for_port() {
    local name="$1" port="$2" pid="$3" tries=${4:-120}
    for ((i = 0; i < tries; i++)); do
        if (exec 3<>"/dev/tcp/127.0.0.1/${port}") 2>/dev/null; then
            echo "  ${name} is up on :${port}"
            return 0
        fi
        if ! kill -0 "${pid}" 2>/dev/null; then
            echo "${name} exited early; see .dev/${name}.log" >&2
            tail -n 20 "${LOG_DIR}/${name}.log" >&2 || true
            return 1
        fi
        sleep 1
    done
    echo "Timed out waiting for ${name} on :${port}" >&2
    return 1
}

# Fail fast if something else already holds a port. Otherwise wait_for_port
# would see the other process and report our (failed) child as up.
port_in_use() {
    (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null
}
busy=0
for entry in "mockha:${MOCKHA_PORT}" "server:${SERVER_PORT}" "admin:${ADMIN_PORT}" "site:${SITE_PORT}"; do
    if port_in_use "${entry#*:}"; then
        echo "Port ${entry#*:} (${entry%%:*}) is already in use. Stop whatever is using it (e.g. a leftover docker compose stack: 'docker ps'), or set MOCKHA_PORT / SERVER_PORT / ADMIN_PORT / SITE_PORT." >&2
        busy=1
    fi
done
if [[ "${busy}" == 1 ]]; then
    exit 1
fi

cd "${ROOT}/mockha"
start mockha go run . --port="${MOCKHA_PORT}"
MOCKHA_PID="${LAST_PID}"
wait_for_port mockha "${MOCKHA_PORT}" "${MOCKHA_PID}"

cd "${ROOT}/site"
start site npm run develop -- --host 127.0.0.1 -p "${SITE_PORT}"
SITE_PID="${LAST_PID}"

cd "${ROOT}/server"
LOCAL=true \
SUPERVISOR_HOST="127.0.0.1:${MOCKHA_PORT}" \
SUPERVISOR_TOKEN=mock-token-12345 \
PORT="${SERVER_PORT}" \
ADMIN_PORT="${ADMIN_PORT}" \
SWITCHES_DB="${DATA_DIR}/smart-switches.db" \
DEV_SITE_URL="http://127.0.0.1:${SITE_PORT}" \
    start server go run .
wait_for_port server "${SERVER_PORT}" "${LAST_PID}"
wait_for_port admin "${ADMIN_PORT}" "${LAST_PID}"
wait_for_port site "${SITE_PORT}" "${SITE_PID}" 300

echo
echo "Ready: http://127.0.0.1:${ADMIN_PORT}  (Ctrl-C to stop)"

# Exit as soon as any child dies, then the trap stops the rest. (Polls instead
# of `wait -n` so it works with macOS's bash 3.2.)
while true; do
    for pid in "${PIDS[@]}"; do
        kill -0 "${pid}" 2>/dev/null || break 2
    done
    sleep 1
done
echo "A dev process exited; shutting down." >&2
