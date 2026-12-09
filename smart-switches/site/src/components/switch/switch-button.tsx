import * as React from "react"
import { CircleIcon } from "@radix-ui/react-icons"

const FALLBACK_COLOR = [50, 100, 255]

// CSS color for a command's [r, g, b]; missing or invalid channels fall back to the editor's default blue
export function colorToCss(color?: number[] | null): string {
  const channel = (i: number): number => {
    const v = Array.isArray(color) ? color[i] : undefined
    return Number.isFinite(v) ? Math.min(255, Math.max(0, Math.round(v as number))) : FALLBACK_COLOR[i]
  }

  return `rgb(${channel(0)}, ${channel(1)}, ${channel(2)})`
}

export type SwitchButtonProps = {
  name: string
  style?: React.CSSProperties
  // Icon color from the button's command; the button itself stays white.
  // Undefined keeps the neutral icon; null or an invalid color uses the fallback blue.
  color?: number[] | null
  // False draws the button faded (not set up yet)
  configured?: boolean
  selected?: boolean
  // Makes the button clickable and keyboard-operable
  onClick?: () => void
}

// The basic switch button: white, rounded, with an icon centered in it.
// Fills its grid cell, so spanning cells stretch it.
const SwitchButton: React.FC<SwitchButtonProps> = ({ name, style, color, configured = true, selected, onClick }) => {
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
        color: color === undefined ? "var(--gray-11)" : colorToCss(color),
        borderRadius: "var(--radius-3)",
        boxShadow: "var(--shadow-2)",
        ...(configured ? {} : { opacity: 0.45 }),
        ...(selected ? { outline: "2px solid var(--accent-9)", outlineOffset: 2 } : {}),
        ...(onClick ? { cursor: "pointer" } : {}),
        ...style,
      }}
    >
      <CircleIcon width={20} height={20} aria-hidden />
    </div>
  )
}

export default SwitchButton
