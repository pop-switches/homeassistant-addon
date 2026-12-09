import * as React from "react"

import { ButtonsByLayout, fetchLayoutDefinitions } from "../../api/convenience"
import SwitchButton from "./switch-button"
import { getGeometry, gridTemplate, placement, warnOnMismatch } from "./geometry"

export type SwitchLayoutProps = {
  version: string
}

// Side of one square cell. A layout's overall shape follows from its rows and columns.
const CELL_SIZE = "56px"

// Draws a switch layout as a grid of buttons. Renders nothing for versions without geometry.
const SwitchLayout: React.FC<SwitchLayoutProps> = ({ version }) => {
  const geometry = getGeometry(version)

  React.useEffect(() => {
    // fetchLayoutDefinitions is cached; awaiting it means the check runs once the list has loaded
    warnOnMismatch(version, async () => {
      await fetchLayoutDefinitions()
      return ButtonsByLayout[version] ?? []
    }, console.warn)
  }, [version])

  if (!geometry) return null

  const template = gridTemplate(geometry, CELL_SIZE)

  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: template.columns,
        gridTemplateRows: template.rows,
        gap: 8,
        padding: 12,
        width: "fit-content",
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
