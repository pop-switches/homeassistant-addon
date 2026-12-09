# Layout editor with a visual switch: design

Status: awaiting approval. Size: small change. Builds on
`2026-12-09-switch-layout-display-design.md` (the `SwitchLayout` component, done).

## Intent
In the layout editor page, show the switch drawn on the left and keep the
settings on the right, so a person can see which physical button they are
configuring.

## Goals
- Two panes in `site/src/components/editors/layout.tsx`: left `SwitchLayout`
  for the layout's version, right the existing settings, unchanged in content
  (Flipped, basic buttons list, long press, Add button / Configure long press).
- Clicking a button on the left highlights and scrolls to its row on the right.
- The left shows state at a glance: a configured button shows its color,
  an unconfigured one is faded, the clicked one has a selection outline.

## Non-goals
- Replacing the right-hand list with a per-button panel (the user chose to
  keep the list: "B").
- Showing long-press state on the drawing.
- Dial layouts `v5`/`v6`, which have no geometry. For them the editor keeps
  today's single-column list with no drawing.
- Changing the backend or generated client.

## Approaches
- A. Select a button, right pane shows only that button's settings. Rejected
  by the user.
- **B. Keep the full list; the drawing only highlights and scrolls to a row.
  Chosen by the user.** Smallest change; the right pane stays long.

## Design
- `SwitchButton` gains optional props: `color?: [number, number, number]`
  (draws the icon/accent in that color), `configured?: boolean` (false =
  faded), `selected?: boolean` (outline), `onClick?: () => void` (makes it a
  button element with a keyboard-focusable role and an accessible name from
  `name`). With none of them set it renders exactly as today.
- `SwitchLayout` gains optional `buttons?: Record<string, { color?: number[] }>`
  (the layout instance's configured buttons), `selected?: string` and
  `onSelect?: (name: string) => void`, and passes the right props to each cell.
- `LayoutEditor` holds `selected` state, renders the two panes side by side
  (stacked on narrow screens), gives each list row an `id`/ref so a click
  scrolls it into view and briefly highlights it.

## My calls (not yet agreed with the user)
- Configured color is shown on the icon, with the button staying white.
- Clicking an unconfigured button adds it with the same defaults as the
  existing "Add button" dropdown (`cmd: ''`, color `[0, 0, 255]`), then
  scrolls to its new row. The alternative, doing nothing until it is added
  from the dropdown, felt like a dead click.
- Wide screens: drawing on the left, settings on the right. Narrow: drawing
  above the settings.

## Left to the builder
Exact widths, breakpoint, highlight style and scroll behavior, following the
Home Assistant design guidelines in `CLAUDE.md`.
