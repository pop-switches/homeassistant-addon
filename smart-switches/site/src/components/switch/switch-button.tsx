import * as React from "react"
import ButtonIcon from "../inputs/button-icon"

export type SwitchButtonProps = {
  name: string
  style?: React.CSSProperties
  // False draws the button faded (not set up yet)
  configured?: boolean
  selected?: boolean
  // Makes the button clickable and keyboard-operable
  onClick?: () => void
}

// The basic switch button: white, rounded, with a gray icon centered in it.
// Fills its grid cell, so spanning cells stretch it.
const SwitchButton: React.FC<SwitchButtonProps> = ({ name, style, configured = true, selected, onClick }) => {
  const interactive = onClick
    ? {
        role: "button",
        tabIndex: 0,
        "aria-label": name,
        "aria-pressed": !!selected,
        onClick,
        onKeyDown: (e: React.KeyboardEvent) => {
          if (e.key === "Enter" || e.key === " ") {
            e.preventDefault()
            onClick()
          }
        },
      }
    : {}

  return (
    <div
      data-button={name}
      {...interactive}
      style={{
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        background: "#fff",
        color: "var(--gray-11)",
        borderRadius: "var(--radius-3)",
        boxShadow: "var(--shadow-2)",
        ...(configured ? {} : { opacity: 0.45 }),
        ...(selected ? { outline: "2px solid var(--accent-9)", outlineOffset: 2 } : {}),
        ...(onClick ? { cursor: "pointer" } : {}),
        ...style,
      }}
    >
      <ButtonIcon name={name} aria-hidden />
    </div>
  )
}

export default SwitchButton
