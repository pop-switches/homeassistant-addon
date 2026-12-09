import { test } from "node:test"
import assert from "node:assert/strict"

import {
  LAYOUT_GEOMETRY,
  findButtonMismatches,
  getGeometry,
  gridTemplate,
  mismatchWarning,
  warnOnMismatch,
  placement,
  validateGeometry,
  type Cell,
  type LayoutGeometry,
} from "./geometry"

const cell = (g: LayoutGeometry, name: string): Cell | undefined => g.cells.find(c => c.name === name)

const numbers = (n: number) => Array.from({ length: n }, (_, i) => String(i + 1))
const backend = (n: number) => ["on", "off", ...numbers(n)]

test("v4 and v7 are 4 columns by 3 rows with wide on/off on top", () => {
  for (const version of ["v4", "v7"]) {
    const g = getGeometry(version)!
    assert.equal(g.columns, 4)
    assert.equal(g.rows, 3)
    assert.deepEqual(cell(g, "on"), { name: "on", row: 1, col: 1, rowSpan: 1, colSpan: 2 })
    assert.deepEqual(cell(g, "off"), { name: "off", row: 1, col: 3, rowSpan: 1, colSpan: 2 })
    assert.deepEqual(cell(g, "1"), { name: "1", row: 2, col: 1, rowSpan: 1, colSpan: 1 })
    assert.deepEqual(cell(g, "5"), { name: "5", row: 3, col: 1, rowSpan: 1, colSpan: 1 })
    assert.deepEqual(cell(g, "8"), { name: "8", row: 3, col: 4, rowSpan: 1, colSpan: 1 })
  }
})

test("v3 is 4 columns by 4 rows with buttons 1-12", () => {
  const g = getGeometry("v3")!
  assert.equal(g.columns, 4)
  assert.equal(g.rows, 4)
  assert.deepEqual(cell(g, "12"), { name: "12", row: 4, col: 4, rowSpan: 1, colSpan: 1 })
  assert.deepEqual(g.cells.map(c => c.name).sort(), backend(12).sort())
})

test("v9 puts 1-8 in two columns and tall on/off in the third", () => {
  const g = getGeometry("v9")!
  assert.equal(g.columns, 3)
  assert.equal(g.rows, 4)
  assert.deepEqual(cell(g, "1"), { name: "1", row: 1, col: 1, rowSpan: 1, colSpan: 1 })
  assert.deepEqual(cell(g, "2"), { name: "2", row: 1, col: 2, rowSpan: 1, colSpan: 1 })
  assert.deepEqual(cell(g, "3"), { name: "3", row: 2, col: 1, rowSpan: 1, colSpan: 1 })
  assert.deepEqual(cell(g, "8"), { name: "8", row: 4, col: 2, rowSpan: 1, colSpan: 1 })
  assert.deepEqual(cell(g, "on"), { name: "on", row: 1, col: 3, rowSpan: 2, colSpan: 1 })
  assert.deepEqual(cell(g, "off"), { name: "off", row: 3, col: 3, rowSpan: 2, colSpan: 1 })
})

test("every shipped geometry is valid", () => {
  for (const [version, g] of Object.entries(LAYOUT_GEOMETRY)) {
    assert.deepEqual(validateGeometry(g), [], version)
  }
})

test("only v3, v4, v7 and v9 have geometry", () => {
  assert.deepEqual(Object.keys(LAYOUT_GEOMETRY).sort(), ["v3", "v4", "v7", "v9"])
  assert.equal(getGeometry("v5"), undefined)
  assert.equal(getGeometry("nope"), undefined)
})

test("validateGeometry reports out-of-bounds, overlapping and duplicate cells", () => {
  const one = (name: string, row: number, col: number, rowSpan = 1, colSpan = 1): Cell => ({ name, row, col, rowSpan, colSpan })

  assert.notEqual(validateGeometry({ columns: 2, rows: 1, cells: [one("a", 1, 2, 1, 2)] }).length, 0, "out of bounds")
  assert.notEqual(validateGeometry({ columns: 2, rows: 1, cells: [one("a", 1, 1, 1, 2), one("b", 1, 2)] }).length, 0, "overlap")
  assert.notEqual(validateGeometry({ columns: 2, rows: 1, cells: [one("a", 1, 1), one("a", 1, 2)] }).length, 0, "duplicate")
})

test("gaps insert spacer tracks and remap placement", () => {
  const g: LayoutGeometry = {
    columns: 3,
    rows: 2,
    gaps: { afterColumn: { 1: 8 } },
    cells: [
      { name: "a", row: 1, col: 1, rowSpan: 1, colSpan: 1 },
      { name: "b", row: 1, col: 2, rowSpan: 1, colSpan: 1 },
      { name: "wide", row: 2, col: 1, rowSpan: 1, colSpan: 2 },
    ],
  }

  assert.equal(gridTemplate(g, "56px").columns, "56px 8px 56px 56px")
  assert.equal(gridTemplate(g, "56px").rows, "56px 56px")
  assert.equal(placement(g, g.cells[1]).gridColumn, "3 / span 1")
  assert.equal(placement(g, g.cells[2]).gridColumn, "1 / span 3")
  assert.equal(placement(g, g.cells[0]).gridRow, "1 / span 1")
})

test("findButtonMismatches names missing and extra buttons", () => {
  assert.deepEqual(findButtonMismatches("v9", backend(8)), { missing: [], extra: [] })
  assert.deepEqual(findButtonMismatches("v9", backend(9)).missing, ["9"])
  assert.deepEqual(findButtonMismatches("v9", backend(8).filter(b => b !== "8")).extra, ["8"])
  assert.deepEqual(findButtonMismatches("v5", ["on"]).missing, ["on"])
})

test("mismatchWarning is silent until the backend list loads and when matching", () => {
  assert.equal(mismatchWarning("v9", []), undefined)
  assert.equal(mismatchWarning("v9", backend(8)), undefined)

  const warning = mismatchWarning("v9", backend(9))
  assert.ok(warning?.includes("v9"))
  assert.ok(warning?.includes("9"))
})

test("warnOnMismatch warns once the backend list has loaded and differs", async () => {
  const warnings: string[] = []
  await warnOnMismatch("v9", async () => backend(9), m => warnings.push(m))
  assert.equal(warnings.length, 1)
  assert.ok(warnings[0].includes("v9"))
})

test("warnOnMismatch stays quiet when the lists match or loading fails", async () => {
  const warnings: string[] = []
  await warnOnMismatch("v9", async () => backend(8), m => warnings.push(m))
  await warnOnMismatch("v9", async () => { throw new Error("offline") }, m => warnings.push(m))
  assert.deepEqual(warnings, [])
})
