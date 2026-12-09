# Configurations Table Implementation Plan

> **For agentic workers:** use superpowers:executing-plans. Steps use checkboxes.

**Goal:** Replace the switch/layout card lists with one home-page table of configurations grouped by area.

**Architecture:** A pure `groupConfigurations` helper builds area groups; `ConfigurationsTable` renders them with Radix `Table`; `NewConfigurationModal` replaces the add-switch and add-layout flows. The per-switch page and `NavRow` are removed.

**Tech Stack:** Gatsby, React, Radix Themes, zod. No site test runner exists, so verification is `npm run typecheck` and `npm run build` plus a browser check.

**Spec:** `docs/superpowers/specs/2026-12-09-configurations-table-design.md`

## Global Constraints
- Editor URLs unchanged (`/switches/<name>/layouts/<layout>`); no backend or API changes.
- Switch name 1–50 chars. Areas sorted alphabetically, "No area" last; rows by switch then layout.

## Review Focus
- Layout whose `areaId` no longer exists in HA → "No area" group.
- Areas still loading → no flash of everything under "No area".
- Clicking the `⋮` menu or its items must not also open the editor.
- Switch with zero layouts → muted row, deletable.
- Existing switch chosen in the add dialog → its taken layouts are disabled.

### Task 1: Grouping helper
**Files:** Create `src/lib/configurations.ts`
**Produces:** `type ConfigRow = { switchName: string; layoutName?: string; buttons: number }`, `type ConfigGroup = { key: string; title: string; rows: ConfigRow[] }`, `groupConfigurations(config: Config | undefined, nameOf: (id: string) => string | undefined): ConfigGroup[]`
- [ ] Implement and typecheck.

### Task 2: Table
**Files:** Create `src/components/blocks/configurations-table.tsx`; modify `src/global.css` (narrow-screen hide class)
**Consumes:** Task 1. **Produces:** `ConfigurationsTable({ groups, onDeleteLayout(switchName, layoutName), onDeleteSwitch(switchName) })`
- [ ] Implement; group header = full-width `colSpan` row; row click + link navigate; `⋮` menu stops propagation.

### Task 3: Add dialog
**Files:** Create `src/components/modals/new-configuration.tsx`
**Produces:** `NewConfigurationModal({ show, onHide, switches: Config["switches"], onConfirm(switchName, layout: string) => Promise<void> })`
- [ ] Implement with zod name validation, datalist of existing switches, layout Select with taken layouts disabled.

### Task 4: Wire up and remove old pages
**Files:** Modify `src/pages/index.tsx`, `src/pages/switches.tsx`, `src/components/views/layout-view.tsx`; delete `views/switch-view.tsx`, `blocks/nav-row.tsx`, `modals/new-switch.tsx`, `inputs/layout-picker.tsx`; update `page-shell.tsx` comment if needed
- [ ] Implement; `npm run typecheck && npm run build`; check in browser.
