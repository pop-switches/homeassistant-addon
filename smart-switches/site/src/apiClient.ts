import { createConfiguration, DefaultApi, ServerConfiguration } from "./api"

// The generated client prepends window.location.origin to any base URL that isn't
// absolute, so a relative base like "." produces invalid URLs. Pages now live at
// different depths (/, /switch/, /switch/layout/), so the base can't be derived from the
// current page's directory. Resolve the site's path prefix instead: it is the placeholder
// swapped for the Home Assistant ingress path when files are served (nothing for direct
// access), so this works on the direct port and under
// https://host/api/hassio_ingress/<token>.
// Defined by Gatsby's webpack config for page bundles. This file is also reachable from
// src/api, which Gatsby compiles as serverless functions (where it is not defined), so it
// can't import from "gatsby".
declare const __PATH_PREFIX__: string | undefined

export function apiBaseUrl(): string {
  if (typeof window === "undefined") {
    // Gatsby server-side rendering; no requests are made during the build
    return ""
  }

  const prefix = typeof __PATH_PREFIX__ !== "undefined" ? __PATH_PREFIX__ : ""

  return window.location.origin + prefix.replace(/\/$/, "")
}

export function createApi(): DefaultApi {
  return new DefaultApi(
    createConfiguration({ baseServer: new ServerConfiguration(apiBaseUrl(), {}) })
  )
}
