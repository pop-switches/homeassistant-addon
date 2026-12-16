import * as React from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { test } from "node:test"
import assert from "node:assert/strict"

import SwitchLayout from "./switch-layout"

const html = (version: string) => renderToStaticMarkup(<SwitchLayout version={version} />)
const count = (markup: string) => markup.split("data-button=").length - 1

test("v9 renders ten buttons on a three-column grid", () => {
  const markup = html("v9")
  assert.equal(count(markup), 10)
  assert.ok(markup.includes('data-button="on"'))
  assert.ok(markup.includes('data-button="off"'))
  assert.ok(markup.includes("grid-template-columns:56px 56px 56px"))
  assert.ok(markup.includes("grid-template-rows:56px 56px 56px 56px"))
})

test("button counts follow the layout", () => {
  assert.equal(count(html("v3")), 14)
  assert.equal(count(html("v4")), 10)
  assert.equal(count(html("v7")), 10)
})

test("on spans two rows in v4 and v9 and two columns in v3", () => {
  const onButton = (markup: string) => markup.match(/<div[^>]*data-button="on"[^>]*>/)?.[0] ?? ""

  assert.ok(onButton(html("v9")).includes("grid-row:1 / span 2"))
  assert.ok(onButton(html("v4")).includes("grid-row:1 / span 2"))
  assert.ok(onButton(html("v3")).includes("grid-column:1 / span 2"))
})

test("an unsupported version renders nothing", () => {
  assert.equal(html("v5"), "")
  assert.equal(html("nope"), "")
})

test("buttons and the switch background are white", () => {
  assert.equal(html("v4").split("background:#fff").length - 1, 11)
})

test("v4 and v7 render the same markup as v9", () => {
  assert.equal(html("v4"), html("v9"))
  assert.equal(html("v7"), html("v9"))
})

test("unconfigured buttons are faded", () => {
  const markup = renderToStaticMarkup(<SwitchLayout version="v9" buttons={{ "1": {} }} />)
  const tag = (name: string) => markup.match(new RegExp(`<div[^>]*data-button="${name}"[^>]*>`))?.[0] ?? ""

  assert.ok(!tag("1").includes("opacity"))
  assert.ok(tag("2").includes("opacity:0.45"))
})

test("without a buttons map nothing is faded", () => {
  assert.ok(!html("v9").includes("opacity"))
})

test("only the selected button has an outline", () => {
  const markup = renderToStaticMarkup(<SwitchLayout version="v9" selected="on" />)
  assert.equal(markup.split("outline:").length - 1, 1)
  assert.ok((markup.match(/<div[^>]*data-button="on"[^>]*>/)?.[0] ?? "").includes("outline:"))
})

test("icons stay gray whatever the button's color", () => {
  const markup = renderToStaticMarkup(<SwitchLayout version="v9" buttons={{ "1": { color: [9, 9, 9] } }} />)
  assert.ok(!markup.includes("rgb("))
  assert.equal(markup.split("color:var(--mui-palette-text-secondary)").length - 1, 10)
})
