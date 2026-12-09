import * as React from "react"

// Slug of the add-on from Home Assistant's URL (/app/<slug>). Under Ingress this page is an
// iframe that is same-origin with Home Assistant, so the parent's location is readable.
// null when there is no readable parent (direct port access, local dev, cross-origin) or the
// parent isn't on an add-on page.
const readAddonSlug = (): string | null => {
  try {
    if (window.parent === window) return null
    const match = /\/app\/([^/]+)/.exec(window.parent.location.pathname)
    return match ? decodeURIComponent(match[1]) : null
  } catch {
    return null // cross-origin: SecurityError
  }
}

// URL of this add-on's info page in Home Assistant (/config/app/<slug>/info), or undefined
// when it can't be determined (not running inside Home Assistant). Resolved after mount
// because it depends on the browser, so the static build never renders it.
export const useAddonInfoUrl = (): string | undefined => {
  const [url, setUrl] = React.useState<string | undefined>(undefined)

  React.useEffect(() => {
    const slug = readAddonSlug()
    setUrl(slug ? `/config/app/${encodeURIComponent(slug)}/info` : undefined)
  }, [])

  return url
}
