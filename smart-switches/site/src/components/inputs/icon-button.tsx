import * as React from "react"
import { IconButton as RadixIconButton } from "@radix-ui/themes"

export type IconButtonProps = Omit<React.ComponentProps<typeof RadixIconButton>, "radius" | "size"> & {
  // Required: an icon-only button has no visible label
  "aria-label": string
}

// A circular, ghost icon button sized to Home Assistant's button height (--ha-button-height,
// copied from HA by static/ha-theme.js; fallback is HA's own 40px). Width and height are both
// the button height. Supports `asChild` to render as a link.
const IconButton = React.forwardRef<HTMLButtonElement, IconButtonProps>(({ style, ...props }, ref) => (
  <RadixIconButton
    variant="ghost"
    color="gray"
    size="3"
    {...props}
    ref={ref}
    style={{
      width: "var(--ha-button-height, 40px)",
      height: "var(--ha-button-height, 40px)",
      borderRadius: "100%",
      flexShrink: 0,
      ...style,
    }}
  />
))
IconButton.displayName = "IconButton"

export default IconButton
