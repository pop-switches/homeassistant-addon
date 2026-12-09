import * as React from "react"
import { CircleIcon } from "@radix-ui/react-icons"

export type SwitchButtonProps = {
  name: string
  style?: React.CSSProperties
}

// The basic switch button: white, rounded, with an icon centered in it.
// Fills its grid cell, so spanning cells stretch it.
const SwitchButton: React.FC<SwitchButtonProps> = ({ name, style }) => (
  <div
    data-button={name}
    style={{
      display: "flex",
      alignItems: "center",
      justifyContent: "center",
      background: "#fff",
      color: "var(--gray-11)",
      borderRadius: "var(--radius-3)",
      boxShadow: "var(--shadow-2)",
      ...style,
    }}
  >
    <CircleIcon width={20} height={20} aria-hidden />
  </div>
)

export default SwitchButton
