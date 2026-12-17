# Home Assistant Add-on

Web UI for configuring smart switches. **Go backend** + **React frontend**.

## Architecture

- **Backend**: [smart-switches/server/](smart-switches/server/) - Go server (port 8124) with Huma v2 + OpenAPI
  - Receives button press events from firmware at `/api/press`
  - Executes HA scripts/scenes via Supervisor API
  - Config stored in `/data/switches_v2.json`

- **Frontend**: [smart-switches/site/](smart-switches/site/) - Gatsby + Material UI (theme follows Home Assistant via `static/ha-theme.js`)
  - TypeScript client auto-generated from OpenAPI spec
  - Dev server: port 7128, production: port 8124

## Design

Follow the Home Assistant design guidelines when building or changing UI: https://contributors.home-assistant.io/design

### Home Assistant CSS variables

All Home Assistant CSS variables are defined at https://github.com/home-assistant/frontend/tree/dev/src/resources/theme

- When the user mentions a CSS variable (e.g. `--primary-color`), look it up in that directory to confirm it exists.
- If it cannot be found there, **warn the user** that you were unable to find it and that they may be referencing a variable that is not defined. Do not silently use or invent it.

## Key Files

- [smart-switches/config.yml](smart-switches/config.yml) - HA add-on manifest
- [smart-switches/server/api/press.go](smart-switches/server/api/press.go) - Button press handler
- [smart-switches/server/homeassistant/api.go](smart-switches/server/homeassistant/api.go) - HA Supervisor integration
- [smart-switches/server/api/devices.go](smart-switches/server/api/devices.go) - Device heartbeats, device list and OTA update endpoints (ARCH-005)
- [smart-switches/server/firmware/](smart-switches/server/firmware/) - GitHub release checker and bundle cache (`/data/firmware/`)
- [smart-switches/server/ota/](smart-switches/server/ota/) - Pushes a release to one device at a time over its `/ota/*` endpoints
- [smart-switches/site/src/pages/index.tsx](smart-switches/site/src/pages/index.tsx) - Main UI

## Branches

Open PRs against `main`. `release` is release-only: a workflow merges `main` into it, then versions, tags and releases. Never hand-edit `version:` in `config.yml` or `CHANGELOG.md`.

Base new branches for changes off `main`. If any change manually touches `version:` in `config.yml` or `CHANGELOG.md`, revert those edits before committing or opening the PR.

## Development

```bash
make tidy-server        # Tidy Go modules (run after go.mod changes!)
make build-server       # Build Go backend
make dev                # Run mock HA + server + site natively, no Docker (open :8124, site edits hot-reload; Ctrl-C stops all)
make run-server         # Run backend in Docker (port 8124)
make generate-server-sdk # Regenerate TypeScript client
make run-site           # Run frontend dev server (port 7128)
```

**Important**: Always run `make tidy-server` after changing Go dependencies before committing.

**The built site is not committed**: `site/public/` is ignored and built by the image (see `smart-switches/Dockerfile`). Use `make build-site` to build it locally. The OpenAPI spec (`server/spec/`) and TypeScript client (`site/src/api/`) are still generated and committed.

## UI changes and screenshots

When a PR changes the UI, use the `pr-screenshots` skill ([.claude/skills/pr-screenshots/SKILL.md](.claude/skills/pr-screenshots/SKILL.md)) to put screenshots in the PR description. Run it again after any later push that changes how the UI looks, so the screenshots always match the latest code.

## Pull requests

All pull requests must target the `main` branch.
