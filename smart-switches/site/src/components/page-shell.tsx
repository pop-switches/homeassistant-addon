import * as React from "react"
import { Link as GatsbyLink } from "gatsby"
import { Box, Flex, Heading } from "@radix-ui/themes"
import { ArrowLeftIcon } from "@radix-ui/react-icons"

import IconButton from "./inputs/icon-button"
import popswitchIcon from "../images/popswitch.svg"

// Builders for page URLs. Everything under /switches/ is one client-side route
// (src/pages/switches.tsx), so there is no built page per switch; the Go server falls back
// to that page for these paths (see server/api/site.go).
export const homePath = () => "/"
export const switchPath = (name: string) => `/switches/${encodeURIComponent(name)}`
export const layoutPath = (name: string, layout: string) =>
  `${switchPath(name)}/layouts/${encodeURIComponent(layout)}`

// Match the title of Home Assistant's top app bar (--ha-font-size-xl / --ha-font-weight-normal,
// copied from HA by static/ha-theme.js). Fallbacks are HA's own values (20px / 400).
const navTitleStyle: React.CSSProperties = {
  fontSize: "var(--ha-font-size-xl, 20px)",
  fontWeight: "var(--ha-font-weight-normal, 400)",
  lineHeight: "var(--ha-line-height-condensed, 1.2)",
}

export type PageShellProps = {
  // Title of the current page, shown in the top bar
  title: string
  // When set, a back button linking here is shown before the title
  backTo?: string
  backLabel?: string
  // Rendered on the right of the top bar
  actions?: React.ReactNode
  // Let the content span the full width (for data tables) instead of a centered column
  fullWidth?: boolean
  children: React.ReactNode
}

const PageShell: React.FC<PageShellProps> = ({ title, backTo, backLabel = "Back", actions, fullWidth, children }) => {
  // The back button is hidden by default: it is left out of the prerendered/hydrated markup and
  // only shown once the page has mounted on the client, so it can't flash on pages that
  // immediately navigate away (e.g. the bare /switches/ route redirecting home).
  const [mounted, setMounted] = React.useState(false)
  React.useEffect(() => setMounted(true), [])

  return (
  <main style={{ minHeight: "100vh", color: "var(--gray-12)", background: "var(--color-background)" }}>
    <Flex
      align="center"
      gap="2"
      style={{
        position: "sticky",
        top: 0,
        zIndex: 10,
        // Match HA's top app bar (.menu): fallbacks are HA's own values (56px / 4px / no inset).
        boxSizing: "border-box",
        height: "calc(var(--header-height, 56px) + var(--safe-area-inset-top, 0px))",
        paddingTop: "var(--safe-area-inset-top, 0px)",
        background: "var(--color-panel-solid)",
        borderBottom: "1px solid var(--gray-a6)",
      }}
    >
      {mounted && backTo && (
        <IconButton
          aria-label={backLabel}
          style={{
            // Inset from the edge like HA's app bar (spacing + device notch)
            marginInlineStart: "calc(var(--ha-space-1, 4px) + var(--safe-area-inset-left, 0px))",
          }}
          asChild
        >
          <GatsbyLink to={backTo}><ArrowLeftIcon width="20" height="20" /></GatsbyLink>
        </IconButton>
      )}
      {!backTo && (
        // The icon is used as a mask so it takes the theme's text colour (the SVG itself is black)
        <span
          aria-hidden
          style={{
            width: 28,
            height: 28,
            flexShrink: 0,
            marginInlineStart: "calc(var(--ha-space-4, 16px) + var(--safe-area-inset-left, 0px))",
            background: "var(--gray-12)",
            WebkitMask: `url(${popswitchIcon}) center / contain no-repeat`,
            mask: `url(${popswitchIcon}) center / contain no-repeat`,
          }}
        />
      )}
      <Heading as="h1" style={{ ...navTitleStyle, marginInlineStart: backTo ? "var(--ha-space-6, 24px)" : "var(--ha-space-2, 8px)", flex: 1, minWidth: 0 }} truncate>{title}</Heading>
      {actions}
    </Flex>
    <Box
      px={fullWidth ? "0" : "4"}
      pt={fullWidth ? "0" : "5"}
      pb="9"
      style={fullWidth ? undefined : { maxWidth: 900, margin: "0 auto" }}
    >
      {children}
    </Box>
  </main>
  )
}

export default PageShell
