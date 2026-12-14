import type { Config } from "../api"

// One table row: a switch and the layout it runs
export type SwitchRow = { uuid: string; name: string; layoutVersion: string; buttons: number }

// Rows sharing a Home Assistant area. `key` is the area id, or "" for the "No area" group.
export type SwitchGroup = { key: string; title: string; rows: SwitchRow[] }

export const NO_AREA_TITLE = "No area"

const byText = (a: string, b: string) => a.localeCompare(b, undefined, { sensitivity: "base" })

// Normalizes a device uuid the way the server does: trimmed and uppercase
export const normalizeUuid = (uuid: string): string => uuid.trim().toUpperCase()

// Groups every switch by area. Areas sort by name with "No area" last, rows by name. A switch
// whose area no longer exists (nameOf returns undefined) lands in "No area".
export function groupSwitchesV2(
  config: Config | undefined,
  nameOf: (areaId: string) => string | undefined,
): SwitchGroup[] {
  const groups = new Map<string, SwitchGroup>()

  for (const sw of Object.values(config?.switchesV2 ?? {})) {
    const title = sw.areaId ? nameOf(sw.areaId) : undefined
    const key = title ? sw.areaId! : ""

    let group = groups.get(key)
    if (!group) {
      group = { key, title: title ?? NO_AREA_TITLE, rows: [] }
      groups.set(key, group)
    }

    group.rows.push({
      uuid: sw.uuid,
      name: sw.name,
      layoutVersion: sw.layoutVersion,
      buttons: Object.keys(sw.buttons ?? {}).length,
    })
  }

  const result = [...groups.values()]
  for (const group of result) {
    group.rows.sort((a, b) => byText(a.name, b.name) || byText(a.uuid, b.uuid))
  }

  return result.sort((a, b) => {
    if (a.key === "" || b.key === "") return a.key === "" ? 1 : -1
    return byText(a.title, b.title)
  })
}

// Finds the switch the server migrated from the old switch + layout pair, which it named
// "<switch> (<layout>)". Used to keep old /switches/<name>/layouts/<layout> links working.
export function findByLegacyName(config: Config | undefined, switchName: string, layout: string) {
  const wanted = `${switchName} (${layout})`.toLowerCase()

  return Object.values(config?.switchesV2 ?? {}).find(sw => sw.name.toLowerCase() === wanted)
}
