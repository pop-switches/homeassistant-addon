import * as React from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { test } from "node:test"
import assert from "node:assert/strict"

import SwitchButton, { colorToCss } from "./switch-button"

const html = (props: Partial<React.ComponentProps<typeof SwitchButton>> = {}) =>
  renderToStaticMarkup(<SwitchButton name="on" {...props} />)

test("colorToCss formats, clamps and falls back per channel", () => {
  assert.equal(colorToCss([10, 20, 30]), "rgb(10, 20, 30)")
  assert.equal(colorToCss(undefined), "rgb(50, 100, 255)")
  assert.equal(colorToCss([300, -5, 7.4]), "rgb(255, 0, 7)")
  assert.equal(colorToCss([10]), "rgb(10, 100, 255)")
  assert.equal(colorToCss([NaN, 1, 2]), "rgb(50, 1, 2)")
})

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
  assert.ok(html({ selected: true }).includes("outline:2px solid var(--accent-9)"))
  assert.ok(html({ selected: true, onClick: () => {} }).includes('aria-pressed="true"'))
})

test("a configured color is drawn on the icon", () => {
  assert.ok(html({ color: [1, 2, 3] }).includes("color:rgb(1, 2, 3)"))
})

test("a null color falls back like a missing one", () => {
  assert.equal(colorToCss(null), "rgb(50, 100, 255)")
})

test("the button shows its name as a ButtonIcon instead of a circle", () => {
  const markup = html({ name: "off" })
  assert.ok(markup.includes(">off<"))
  assert.ok(markup.includes("text-transform:uppercase"))
  assert.ok(!markup.includes("<svg"))
})
