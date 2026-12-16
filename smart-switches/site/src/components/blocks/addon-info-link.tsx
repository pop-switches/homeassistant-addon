import * as React from "react"
import Tooltip from "@mui/material/Tooltip"

import IconButton from "../inputs/icon-button"

import { useAddonInfoUrl } from "../../hooks/useAddonInfoUrl"

const LABEL = "Add-on info"

// Puzzle piece (Material Design Icons "puzzle", as used by Home Assistant)
const PuzzleIcon: React.FC = () => (
  <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor" aria-hidden>
    <path d="M20.5 11H19V7a2 2 0 0 0-2-2h-4V3.5a2.5 2.5 0 0 0-5 0V5H4a2 2 0 0 0-2 2v3.8h1.5c1.5 0 2.7 1.2 2.7 2.7s-1.2 2.7-2.7 2.7H2V20a2 2 0 0 0 2 2h3.8v-1.5c0-1.5 1.2-2.7 2.7-2.7s2.7 1.2 2.7 2.7V22H17a2 2 0 0 0 2-2v-4h1.5a2.5 2.5 0 0 0 0-5z" />
  </svg>
)

// Links to this add-on's page in Home Assistant. Renders nothing when that page can't be
// determined (e.g. opened directly by port rather than through Home Assistant).
const AddonInfoLink: React.FC = () => {
  const href = useAddonInfoUrl()
  if (!href) return null

  return (
    <Tooltip title={LABEL}>
      {/* target=_top: leave the ingress iframe and navigate Home Assistant itself */}
      <IconButton aria-label={LABEL} component="a" href={href} target="_top"><PuzzleIcon /></IconButton>
    </Tooltip>
  )
}

export default AddonInfoLink
