# Taking UI screenshots (no Docker, no Home Assistant)

For PR reviews and agents. Runs the real Go server and Gatsby dev server against
`mockha` (the fake Supervisor API) with a seeded temp database.

```bash
smart-switches/local/screenshots/run.sh start      # ~15s warm, ~1-2 min cold (npm ci + go build)
NODE_PATH=$(npm root -g) node smart-switches/local/screenshots/screenshot.mjs /tmp/out.png \
  --click "Living room"                            # repeat --click to walk through the UI
smart-switches/local/screenshots/run.sh stop
```

- Needs Node 22, Go (the toolchain in `go.mod` is fetched automatically) and
  Playwright resolvable from `NODE_PATH` (preinstalled in Claude cloud sessions;
  otherwise `npm i -g playwright && npx playwright install chromium`).
- Check out the branch you want to show *before* `run.sh start`. Gatsby hot-reloads
  edits made afterwards.
- Seed data lives in `seed.json` (two switches: a v9 with two buttons, an empty v4).
  Edit it, or `PUT /api/config` to `localhost:8124` for other states. Config shape:
  `switchesV2` keyed by uppercase-hex uuid; layouts and button names are in
  `GET /api/layout-definitions`.
- Mock executables (scenes/scripts) come from `mockha/api/data.go`.
- Env used for the server: `SWITCHES_DB` (temp DB; default is `/data/smart-switches.db`),
  `LOCAL=true`, `SUPERVISOR_HOST=localhost:8123`, `SUPERVISOR_TOKEN=<anything>`.
- `--click` prefers a button with that exact name, else the first element with that
  text. Screenshots are 1280x900 at 2x.
- Outside Home Assistant the theme falls back to Radix defaults (`static/ha-theme.js`
  reads HA's theme), so colours differ slightly from the real add-on.
- Logs: `/tmp/ss-screens/*.log` (override with `SCREENSHOT_TMP`).
