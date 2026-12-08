import * as React from "react"

// Gatsby's <Head> only receives the pathname, not the query string the switch and layout
// names live in, so pages set the title themselves once they know the names.
export function useDocumentTitle(...parts: (string | undefined)[]) {
  const title = [...parts.filter(Boolean), "Smart Switches"].join(" · ")

  React.useEffect(() => {
    document.title = title
  }, [title])
}
