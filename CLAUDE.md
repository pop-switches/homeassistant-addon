# Home Assistant Add-on

Web UI for configuring smart switches. **Go backend** + **React frontend**.

## Architecture

- **Backend**: [smart-switches/server/](smart-switches/server/) - Go server (port 8124) with Huma v2 + OpenAPI
  - Receives button press events from firmware at `/api/press`
  - Executes HA scripts/scenes via Supervisor API
  - Config stored in `/data/switches_v2.json`

- **Frontend**: [smart-switches/site/](smart-switches/site/) - Gatsby + Radix Themes (theme follows Home Assistant via `static/ha-theme.js`)
  - TypeScript client auto-generated from OpenAPI spec into `site/src/api/` (not committed; hand-written helpers live in `site/src/lib/`)
  - Dev server: port 7128, production: port 8124

## Design

Follow the Home Assistant design guidelines when building or changing UI: https://contributors.home-assistant.io/design

## Key Files

- [smart-switches/config.yml](smart-switches/config.yml) - HA add-on manifest
- [smart-switches/server/api/press.go](smart-switches/server/api/press.go) - Button press handler
- [smart-switches/server/homeassistant/api.go](smart-switches/server/homeassistant/api.go) - HA Supervisor integration
- [smart-switches/site/src/pages/index.tsx](smart-switches/site/src/pages/index.tsx) - Main UI

## Development

```bash
make tidy-server        # Tidy Go modules (run after go.mod changes!)
make build-server       # Build Go backend
make run-server         # Run backend (port 8124)
make generate-server-sdk # Regenerate OpenAPI spec + TypeScript client (needs Docker)
make run-site           # Run frontend dev server (port 7128; generates the client on first run)
```

**Important**: Always run `make tidy-server` after changing Go dependencies before committing.

**Generated files are not committed**: `server/spec/`, `site/src/api/` and `site/public/` are ignored. The add-on image builds all of them itself (see `smart-switches/Dockerfile`). After changing the server's API, run `make generate-server-sdk` to refresh the client locally. If you change the OpenAPI generator version, update both the Dockerfile and the Makefile.
