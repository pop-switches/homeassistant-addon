import * as React from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { test } from "node:test"
import assert from "node:assert/strict"

import ButtonIcon from "./button-icon"

test("renders the name with all-caps styling", () => {
  const markup = renderToStaticMarkup(<ButtonIcon name="on" />)
  assert.ok(markup.includes(">on<"))
  assert.ok(markup.includes("text-transform:uppercase"))
})

test("border matches text color, is a pill, and is never narrower than tall", () => {
  const markup = renderToStaticMarkup(<ButtonIcon name="1" />)
  assert.ok(markup.includes("border:1px solid currentColor"))
  assert.ok(markup.includes("border-radius:9999px"))
  assert.ok(markup.includes("height:1.75em"))
  assert.ok(markup.includes("min-width:1.75em"))
})
