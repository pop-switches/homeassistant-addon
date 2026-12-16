import * as React from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { test } from "node:test"
import assert from "node:assert/strict"

import SwitchButton from "./switch-button"

const html = (props: Partial<React.ComponentProps<typeof SwitchButton>> = {}) =>
  renderToStaticMarkup(<SwitchButton name="on" {...props} />)

test("a button without the new props renders as a plain display button", () => {
  const markup = html()
  assert.ok(!markup.includes('role="button"'))
  assert.ok(!markup.includes("tabindex"))
  assert.ok(!markup.includes("opacity"))
  assert.ok(!markup.includes("outline"))
})

test("a clickable button is a focusable, named button", () => {
  const markup = html({ onClick: () => {} })
  assert.ok(markup.includes('role="button"'))
  assert.ok(markup.includes('tabindex="0"'))
  assert.ok(markup.includes('aria-label="on"'))
})

test("an unconfigured button is faded", () => {
  assert.ok(html({ configured: false }).includes("opacity:0.45"))
})

test("a selected button has an outline and is pressed", () => {
  assert.ok(html({ selected: true }).includes("outline:2px solid var(--mui-palette-primary-main)"))
  assert.ok(html({ selected: true, onClick: () => {} }).includes('aria-pressed="true"'))
})

test("the icon is always gray", () => {
  assert.ok(html().includes("color:var(--mui-palette-text-secondary)"))
  assert.ok(html({ configured: false }).includes("color:var(--mui-palette-text-secondary)"))
})

test("the button shows its name as a ButtonIcon instead of a circle", () => {
  const markup = html({ name: "off" })
  assert.ok(markup.includes(">off<"))
  assert.ok(markup.includes("text-transform:uppercase"))
  assert.ok(!markup.includes("<svg"))
})
