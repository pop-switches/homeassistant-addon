// Usage: node screenshot.mjs <out.png> [--click "text"]... [--url http://localhost:7128/]
// Resolves `playwright` from NODE_PATH (preinstalled in Claude cloud sessions;
// otherwise `npm i -g playwright`). Clicks run in order, then the page is captured.
import { createRequire } from "node:module"
const require = createRequire(import.meta.url)
const { chromium } = require("playwright")

const args = process.argv.slice(2)
const out = args[0]
const clicks = []
let url = "http://localhost:7128/"
for (let i = 1; i < args.length; i++) {
  if (args[i] === "--click") clicks.push(args[++i])
  else if (args[i] === "--url") url = args[++i]
}
if (!out) { console.error("usage: screenshot.mjs <out.png> [--click text]... [--url u]"); process.exit(1) }

const browser = await chromium.launch()
const page = await browser.newPage({ viewport: { width: 1280, height: 900 }, deviceScaleFactor: 2 })
page.on("console", (m) => m.type() === "error" && console.error("console error:", m.text()))
await page.goto(url, { waitUntil: "networkidle" })
for (const text of clicks) {
  // Prefer buttons, fall back to any visible text (e.g. table rows)
  const btn = page.getByRole("button", { name: text, exact: true })
  const target = (await btn.count()) ? btn.first() : page.getByText(text).first()
  await target.click()
  await page.waitForTimeout(800)
}
await page.screenshot({ path: out })
await browser.close()
console.log("wrote", out)
