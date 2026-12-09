import { test } from "node:test"
import assert from "node:assert/strict"

import { DEFAULT_COMMAND, ensureButton, rowDomId } from "./layout-selection"

type Buttons = Record<string, { cmd?: string; color?: number[] }>

test("ensureButton adds a missing button with the default command", () => {
  const buttons: Buttons = {}

  assert.equal(ensureButton(buttons, "3"), true)
  assert.deepEqual(buttons["3"], { cmd: "", color: [0, 0, 255] })
})

test("ensureButton leaves a configured button untouched", () => {
  const buttons: Buttons = { "3": { cmd: "script.x", color: [1, 2, 3] } }

  assert.equal(ensureButton(buttons, "3"), false)
  assert.deepEqual(buttons["3"], { cmd: "script.x", color: [1, 2, 3] })
})

test("ensureButton gives each button its own copy of the default", () => {
  const buttons: Buttons = {}
  ensureButton(buttons, "1")
  ensureButton(buttons, "2")
  buttons["1"].color![0] = 99

  assert.notEqual(buttons["1"], buttons["2"])
  assert.deepEqual(buttons["2"].color, [0, 0, 255])
  assert.deepEqual(DEFAULT_COMMAND.color, [0, 0, 255])
})

test("rowDomId names the editor row for a button", () => {
  assert.equal(rowDomId("on"), "layout-row-on")
})
