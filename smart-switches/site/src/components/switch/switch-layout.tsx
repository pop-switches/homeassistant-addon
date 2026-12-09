import * as React from "react"

import { ButtonsByLayout } from "../../api/convenience"
import SwitchButton from "./switch-button"
import { getGeometry, gridTemplate, mismatchWarning, placement } from "./geometry"

export type SwitchLayoutProps = {
  version: string
}

// Draws a switch layout as a grid of buttons. Renders nothing for versions without geometry.
const SwitchLayout: React.FC<SwitchLayoutProps> = ({ version }) => {
  const geometry = getGeometry(version)

  React.useEffect(() => {
    const warning = mismatchWarning(version, ButtonsByLayout[version] ?? [])
    if (warning) console.warn(warning)
  }, [version])

  if (!geometry) return null

  const template = gridTemplate(geometry)

  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: template.columns,
        gridTemplateRows: template.rows,
        gap: 8,
        padding: 12,
        width: "100%",
        maxWidth: 320,
        aspectRatio: `${geometry.columns} / ${geometry.rows}`,
        boxSizing: "border-box",
        background: "var(--gray-a3)",
        border: "1px solid var(--gray-a6)",
        borderRadius: "var(--radius-4)",
      }}
    >
      {geometry.cells.map(cell => (
        <SwitchButton key={cell.name} name={cell.name} style={placement(geometry, cell)} />
      ))}
    </div>
  )
}

export default SwitchLayout
