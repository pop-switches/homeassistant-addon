# Switch layout display component: design

Status: awaiting approval. Size: small change.

## Intent
Show a switch visually: its buttons drawn in the physical arrangement of the
hardware. Today the layout editor (`site/src/components/editors/layout.tsx`)
is a list of rows and nothing draws the switch.

## Goals
- A `SwitchLayout` component that renders a layout version as a CSS grid.
- A basic `SwitchButton`: white, rounded corners, an icon centered in it.
- Grid features shared by all layouts: cells can span several columns or rows,
  and a layout can declare spacing between particular rows or columns.
- Supports `v3`, `v4`, `v7`, `v9`.

## Non-goals
- `v5` and `v6` (dial layouts), excluded by the user.
- Button "subclasses" or variants, such as showing the configured color or
  command, long-press state, or click handling. The user wants to start with
  the basic button only. Leave a clear place to add variants later.
- Any backend, OpenAPI or generated-client change.
- Wiring the component into existing pages. Not requested.

## Anti-goals
- Do not duplicate the button list as a second source of truth without a
  check that it matches the backend list.

## Approaches considered
- **A. Frontend-only geometry table (chosen by the user).** A TypeScript table
  keyed by layout version. No backend work; geometry is presentation.
  Trade-off: button names exist in two places.
- B. Geometry in Go `LayoutDefinition`, served by `/api/layout-definitions`,
  client regenerated. One source of truth but touches Go model, OpenAPI,
  generated client and tests. Rejected as too heavy for a visual component.
- C. Shared JSON read by Go and the site. New cross-language mechanism the
  repo does not have. Rejected.

## Layout geometry (confirmed by the user)
No gaps in any of these four layouts.

| Layout | Cols | Rows | Cells |
|---|---|---|---|
| `v3` | 4 | 4 | `on` row 1 cols 1-2; `off` row 1 cols 3-4; `1`-`12` from row 2, left to right, 4 per row |
| `v4`, `v7`, `v9` | 3 | 4 | `1`-`8` in cols 1-2, left to right, 2 per row; `on` col 3 rows 1-2; `off` col 3 rows 3-4 |

Revised after the first draft: `v4` and `v7` were first described as wide
`on`/`off` on top; the user corrected them to match `v9`. `v3` is unchanged.
Each single cell is a square of a fixed size, so a layout's overall shape
follows from its rows and columns.

## Design
- Geometry table: per version, `columns`, `rows`, optional `gaps` (spacing
  before given rows or columns, empty for all four now), and `cells`, each
  `{ name, row, col, rowSpan, colSpan }`. Numbered-grid layouts are generated
  from a helper, not written out by hand.
- `SwitchLayout` takes a layout version and renders `display: grid` with the
  declared tracks. Each cell renders a `SwitchButton`.
- `SwitchButton`: white background, rounded corners, centered icon. It
  accepts the button name so variants can be added later.
- Consistency check: a test (or dev-time warning) that every cell name exists
  in the backend's button list for that version and vice versa. The backend
  lists are `v3`: `on`, `off`, `1`-`12`; `v4`, `v7`, `v9`: `on`, `off`, `1`-`8`.

## My calls (not yet agreed with the user)
- Icon: a generic circle from `@radix-ui/react-icons`, which the project
  already uses. `on`/`off` may get different icons later.
- White is the button fill; the page background must contrast with it, so
  the component draws the switch body behind the buttons in a theme-aware
  color. The exact color is left to the builder.
- File locations: `site/src/components/switch/` for the new components.

## Left to the builder
Exact sizing, gap values, icon size, and styling approach (Radix Themes
tokens versus inline styles), following the Home Assistant design guidelines
linked in `CLAUDE.md`.
