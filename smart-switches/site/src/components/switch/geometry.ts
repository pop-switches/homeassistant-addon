// Grid geometry for each switch layout version. Pure data and helpers: no React.
// Button names must match the backend's LayoutDefinitions (server/model/layout.go).

export type Cell = { name: string; row: number; col: number; rowSpan: number; colSpan: number }

// Extra space (px) after the given 1-based track
export type Gaps = { afterRow?: Record<number, number>; afterColumn?: Record<number, number> }

export type LayoutGeometry = { columns: number; rows: number; gaps?: Gaps; cells: Cell[] }

const cell = (name: string, row: number, col: number, rowSpan = 1, colSpan = 1): Cell => (
  { name, row, col, rowSpan, colSpan }
)

// Buttons "1".."count", left to right, wrapping after `columns` buttons
const numberedCells = (count: number, columns: number, startRow: number, startCol: number): Cell[] =>
  Array.from({ length: count }, (_, i) => (
    cell(String(i + 1), startRow + Math.floor(i / columns), startCol + (i % columns))
  ))

// Wide on/off across the top of a four-column grid, numbered buttons below
const fourColumn = (numbered: number): LayoutGeometry => ({
  columns: 4,
  rows: 1 + Math.ceil(numbered / 4),
  cells: [cell("on", 1, 1, 1, 2), cell("off", 1, 3, 1, 2), ...numberedCells(numbered, 4, 2, 1)],
})

const v4 = fourColumn(8)

export const LAYOUT_GEOMETRY: Record<string, LayoutGeometry> = {
  v3: fourColumn(12),
  v4,
  v7: v4,
  v9: {
    columns: 3,
    rows: 4,
    cells: [...numberedCells(8, 2, 1, 1), cell("on", 1, 3, 2, 1), cell("off", 3, 3, 2, 1)],
  },
}

export const getGeometry = (version: string): LayoutGeometry | undefined =>
  Object.prototype.hasOwnProperty.call(LAYOUT_GEOMETRY, version) ? LAYOUT_GEOMETRY[version] : undefined

export const validateGeometry = (g: LayoutGeometry): string[] => {
  const problems: string[] = []
  const occupied = new Map<string, string>()
  const names = new Set<string>()

  for (const c of g.cells) {
    if (names.has(c.name)) problems.push(`duplicate cell "${c.name}"`)
    names.add(c.name)

    if (c.rowSpan < 1 || c.colSpan < 1) problems.push(`cell "${c.name}" has a span below 1`)
    if (c.row < 1 || c.col < 1 || c.row + c.rowSpan - 1 > g.rows || c.col + c.colSpan - 1 > g.columns) {
      problems.push(`cell "${c.name}" is outside the ${g.columns}x${g.rows} grid`)
      continue
    }

    for (let r = c.row; r < c.row + c.rowSpan; r++) {
      for (let col = c.col; col < c.col + c.colSpan; col++) {
        const key = `${r},${col}`
        const other = occupied.get(key)
        if (other !== undefined) problems.push(`cells "${other}" and "${c.name}" overlap at row ${r}, column ${col}`)
        occupied.set(key, c.name)
      }
    }
  }

  return problems
}

const tracks = (count: number, size: string, gaps: Record<number, number> = {}): string => {
  const out: string[] = []
  for (let i = 1; i <= count; i++) {
    out.push(size)
    if (gaps[i]) out.push(`${gaps[i]}px`)
  }
  return out.join(" ")
}

// `cellSize` is a CSS length for every track, so each single cell is a square
export const gridTemplate = (g: LayoutGeometry, cellSize: string): { columns: string; rows: string } => ({
  columns: tracks(g.columns, cellSize, g.gaps?.afterColumn),
  rows: tracks(g.rows, cellSize, g.gaps?.afterRow),
})

// Remap a 1-based start and span onto a grid that has spacer tracks after gapped tracks
const remap = (start: number, span: number, gaps: Record<number, number> = {}): string => {
  const gapped = Object.keys(gaps).map(Number).filter(i => gaps[i])
  const before = gapped.filter(i => i < start).length
  const inside = gapped.filter(i => i >= start && i < start + span - 1).length
  return `${start + before} / span ${span + inside}`
}

export const placement = (g: LayoutGeometry, c: Cell): { gridRow: string; gridColumn: string } => ({
  gridRow: remap(c.row, c.rowSpan, g.gaps?.afterRow),
  gridColumn: remap(c.col, c.colSpan, g.gaps?.afterColumn),
})

export const findButtonMismatches = (
  version: string,
  backendButtons: string[],
): { missing: string[]; extra: string[] } => {
  const ours = new Set((getGeometry(version)?.cells ?? []).map(c => c.name))
  const theirs = new Set(backendButtons)

  return {
    missing: backendButtons.filter(b => !ours.has(b)),
    extra: [...ours].filter(b => !theirs.has(b)),
  }
}

// Undefined when the backend list has not loaded yet, or when it matches the geometry
export const mismatchWarning = (version: string, backendButtons: string[]): string | undefined => {
  if (backendButtons.length === 0) return undefined

  const { missing, extra } = findButtonMismatches(version, backendButtons)
  if (missing.length === 0 && extra.length === 0) return undefined

  return `Switch layout ${version} geometry does not match the backend: `
    + `missing buttons [${missing.join(", ")}], unknown buttons [${extra.join(", ")}]`
}

// Waits for the backend's button list, then warns if it disagrees with the geometry.
// A failed load is not a geometry problem, so it stays silent.
export const warnOnMismatch = async (
  version: string,
  loadBackendButtons: () => Promise<string[]>,
  warn: (message: string) => void,
): Promise<void> => {
  try {
    const message = mismatchWarning(version, await loadBackendButtons())
    if (message) warn(message)
  } catch {
    // Backend unavailable: nothing to compare against
  }
}
