# Configurations table home page (short design)

## Intent
Match Home Assistant's UI conventions. HA uses data tables with grouped rows, row click to open, and a `⋮` overflow menu. The add-on currently uses card lists (`NavRow`) across a home page and a per-switch page.

## Goals
- Home page ("Switches") is one table listing every configuration (switch + layout pair).
- Clicking a row opens the layout editor (`/switches/<name>/layouts/<layout>`, URLs unchanged).
- Rows are grouped by area, each group introduced by a header row (HA grouped-table style).

## Non-goals / anti-goals
- No backend, API or config-format changes.
- No collapsible groups, sorting UI or search in this change.
- Don't embed HA's own web components (iframe, not possible); use Radix `Table` styled with the HA tokens already in the site.

## Approaches
Only one sensible way: Radix Themes `Table` + HA theme tokens. Radix has no grouping, so the group header is a hand-built `Table.Row` with one full-width `Table.Cell colSpan`. (Alternative of one `Table.Body` per group was considered; the colSpan row is simpler and matches HA.) Chosen by the user: group header row, grouped by area.

## Design
- **Columns**: Switch, Layout, Buttons configured, trailing `⋮` actions. Area is the group header, so it has no column. On narrow screens the Buttons column hides.
- **Groups**: one per area, headed by the area name; areas sorted alphabetically, a "No area" group last. Within a group rows sort by switch then layout. Area names come from `useAreas`; an `areaId` that no longer resolves falls under "No area".
- **Row**: whole row is a link to the editor. `⋮` menu has Delete layout, using the existing confirm dialog; it removes only that layout.
- **Switch with no layouts** (legacy configs only): appears in "No area" as a muted "No layouts" row; its `⋮` menu has Delete switch.
- **Add**: the floating button becomes "Add configuration". Dialog: switch (type a new name or pick an existing one) + layout dropdown (layouts the chosen switch already has are disabled). Saving creates it and opens the editor.
- **Removed**: `views/switch-view.tsx`, `blocks/nav-row.tsx`, the `/switches/<name>` page and the top-bar layout picker (its dropdown is reused inside the add dialog). The editor's back button goes home; bare `/switches/<name>` redirects home.
- **Loading / error / empty states** keep today's text ("Add a configuration to get started").

## Left to the builder
Exact styling of group header rows and the `⋮` menu using HA tokens (`--ha-*`); mobile breakpoint; component file layout.

## Size
Small change: a handful of components, no tests infrastructure for the site exists, so verify by building the site and checking it in the browser.
