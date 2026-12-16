import * as React from "react"
import MuiIconButton, { IconButtonProps as MuiIconButtonProps } from "@mui/material/IconButton"

export type IconButtonProps = Omit<MuiIconButtonProps, "size"> & {
  // Required: an icon-only button has no visible label
  "aria-label": string
  // Render as another element or component, e.g. a link (then pass its props, like `to` or `href`)
  component?: React.ElementType
  to?: string
  href?: string
  target?: string
}

// A circular icon button sized to Home Assistant's button height (--ha-button-height, copied
// from HA by static/ha-theme.js; fallback is HA's own 40px). Width and height are both the
// button height.
const IconButton = React.forwardRef<HTMLButtonElement, IconButtonProps>(({ sx, ...props }, ref) => (
  <MuiIconButton
    color="inherit"
    {...props}
    ref={ref}
    sx={[
      {
        width: "var(--ha-button-height, 40px)",
        height: "var(--ha-button-height, 40px)",
        flexShrink: 0,
      },
      ...(Array.isArray(sx) ? sx : [sx]),
    ]}
  />
))
IconButton.displayName = "IconButton"

export default IconButton
