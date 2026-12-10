import * as React from "react"

export type ButtonIconProps = Omit<React.HTMLAttributes<HTMLSpanElement>, "children"> & {
  // The button's name or number, e.g. "1" or "on". Displayed in all caps.
  name: string
}

const HEIGHT = "1.75em"

// A pill-shaped label naming a button. The border uses currentColor, so it always matches the
// text; set `color` (via style or inheritance) to change both. The pill is always at least as
// wide as it is tall, so short names (e.g. "1") render as a circle.
const ButtonIcon = React.forwardRef<HTMLSpanElement, ButtonIconProps>(({ name, style, ...props }, ref) => (
  <span
    {...props}
    ref={ref}
    style={{
      display: "inline-flex",
      alignItems: "center",
      justifyContent: "center",
      boxSizing: "border-box",
      height: HEIGHT,
      minWidth: HEIGHT,
      padding: "0 0.6em",
      border: "1px solid currentColor",
      borderRadius: 9999,
      textTransform: "uppercase",
      fontSize: "0.75em",
      fontWeight: 600,
      lineHeight: 1,
      whiteSpace: "nowrap",
      ...style,
    }}
  >
    {name}
  </span>
))
ButtonIcon.displayName = "ButtonIcon"

export default ButtonIcon
