import * as React from "react"
import { Link as GatsbyLink } from "gatsby"
import Box from "@mui/material/Box"
import Typography from "@mui/material/Typography"
import ArrowBackIcon from "@mui/icons-material/ArrowBack"

import IconButton from "./inputs/icon-button"

// Builders for page URLs. Everything under /switches/ is one client-side route
// (src/pages/switches.tsx), so there is no built page per switch; the Go server falls back
// to that page for these paths (see server/api/site.go).
export const homePath = () => "/"
export const switchPath = (uuid: string) => `/switches/${encodeURIComponent(uuid)}`

// Match the title of Home Assistant's top app bar (--ha-font-size-xl / --ha-font-weight-normal,
// copied from HA by static/ha-theme.js). Fallbacks are HA's own values (20px / 400).
const navTitleStyle = {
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
  <Box component="main" sx={{ minHeight: "100vh", color: "text.primary", bgcolor: "background.default" }}>
    <Box
      sx={{
        position: "sticky",
        top: 0,
        zIndex: 10,
        display: "flex",
        alignItems: "center",
        gap: 1,
        // Match HA's top app bar (.menu): fallbacks are HA's own values (56px / 4px / no inset).
        boxSizing: "border-box",
        height: "calc(var(--header-height, 56px) + var(--safe-area-inset-top, 0px))",
        paddingTop: "var(--safe-area-inset-top, 0px)",
        bgcolor: "background.paper",
        borderBottom: 1,
        borderColor: "divider",
      }}
    >
      {mounted && backTo && (
        <IconButton
          aria-label={backLabel}
          component={GatsbyLink}
          to={backTo}
          // Inset from the edge like HA's app bar (spacing + device notch)
          sx={{ marginInlineStart: "calc(var(--ha-space-1, 4px) + var(--safe-area-inset-left, 0px))" }}
        >
          <ArrowBackIcon />
        </IconButton>
      )}
      <Typography
        variant="h1"
        noWrap
        sx={{
          ...navTitleStyle,
          marginInlineStart: backTo ? "var(--ha-space-6, 24px)" : "calc(var(--ha-space-4, 16px) + var(--safe-area-inset-left, 0px))",
          flex: 1,
          minWidth: 0,
        }}
      >
        {title}
      </Typography>
      {actions}
    </Box>
    <Box
      sx={{
        px: fullWidth ? 0 : 2,
        pt: fullWidth ? 0 : 3,
        pb: 9,
        ...(fullWidth ? {} : { maxWidth: 900, margin: "0 auto" }),
      }}
    >
      {children}
    </Box>
  </Box>
  )
}

export default PageShell
