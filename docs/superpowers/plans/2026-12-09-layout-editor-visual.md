# Layout Editor With Visual Switch Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Show the switch drawn on the left of the layout editor, keep today's settings list on the right, and let a click on a drawn button highlight and scroll to its row.

**Architecture:** `SwitchButton` and `SwitchLayout` gain optional display and interaction props (color, configured, selected, click). A small pure helper module holds the select-a-button logic so it can be tested without rendering Radix. `LayoutEditor` composes the two panes and owns the `selected` state.

**Tech Stack:** TypeScript, React 18, Radix Themes, `node:test` via `tsx` (already set up in `smart-switches/site`).

**Spec:** `docs/superpowers/specs/2026-12-09-layout-editor-visual-design.md` (builds on `2026-12-09-switch-layout-display-design.md`)

## Global Constraints

All paths are relative to `smart-switches/site/`.

- Approach B: the right pane keeps today's full list; the drawing only highlights and scrolls to a row. Do not turn the right pane into a per-button panel.
- `v5`/`v6` (no geometry): the editor keeps today's single-column list and shows no drawing.
- Configured color is drawn on the icon; the button itself stays white (`#fff`). Unconfigured buttons are faded. The selected button has an outline.
- Clicking an unconfigured button adds it with the same defaults as the existing "Add button" dropdown in `src/components/editors/layout.tsx`: `{ cmd: '', color: [0, 0, 255] }`, then scrolls to its new row.
- Fallback color when a configured button has no color: `[50, 100, 255]` (what the editor already uses for display).
- Wide screens: drawing left, settings right. Narrow: drawing above the settings.
- Long press is not shown on the drawing. No backend, OpenAPI or `src/api/` changes.
- Follow the Home Assistant design guidelines (`CLAUDE.md`); use Radix/HA CSS variables.
- Clickable buttons must be keyboard-operable (focusable, Enter/Space) and have an accessible name.

## Review Focus

- A button with no `color`, or a short/out-of-range color array: the icon color must be valid CSS, never `rgb(NaN, ...)`.
- Clicking an already-configured button must not overwrite its command or color.
- A click on a button whose row does not exist (for example `onUpdate` failed): no throw; scroll is a no-op.
- `v5`/`v6` and unknown versions: no empty left pane taking up space.
- Buttons without `onClick` (the existing display use) render exactly as before.

---

### Task 1: Interactive SwitchButton and SwitchLayout

**Files:**
- Modify: `src/components/switch/switch-button.tsx`
- Modify: `src/components/switch/switch-layout.tsx`
- Test: `src/components/switch/switch-layout.test.tsx` (add cases), `src/components/switch/switch-button.test.tsx` (create)

**Interfaces:**
- Produces:
  - `export function colorToCss(color?: number[]): string` in `switch-button.tsx`: `rgb(r, g, b)` with each channel rounded and clamped to 0-255; any missing, non-array, or non-finite channel falls back to the corresponding channel of `[50, 100, 255]`.
  - `SwitchButtonProps` becomes `{ name: string; style?: React.CSSProperties; color?: number[]; configured?: boolean; selected?: boolean; onClick?: () => void }`. Defaults: `configured` true. With none of the new props set the markup is unchanged from today.
  - `SwitchLayoutProps` becomes `{ version: string; buttons?: Record<string, { color?: number[] }>; selected?: string; onSelect?: (name: string) => void }`. A cell is `configured` when `buttons` is undefined (display use) or has the cell's name; the cell's `color` comes from `buttons[name]?.color`.

- [ ] **Step 1: Write the failing tests.**
  - `switch-button.test.tsx` with `renderToStaticMarkup`:
    - `colorToCss([10, 20, 30])` is `"rgb(10, 20, 30)"`; `colorToCss(undefined)` is `"rgb(50, 100, 255)"`; `colorToCss([300, -5, 7.4])` is `"rgb(255, 0, 7)"`; `colorToCss([10])` is `"rgb(10, 100, 255)"`.
    - A button with no new props contains no `role="button"`, no `tabindex`, and no `opacity`.
    - With `onClick`: markup contains `role="button"`, `tabindex="0"` and `aria-label="on"` (for `name="on"`).
    - With `configured={false}`: markup contains `opacity:0.45`.
    - With `selected`: markup contains `outline:2px solid var(--accent-9)`; also `aria-pressed="true"` when `onClick` is set.
    - With `color={[1,2,3]}`: markup contains `color:rgb(1, 2, 3)`.
  - Add to `switch-layout.test.tsx`: with `buttons={{ "1": { color: [9, 9, 9] } }}`, button `1` carries `color:rgb(9, 9, 9)` and does not carry `opacity`, while button `2` carries `opacity:0.45`; with `buttons` omitted no button carries `opacity`; with `selected="on"` only `data-button="on"` carries the outline.

- [ ] **Step 2: Run `npm test`; confirm the new tests fail** (missing props, missing `colorToCss`), not error on imports of existing code.

