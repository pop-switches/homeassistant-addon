import * as React from "react"
import { Button, Dialog, Flex, Text } from "@radix-ui/themes"

import type { Area, Config, SwitchV2 } from "../../api"
import LayoutEditor from "../editors/layout"
import { useConfig } from "../config-context"
import { useSnackbar } from "../snackbar"

export type SwitchModalProps = {
  // The switch to show; the modal is closed when this is undefined
  uuid?: string
  // Start in edit mode (e.g. right after adding a switch)
  startEditing?: boolean
  areas?: Area[]
  onClose: () => void
}

// Software version as reported by the switch: a string, "none" if it has never reported, or
// "unknown" if the lookup failed. undefined while loading.
type Version = { state: "known", value: string } | { state: "none" | "unknown" } | undefined

const cloneSwitch = (sw: SwitchV2): SwitchV2 => ({
  ...sw,
  buttons: Object.fromEntries(Object.entries(sw.buttons ?? {}).map(([key, command]) => [key, { ...command }])),
})

const MetaRow: React.FC<{ label: string, children: React.ReactNode }> = ({ label, children }) => (
  <Flex justify="between" gap="4" py="2" style={{ borderBottom: "1px solid var(--gray-a4)" }}>
    <Text size="2" color="gray">{label}</Text>
    <Text size="2" style={{ textAlign: "right", wordBreak: "break-all" }}>{children}</Text>
  </Flex>
)

// Shows a switch read-only, with an Edit button that turns the same dialog into an editor.
// Edits are held in a draft and only sent to the server when Save is clicked.
const SwitchModal: React.FC<SwitchModalProps> = ({ uuid, startEditing, areas, onClose }) => {
  const { api, config, saveConfig } = useConfig()
  const snackbar = useSnackbar()

  const saved = uuid ? config?.switchesV2[uuid] : undefined

  const [draft, setDraft] = React.useState<SwitchV2 | undefined>(undefined)
  const [saving, setSaving] = React.useState(false)
  const [version, setVersion] = React.useState<Version>(undefined)
  const editing = draft !== undefined

  // Each time a switch is opened, start in view mode (or edit mode when asked to)
  React.useEffect(() => {
    setSaving(false)
    const sw = uuid ? config?.switchesV2[uuid] : undefined
    setDraft(startEditing && sw ? cloneSwitch(sw) : undefined)
    // Only when the opened switch changes, not when the config reloads under an edit in progress
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [uuid, startEditing])

  React.useEffect(() => {
    if (!uuid) return

    let cancelled = false
    setVersion(undefined)
    api
      .getSwitchMetadata(uuid)
      .then(md => { if (!cancelled) setVersion({ state: "known", value: md.version }) })
      .catch(err => {
        if (cancelled) return
        if (err?.code === 404) {
          setVersion({ state: "none" })
        } else {
          console.error(err)
          setVersion({ state: "unknown" })
        }
      })

    return () => { cancelled = true }
  }, [api, uuid])

  // Keep the last switch around while the dialog animates closed
  const lastSwitch = React.useRef<SwitchV2 | undefined>(undefined)
  if (saved) lastSwitch.current = saved
  const sw = saved ?? lastSwitch.current

  const startEdit = () => { if (sw) setDraft(cloneSwitch(sw)) }
  const cancel = () => setDraft(undefined)

  const save = async () => {
    if (!config || !draft) return

    setSaving(true)
    try {
      await saveConfig({ ...config, switchesV2: { ...config.switchesV2, [draft.uuid]: draft } })
      setDraft(undefined)
    } catch (err) {
      console.error(err)
      snackbar.show(`Failed to save: ${String(err)}`, "error")
    } finally {
      setSaving(false)
    }
  }

  // The editor works on a config containing just the draft; its updates land in the draft
  // instead of being saved
  const draftConfig: Config | undefined = config && draft
    ? { ...config, switchesV2: { ...config.switchesV2, [draft.uuid]: draft } }
    : undefined

  const areaName = sw?.areaId ? areas?.find(a => a.areaId === sw.areaId)?.name : undefined
  const configured = Object.values(sw?.buttons ?? {}).filter(command => command?.cmd).length

  const versionText = !version
    ? "Loading…"
    : version.state === "known"
      ? version.value
      : version.state === "none" ? "Not reported yet" : "Unknown"

  return (
    <Dialog.Root open={!!uuid} onOpenChange={open => { if (!open && !saving) onClose() }}>
      <Dialog.Content
        maxWidth={editing ? "900px" : "440px"}
        aria-describedby={undefined}
        // Don't throw away edits with a stray click outside; Esc, Cancel and Save still work
        onInteractOutside={event => { if (editing) event.preventDefault() }}
        onEscapeKeyDown={event => {
          if (editing) {
            event.preventDefault()
            if (!saving) cancel()
          }
        }}
      >
        <Dialog.Title>{(editing ? draft?.name : sw?.name) || "Switch"}</Dialog.Title>

        {sw && !editing && (
          <>
            <div>
              <MetaRow label="Name">{sw.name}</MetaRow>
              <MetaRow label="Area">{areaName ?? (sw.areaId ? "Unknown area" : "No area")}</MetaRow>
              <MetaRow label="Device id">{sw.uuid}</MetaRow>
              <MetaRow label="Layout">{sw.layoutVersion}</MetaRow>
              <MetaRow label="Software version">{versionText}</MetaRow>
              <MetaRow label="Buttons configured">{configured}</MetaRow>
            </div>
            <Flex gap="3" mt="4" justify="end">
              <Button variant="soft" color="gray" onClick={onClose}>Close</Button>
              <Button onClick={startEdit}>Edit</Button>
            </Flex>
          </>
        )}

        {draft && draftConfig && (
          <>
            <div style={{ maxHeight: "70vh", overflowY: "auto", marginTop: "var(--space-3)" }}>
              <LayoutEditor
                api={api}
                areas={areas}
                config={draftConfig}
                currentUuid={draft.uuid}
                onUpdate={async latest => {
                  const next = latest.switchesV2[draft.uuid]
                  if (next) setDraft(cloneSwitch(next))
                }}
              />
            </div>
            <Flex gap="3" mt="4" justify="end">
              <Button variant="soft" color="gray" disabled={saving} onClick={cancel}>Cancel</Button>
              <Button loading={saving} onClick={save}>Save</Button>
            </Flex>
          </>
        )}
      </Dialog.Content>
    </Dialog.Root>
  )
}

export default SwitchModal
