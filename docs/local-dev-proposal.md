# Making the add-on easier to run locally

Proposal for making the add-on easy to run and interact with locally, for people and for Claude. Nothing here is implemented yet.

## Current components

| Component | Location | How it runs today |
|---|---|---|
| Go server (port 8124) | `smart-switches/server` | `make run-server` builds a Docker image (with Delve) and starts docker compose. `make test-server` and `make lint-server` run natively. Config is stored in SQLite (`/data/smart-switches.db`) with embedded migrations. Endpoints include `/api/press` and `/api/metadata`. |
| Site (Gatsby, port 7128) | `smart-switches/site` | `make run-site` starts the dev server. It is built with a `/__INGRESS_PREFIX__` placeholder that the Go server swaps at serve time. In production the server serves `site/public`. With `LOCAL=true` the server proxies non-API requests to `host.docker.internal:7128`. |
| Mock Home Assistant | `smart-switches/mockha` | Go server on port 8123 with fixed scripts, scenes, a light, a switch, two add-ons and a websocket. `make run-mockha` builds a Docker image, or run `go run . --port=8123`. |
| Local compose stack | `smart-switches/local` | Server plus mockha, with data in `local/data`. |
| Firmware | not in this repo | Seen by the add-on only as HTTP calls to `/api/press` (carrying a device `uuid`) and `/api/metadata`. |
| Docs | `pop-switches/docs` | Architecture decision records only. |
| Workflows | `.github/workflows` | `pr.yml` runs `detect-changes` and gates the other jobs. `promote.yml` runs on every push to `main` and handles releases to `release`. |

## Obstacles

1. Docker is required for `run-server`, `run-mockha` and `generate-server-sdk`. An environment without a Docker daemon can't start the stack.
2. Local mode only works inside Docker. The proxy target is `host.docker.internal:7128` and the site folder is hard-coded to `/smartswitches/site/public`.
3. `SUPERVISOR_HOST` is read once at startup and the HA paths match the Supervisor proxy. Nothing documents wiring the server to mockha without compose.
4. Three processes on three ports (mockha 8123, server 8124, Gatsby 7128) must be started by hand. There is no single command.
5. Interacting is manual. Nothing seeds switches or simulates firmware, and mockha's data is fixed in `api/data.go`, so there is no way to confirm that a press ran the right script.
6. Smaller issues: a 12 MB `mockha-linux` binary is committed, Gatsby cold-starts slowly, and `CLAUDE.md` still says config lives in `/data/switches_v2.json`.

## Proposed improvements, in order

1. **Docker-free dev command.** Add `make dev` (or `scripts/dev.sh`) that starts mockha, the server and Gatsby natively. Make the data directory, site folder and dev-site URL configurable by env var so the native run doesn't depend on Docker paths.
2. **Observable mockha.** Add endpoints that return the recorded service calls and reset them, so a test can press a switch and assert that the right script or scene ran.
3. **Firmware simulator.** A small script or CLI (for example `make press UUID=...`) that sends `/api/press` and `/api/metadata`.
4. **Seed fixture.** Preload a fresh local database with a few switches and layouts.
5. **Docs.** Add a "run it locally" section with commands and ports to `CLAUDE.md` or an `AGENTS.md`, and fix the stale JSON note. Replace the committed `mockha-linux` binary with a build step.
6. **UI verification.** Use Playwright and Chromium against port 8124 or 7128 for screenshots, once the above works.
