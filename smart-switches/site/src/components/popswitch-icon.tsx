import * as React from "react"

import popswitchIcon from "../images/popswitch.svg"

export type PopswitchIconProps = {
  size?: number
  style?: React.CSSProperties
}

// The icon is used as a mask so it takes the theme's text colour (the SVG itself is black).
const PopswitchIcon: React.FC<PopswitchIconProps> = ({ size = 24, style }) => (
  <span
    aria-hidden
    style={{
      display: "inline-block",
      width: size,
      height: size,
      flexShrink: 0,
      background: "currentColor",
      WebkitMask: `url(${popswitchIcon}) center / contain no-repeat`,
      mask: `url(${popswitchIcon}) center / contain no-repeat`,
      ...style,
    }}
  />
)

export default PopswitchIcon
