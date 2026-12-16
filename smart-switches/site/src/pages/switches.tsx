import * as React from "react"
import { navigate } from "gatsby"
import type { PageProps } from "gatsby"
import Typography from "@mui/material/Typography"

import { homePath } from "../components/page-shell"
import NotFound from "../components/blocks/not-found"
import PageShell from "../components/page-shell"
import { useConfig } from "../components/config-context"
import { findByLegacyName } from "../lib/switches-v2"

// Prefix the site is served under (the Home Assistant ingress path, or nothing)
declare const __PATH_PREFIX__: string | undefined

// Splits /<prefix>/switches/<uuid> into its decoded segments. Parsed from the raw pathname so
// an encoded "/" inside a segment isn't mistaken for a separator.
function routeSegments(pathname: string): string[] {
  const prefix = (typeof __PATH_PREFIX__ !== "undefined" ? __PATH_PREFIX__ : "").replace(/\/$/, "")
  const rest = pathname.startsWith(prefix) ? pathname.slice(prefix.length) : pathname

  return rest
    .replace(/^\/switches\/?/, "")
    .split("/")
    .filter(Boolean)
    .map(decodeURIComponent)
}

const NotFoundPage: React.FC = () => (
  <PageShell title="Not found" backTo={homePath()} backLabel="Back to switches">
    <NotFound what="This page" backTo={homePath()} backLabel="Back to switches" />
  </PageShell>
)

// Old links were /switches/<name>/layouts/<layout>. The server migrated each of those pairs to
// one switch named "<name> (<layout>)", so send them to that switch's page.
const LegacyRedirect: React.FC<{ switchName: string, layout: string }> = ({ switchName, layout }) => {
  const { config, loading, error } = useConfig()
  const target = findByLegacyName(config, switchName, layout)

  React.useEffect(() => {
    if (target) navigate(`${homePath()}?switch=${encodeURIComponent(target.uuid)}`, { replace: true })
  }, [target])

  if (target) return null
  if (loading) return <PageShell title="Switch" backTo={homePath()} backLabel="Back to switches"><Typography variant="body2" color="text.secondary">Loading…</Typography></PageShell>
  if (error) return <PageShell title="Switch" backTo={homePath()} backLabel="Back to switches"><Typography variant="body2" color="error">Failed to load: {error}</Typography></PageShell>

  return <NotFoundPage />
}

// Switches have no page of their own any more: they open in a dialog on the home page, so
// /switches/<uuid> links (bookmarks, old links) forward there.
const SwitchRedirect: React.FC<{ uuid: string }> = ({ uuid }) => {
  React.useEffect(() => {
    navigate(`${homePath()}?switch=${encodeURIComponent(uuid)}`, { replace: true })
  }, [uuid])

  return null
}

// Client-only route (see gatsby-node.js) covering /switches/*
const SwitchesRoute: React.FC<PageProps> = ({ location }) => {
  const segments = routeSegments(location.pathname)

  // /switches/ has no page of its own
  const redirect = segments.length === 0
  React.useEffect(() => {
    if (redirect) navigate(homePath(), { replace: true })
  }, [redirect])

  if (redirect) return null

  if (segments.length === 1) {
    return <SwitchRedirect uuid={segments[0]} />
  }

  if (segments.length === 3 && segments[1] === "layouts") {
    return <LegacyRedirect switchName={segments[0]} layout={segments[2]} />
  }

  return <NotFoundPage />
}

export default SwitchesRoute
