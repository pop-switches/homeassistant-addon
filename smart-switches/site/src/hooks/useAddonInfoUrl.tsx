import * as React from "react"

declare global {
  interface Window {
    // Provided by static/ha-theme.js (the only code that reads window.parent)
    haAddonSlug?: () => string | null
  }
}

// URL of this add-on's info page in Home Assistant (/config/app/<slug>/info), or undefined
// when it can't be determined (not running inside Home Assistant). Resolved after mount
// because it depends on the browser, so the static build never renders it.
export const useAddonInfoUrl = (): string | undefined => {
  const [url, setUrl] = React.useState<string | undefined>(undefined)

  React.useEffect(() => {
    const slug = window.haAddonSlug?.()
    setUrl(slug ? `/config/app/${encodeURIComponent(slug)}/info` : undefined)
  }, [])

  return url
}
