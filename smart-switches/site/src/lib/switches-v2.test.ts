import { test } from "node:test"
import assert from "node:assert/strict"

import type { Config } from "../api"
import { NO_AREA_TITLE, findByLegacyName, groupSwitchesV2, normalizeUuid } from "./switches-v2"

const sw = (uuid: string, name: string, areaId?: string, buttons: string[] = []) => ({
  uuid,
  name,
  layoutVersion: "v9",
  areaId,
  flipped: false,
  buttons: Object.fromEntries(buttons.map(b => [b, { cmd: "script.x", color: [0, 0, 255] }])),
})

const config = (...switches: ReturnType<typeof sw>[]): Config =>
  ({ switchesV2: Object.fromEntries(switches.map(s => [s.uuid, s])) }) as unknown as Config

const names: Record<string, string> = { kitchen: "Kitchen", attic: "Attic" }
const nameOf = (id: string) => names[id]

test("groups by area name with No area last, and sorts rows by name", () => {
  const groups = groupSwitchesV2(
    config(sw("A", "zeta"), sw("B", "Beta", "kitchen"), sw("C", "alpha", "kitchen"), sw("D", "Gamma", "attic")),
    nameOf,
  )

  assert.deepEqual(groups.map(g => g.title), ["Attic", "Kitchen", NO_AREA_TITLE])
  assert.deepEqual(groups[1].rows.map(r => r.name), ["alpha", "Beta"])
})

test("a switch whose area no longer exists lands in No area", () => {
  const groups = groupSwitchesV2(config(sw("A", "x", "deleted-area")), nameOf)

  assert.equal(groups.length, 1)
  assert.equal(groups[0].key, "")
  assert.equal(groups[0].title, NO_AREA_TITLE)
})

test("counts the configured buttons", () => {
  const [group] = groupSwitchesV2(config(sw("A", "x", undefined, ["on", "off", "1"])), nameOf)

  assert.equal(group.rows[0].buttons, 3)
})

test("no config or no switches gives no groups", () => {
  assert.deepEqual(groupSwitchesV2(undefined, nameOf), [])
  assert.deepEqual(groupSwitchesV2({} as Config, nameOf), [])
})

test("findByLegacyName matches the migrated name, ignoring case", () => {
  const cfg = config(sw("A", "Kitchen (v9)"), sw("B", "Hall (v4)"))

  assert.equal(findByLegacyName(cfg, "kitchen", "v9")?.uuid, "A")
  assert.equal(findByLegacyName(cfg, "Hall", "v9"), undefined)
  assert.equal(findByLegacyName(undefined, "Hall", "v4"), undefined)
})

test("normalizeUuid trims and uppercases", () => {
  assert.equal(normalizeUuid(" e6614103e7a5a437 "), "E6614103E7A5A437")
})
