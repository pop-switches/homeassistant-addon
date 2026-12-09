# Switch Layout Display Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A `SwitchLayout` React component that draws a switch layout (`v3`, `v4`, `v7`, `v9`) as a grid of basic white, rounded, icon-centered `SwitchButton`s.

**Architecture:** Grid geometry lives in a pure TypeScript table keyed by layout version (no React, no imports), with helpers that turn it into CSS grid placement and support optional spacing. `SwitchLayout` renders that table with CSS grid; `SwitchButton` is the basic button. A consistency check compares table button names with the backend's `ButtonsByLayout`.

**Tech Stack:** TypeScript, React 18, `@radix-ui/react-icons`, Gatsby site in `smart-switches/site`. Tests use `node:test` run through `tsx` (new devDependency; the site has no test runner today).

**Spec:** `docs/superpowers/specs/2026-12-09-switch-layout-display-design.md`

## Global Constraints

All paths below are relative to `smart-switches/site/`.

- Layouts in scope: `v3`, `v4`, `v7`, `v9` only. Not `v5`, `v6`.
- No backend, OpenAPI or generated-client (`src/api/`) changes.
- Button: white background, rounded corners, one icon centered. No variants, colors, click handling yet.
- Geometry (no gaps in any of the four):
  - `v3`: 4 cols, 4 rows. `on` row 1 cols 1-2; `off` row 1 cols 3-4; `1`-`12` from row 2, left to right, 4 per row.
  - `v4`, `v7`: 4 cols, 3 rows. Same, with `1`-`8`.
  - `v9`: 3 cols, 4 rows. `1`-`8` in cols 1-2, left to right, 2 per row; `on` col 3 rows 1-2; `off` col 3 rows 3-4.
- Backend button lists: `v3`: `on`, `off`, `1`-`12`; `v4`, `v7`, `v9`: `on`, `off`, `1`-`8`.
- New components go in `src/components/switch/`. Follow the Home Assistant design guidelines (`CLAUDE.md`); use Radix/HA CSS variables rather than hard-coded theme colors, except the button's white.

## Review Focus

- Unknown or not-yet-supported version (e.g. `v5`): `SwitchLayout` renders nothing, does not throw.
- `ButtonsByLayout` is empty before `fetchLayoutDefinitions()` resolves: the consistency check must not warn then.
- Cells overlapping or falling outside the grid: guarded by an invariant test over every geometry.
- A layout that declares gaps: placement must stay correct after spacer tracks are inserted (tested with a synthetic geometry).
- A version whose backend list changes (button added/removed): the check reports it by name.

---

### Task 1: Geometry table and helpers

**Files:**
- Create: `src/components/switch/geometry.ts`
- Test: `src/components/switch/geometry.test.ts`
- Modify: `package.json` (add devDependency `tsx`, script `"test": "tsx --test src/components/switch/*.test.ts*"`)

**Interfaces:**
- Produces (all exported from `geometry.ts`):
  - `type Cell = { name: string; row: number; col: number; rowSpan: number; colSpan: number }` (1-based, spans >= 1)
  - `type Gaps = { afterRow?: Record<number, number>; afterColumn?: Record<number, number> }` (px of extra space after the given 1-based track)
  - `type LayoutGeometry = { columns: number; rows: number; gaps?: Gaps; cells: Cell[] }`
  - `const LAYOUT_GEOMETRY: Record<string, LayoutGeometry>` with keys `v3`, `v4`, `v7`, `v9`
  - `function getGeometry(version: string): LayoutGeometry | undefined`
  - `function validateGeometry(g: LayoutGeometry): string[]`: problems found; empty when valid (cell out of bounds, span < 1, overlapping cells, duplicate names)
  - `function gridTemplate(g: LayoutGeometry): { columns: string; rows: string }`: values for `gridTemplateColumns` / `gridTemplateRows`: `repeat`-style `1fr` tracks, with a fixed `Npx` spacer track inserted after each gapped track
  - `function placement(g: LayoutGeometry, c: Cell): { gridRow: string; gridColumn: string }`: `"start / span n"` strings, with start/span remapped to account for spacer tracks (a cell spanning across a gap also spans the spacer)
  - `function findButtonMismatches(version: string, backendButtons: string[]): { missing: string[]; extra: string[] }`: `missing` = in backend list but not in the table; `extra` = in table but not in backend list. Unknown version: everything in the backend list is `missing`.
  - `function mismatchWarning(version: string, backendButtons: string[]): string | undefined`: `undefined` when `backendButtons` is empty or there is no mismatch; otherwise one message naming the version and the missing/extra buttons.

- [ ] **Step 1: Add the test runner.** Add `tsx` as a devDependency and the `test` script to `package.json`; run `npm install`. Run `npm test` and expect it to fail with "no test files" or a missing-module error, not an install error.

