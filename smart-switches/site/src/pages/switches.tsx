import * as React from "react"
import { navigate } from "gatsby"
import type { PageProps } from "gatsby"

import { homePath } from "../components/page-shell"
import SwitchView from "../components/views/switch-view"
import LayoutView from "../components/views/layout-view"
import NotFound from "../components/blocks/not-found"
import PageShell from "../components/page-shell"

// Prefix the site is served under (the Home Assistant ingress path, or nothing)
declare const __PATH_PREFIX__: string | undefined

// Splits /<prefix>/switches/<name>[/layouts/<layout>] into its decoded segments. Parsed from the
// raw pathname so an encoded "/" inside a name isn't mistaken for a separator.
function routeSegments(pathname: string): string[] {
  const prefix = (typeof __PATH_PREFIX__ !== "undefined" ? __PATH_PREFIX__ : "").replace(/\/$/, "")
  const rest = pathname.startsWith(prefix) ? pathname.slice(prefix.length) : pathname

  return rest
    .replace(/^\/switches\/?/, "")
    .split("/")
    .filter(Boolean)
    .map(decodeURIComponent)
}

// Client-only route (see gatsby-node.js) covering /switches/*
const SwitchesRoute: React.FC<PageProps> = ({ location }) => {
  const segments = routeSegments(location.pathname)

  const bare = segments.length === 0
  React.useEffect(() => {
    if (bare) navigate(homePath(), { replace: true })
  }, [bare])

  if (bare) return null

  if (segments.length === 1) {
    return <SwitchView switchName={segments[0]} />
  }

  if (segments.length === 3 && segments[1] === "layouts") {
    return <LayoutView switchName={segments[0]} layoutName={segments[2]} />
  }

  return (
    <PageShell crumbs={[{ label: "Switches", to: homePath() }, { label: "Not found" }]}>
      <NotFound what="This page" backTo={homePath()} backLabel="Back to switches" />
    </PageShell>
  )
}

export default SwitchesRoute