- [ ] **Step 3: Implement `colorToCss` and the new `SwitchButton` props.** Keyboard handler: Enter and Space call `onClick` (prevent default on Space). Interactive buttons get `cursor: "pointer"`.

- [ ] **Step 4: Implement the new `SwitchLayout` props** by passing `color`, `configured`, `selected` (`selected === cell.name`) and `onClick` (`() => onSelect?.(cell.name)`, only when `onSelect` is given) to each `SwitchButton`.

- [ ] **Step 5: Run `npm test` (expect all pass) and `npm run typecheck` (expect no errors).**

- [ ] **Step 6: Commit.**

```bash
git add src/components/switch
git commit -m "feat: make SwitchLayout buttons show state and accept clicks"
```

---

### Task 2: Selection helper and two-pane LayoutEditor

**Files:**
- Create: `src/components/editors/layout-selection.ts`
- Test: `src/components/editors/layout-selection.test.ts`
- Modify: `src/components/editors/layout.tsx`
- Modify: `package.json` (test script glob must also match `src/components/editors/*.test.ts`)

**Interfaces:**
- Consumes (Task 1): `SwitchLayout` with `{ version, buttons, selected, onSelect }`.
- Consumes (existing): `getGeometry(version)` from `src/components/switch/geometry.ts`.
- Produces in `layout-selection.ts` (no React, no imports beyond types):
  - `export const DEFAULT_COMMAND: { cmd: string; color: number[] }` = `{ cmd: '', color: [0, 0, 255] }`
  - `export function ensureButton<T extends { cmd?: string; color?: number[] }>(buttons: Record<string, T>, name: string): boolean`: if `buttons[name]` is missing, sets it to a fresh copy of `DEFAULT_COMMAND` (not the shared object) and returns `true`; otherwise leaves it untouched and returns `false`.
  - `export const rowDomId = (name: string): string` returning `` `layout-row-${name}` ``.

- [ ] **Step 1: Write the failing tests** in `layout-selection.test.ts`:
  - `ensureButton` on `{}` for `"3"` returns `true` and the entry equals `{ cmd: '', color: [0, 0, 255] }`.
  - On a configured button (`{ "3": { cmd: "script.x", color: [1,2,3] } }`) returns `false` and the entry is unchanged (Review Focus: no overwrite).
  - Two calls for different names produce entries that are not the same object, and mutating one's `color` does not change the other's or `DEFAULT_COMMAND.color`.
  - `rowDomId("on")` is `"layout-row-on"`.
  - Update the `test` script in `package.json` to `tsx --test src/components/switch/*.test.ts* src/components/editors/*.test.ts`.

- [ ] **Step 2: Run `npm test`; confirm the new tests fail** (module missing).

- [ ] **Step 3: Implement `layout-selection.ts`** to the signatures above.

- [ ] **Step 4: Run `npm test`; expect all pass.**

- [ ] **Step 5: Modify `LayoutEditor` in `layout.tsx`:**
  - Add `const [selected, setSelected] = React.useState<string | undefined>()`. Hooks must run before the component's early returns, so declare the state at the top of the component and keep the existing early-return guards below it.
  - Wrap the existing settings column and a new left pane in a flex container with `flexWrap: 'wrap'`, `gap: 24`, `alignItems: 'flex-start'`. The left pane renders only when `getGeometry(props.currentLayout)` is defined, and contains `<SwitchLayout version={props.currentLayout} buttons={currentLayout.buttons} selected={selected} onSelect={onSelectButton} />`.
  - `onSelectButton(name)`: `if (ensureButton(currentLayout.buttons, name)) await onUpdate()`, then `setSelected(name)`.
  - Give each basic-button row `id={rowDomId(buttonName)}`, and a highlight style (`background: 'var(--accent-a3)'`, `borderRadius: 'var(--radius-3)'`) when `buttonName === selected`. The existing `row()` helper takes an optional `highlight` boolean for this. Long-press rows are not highlighted or given ids.
  - `React.useEffect` on `[selected]`: `document.getElementById(rowDomId(selected))?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })`, no-op when the element is missing.

- [ ] **Step 6: Run `npm run typecheck` (expect no errors) and `npm test` (expect all pass).**

- [ ] **Step 7: Visual and behavior check.** Run the backend and site (`make run-server` and `make run-site` from the repo root, with `smart-switches/local/switches_v2.json` as data; if the server cannot run, use a temporary page that renders `LayoutEditor` with a hand-written config and a stub `api`, and note that in the ledger). With Playwright at 1100px and 500px wide, confirm: drawing left of the settings at 1100px and above them at 500px; clicking a configured button highlights its row; clicking an unconfigured button adds a row with default color and highlights it; a `v5` layout shows no drawing. Take labeled screenshots, view each before sending it. Remove any temporary files and generated `public/page-data/*` before committing.

- [ ] **Step 8: Commit.**

```bash
git add src/components/editors package.json
git commit -m "feat: show the switch beside the layout editor settings"
```
