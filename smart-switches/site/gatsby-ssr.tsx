import * as React from "react"
import type { GatsbySSR } from "gatsby"
import { withPrefix } from "gatsby"
import Root from "./src/components/root"

export const wrapRootElement: GatsbySSR["wrapRootElement"] = ({ element }) => (
  <Root>{element}</Root>
)

// Blocking script so the Home Assistant theme is applied before first paint
export const onRenderBody: GatsbySSR["onRenderBody"] = ({ setHeadComponents }) => {
  setHeadComponents([
    <script key="ha-theme" src={withPrefix("/ha-theme.js")} />,
  ])
}
