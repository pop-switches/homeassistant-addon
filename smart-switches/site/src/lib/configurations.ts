import type { Config } from "../api"

// One table row: a layout of a switch, or a switch that has no layouts yet (layoutName undefined)
export type ConfigRow = { switchName: string; layoutName?: string; buttons: number }

// Rows sharing a Home Assistant area. `key` is the area id, or "" for the "No area" group.
export type ConfigGroup = { key: string; title: string; rows: ConfigRow[] }

export const NO_AREA_TITLE = "No area"

const byText = (a: string, b: string) => a.localeCompare(b, undefined, { sensitivity: "base" })

// Groups every switch+layout pair by area. Areas sort by name with "No area" last, rows by switch
// then layout. A layout whose area no longer exists (nameOf returns undefined) lands in "No area".
export function groupConfigurations(
  config: Config | undefined,
  nameOf: (areaId: string) => string | undefined,
): ConfigGroup[] {
  const groups = new Map<string, ConfigGroup>()

  const add = (areaId: string | undefined, row: ConfigRow) => {
    const title = areaId ? nameOf(areaId) : undefined
    const key = title ? areaId! : ""
    let group = groups.get(key)
    if (!group) {
      group = { key, title: title ?? NO_AREA_TITLE, rows: [] }
      groups.set(key, group)
    }
    group.rows.push(row)
  }

  for (const [switchName, sw] of Object.entries(config?.switches ?? {})) {
    const layouts = Object.entries(sw?.layouts ?? {})
    if (layouts.length === 0) {
      add(undefined, { switchName, buttons: 0 })
      continue
    }
    for (const [layoutName, layout] of layouts) {
      add(layout.areaId, {
        switchName,
        layoutName,
        buttons: Object.keys(layout.buttons ?? {}).length,
      })
    }
  }

  const result = [...groups.values()]
  for (const group of result) {
    group.rows.sort((a, b) =>
      byText(a.switchName, b.switchName) || byText(a.layoutName ?? "", b.layoutName ?? ""))
  }

  return result.sort((a, b) => {
    if (a.key === "" || b.key === "") return a.key === "" ? 1 : -1
    return byText(a.title, b.title)
  })
}