- [ ] **Step 2: Write the failing tests** in `geometry.test.ts` using `node:test` and `node:assert/strict`:
  - `v4` and `v7` geometries have `columns === 4`, `rows === 3`, `on` at `{row:1,col:1,rowSpan:1,colSpan:2}`, `off` at `{row:1,col:3,rowSpan:1,colSpan:2}`, button `1` at row 2 col 1, `5` at row 3 col 1, `8` at row 3 col 4.
  - `v3`: `rows === 4`, `12` at row 4 col 4; cell names are exactly `on`, `off`, `1`-`12`.
  - `v9`: `columns === 3`, `rows === 4`; `1` row 1 col 1, `2` row 1 col 2, `3` row 2 col 1, `8` row 4 col 2; `on` `{row:1,col:3,rowSpan:2,colSpan:1}`; `off` `{row:3,col:3,rowSpan:2,colSpan:1}`.
  - For every key in `LAYOUT_GEOMETRY`, `validateGeometry` returns `[]`.
  - `validateGeometry` reports a problem for each of: out-of-bounds cell, overlapping cells, duplicate names.
  - `getGeometry("v5")` and `getGeometry("nope")` are `undefined`.
  - Synthetic 3x2 geometry with `gaps: { afterColumn: { 1: 8 } }`: `gridTemplate(...).columns === "1fr 8px 1fr 1fr"`; a cell at col 2 gets `gridColumn === "3 / span 1"`; a cell at col 1 with `colSpan: 2` gets `"1 / span 3"`.
  - `findButtonMismatches("v9", ["on","off","1",...,"8"])` is `{missing: [], extra: []}`; with `"9"` added to the backend list, `missing` is `["9"]`; with `"8"` removed, `extra` is `["8"]`; `findButtonMismatches("v5", ["on"])` has `missing: ["on"]`.
  - `mismatchWarning("v9", [])` is `undefined` (backend not loaded yet); `mismatchWarning("v9", [...matching])` is `undefined`; with `"9"` added the message contains `v9` and `9`.

- [ ] **Step 3: Run `npm test` and confirm the new tests fail** because `geometry.ts` does not exist.

- [ ] **Step 4: Implement `geometry.ts`** to the signatures above. Build the numbered-button cells with one small internal helper `numberedCells(count, columns, startRow, startCol)` rather than writing 30 cells out; build `v4`/`v7` from the same function (`v7` reuses `v4`'s geometry).

- [ ] **Step 5: Run `npm test`; expect all pass.** Run `npm run typecheck`; expect no errors.

- [ ] **Step 6: Commit.**

```bash
git add package.json package-lock.json src/components/switch/geometry.ts src/components/switch/geometry.test.ts
git commit -m "feat: add switch layout geometry table"
```

---

### Task 2: SwitchButton and SwitchLayout components

**Files:**
- Create: `src/components/switch/switch-button.tsx`
- Create: `src/components/switch/switch-layout.tsx`
- Test: `src/components/switch/switch-layout.test.tsx`

**Interfaces:**
- Consumes (Task 1): `getGeometry`, `gridTemplate`, `placement`, `findButtonMismatches`, `Cell`, `LayoutGeometry`.
- Consumes (existing): `ButtonsByLayout` from `src/api/convenience.ts` (`Record<string, string[]>`, empty until `fetchLayoutDefinitions()` resolves).
- Produces:
  - `SwitchButton: React.FC<{ name: string; style?: React.CSSProperties }>`: a `div` with `data-button={name}`, white background, `borderRadius` using `var(--radius-3)`, flex-centered `CircleIcon` from `@radix-ui/react-icons`. Square-ish: `aspectRatio: "1"` unless the cell spans (grid stretch handles that; pass nothing).
  - `SwitchLayout: React.FC<{ version: string }>`: returns `null` when `getGeometry(version)` is undefined; otherwise a `div` with `display: "grid"`, `gridTemplateColumns`/`gridTemplateRows` from `gridTemplate`, a consistent gap between cells (`gap` of 8px unless the geometry declares its own), a padded switch body behind the buttons (background `var(--gray-a3)`, border `1px solid var(--gray-a6)`, radius `var(--radius-4)`), and one `SwitchButton` per cell with `gridRow`/`gridColumn` from `placement`.
  - Dev-time check: in a `React.useEffect`, call `mismatchWarning(version, ButtonsByLayout[version] ?? [])` and `console.warn` the result when it is defined.

- [ ] **Step 1: Write the failing tests** in `switch-layout.test.tsx` using `react-dom/server`'s `renderToStaticMarkup`:
  - `<SwitchLayout version="v9" />` markup contains exactly 10 `data-button=` occurrences, includes `data-button="on"` and `data-button="off"`, and contains `grid-template-columns:1fr 1fr 1fr`.
  - `v3` renders 14 buttons; `v4` and `v7` render 10.
  - The `on` button in `v9` carries `grid-row:1 / span 2`; in `v4` it carries `grid-column:1 / span 2`.
  - `<SwitchLayout version="v5" />` renders an empty string.
  - Buttons carry a white background (`background:#fff` or equivalent in the markup).

- [ ] **Step 2: Run `npm test` and confirm the new tests fail** (modules missing).

- [ ] **Step 3: Implement `SwitchButton` and `SwitchLayout`** to the signatures above. Inline styles, following the project's existing style in `components/blocks/nav-row.tsx`.

- [ ] **Step 4: Run `npm test`; expect all pass.** Run `npm run typecheck`; expect no errors.

- [ ] **Step 5: Visual check.** Run `make run-site` and temporarily render `<SwitchLayout version="v9" />` and `v4` inside `src/pages/index.tsx` (do not commit that edit). Screenshot with Playwright, confirm both grids match the sketches in the spec (v9: `on` tall in the right column over `off`; v4: wide `on`/`off` over two rows of four). Revert the temporary page edit.

- [ ] **Step 6: Commit.**

```bash
git add src/components/switch/switch-button.tsx src/components/switch/switch-layout.tsx src/components/switch/switch-layout.test.tsx
git commit -m "feat: add SwitchLayout and SwitchButton components"
```
