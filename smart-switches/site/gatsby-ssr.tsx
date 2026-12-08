import * as React from "react"
import type { GatsbySSR } from "gatsby"
import Root from "./src/components/root"

// Radix Themes switches to dark mode with a `.dark` class on <html>. Set it from the OS-level
// prefers-color-scheme before first paint (and keep it in sync) so there is no flash on load.
const colorSchemeScript = `
(function () {
  var query = window.matchMedia('(prefers-color-scheme: dark)');
  var apply = function () {
    document.documentElement.classList.toggle('dark', query.matches);
    document.documentElement.classList.toggle('light', !query.matches);
  };
  apply();
  query.addEventListener('change', apply);
})();
`

export const wrapRootElement: GatsbySSR["wrapRootElement"] = ({ element }) => (
  <Root>{element}</Root>
)

export const onRenderBody: GatsbySSR["onRenderBody"] = ({ setHeadComponents }) => {
  setHeadComponents([
    <script key="color-scheme" dangerouslySetInnerHTML={{ __html: colorSchemeScript }} />,
  ])
}
