import * as React from "react"
import Box from "@mui/material/Box"
import Button from "@mui/material/Button"
import FormControl from "@mui/material/FormControl"
import InputLabel from "@mui/material/InputLabel"
import TextField from "@mui/material/TextField"

import type { Area, Config, SwitchV2 } from "../../api"
import LayoutEditor from "../editors/layout"
import AreaPicker from "../inputs/area-picker"
import { useConfig } from "../config-context"
import { useSnackbar } from "../snackbar"
import HaDialog from "./ha-dialog"

export type SwitchModalProps = {
  // The switch to show; the modal is closed when this is undefined
  uuid?: string
  // Open on the button editor instead of the details (e.g. right after adding a switch)
  startOnButtons?: boolean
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

// Shows a switch with editable name and area, read-only device details, and a button that
// opens the button editor. Edits are held in a draft and only sent to the server on Save.
const SwitchModal: React.FC<SwitchModalProps> = ({ uuid, startOnButtons, areas, onClose }) => {
  const { api, config, saveConfig } = useConfig()
  const snackbar = useSnackbar()

  const saved = uuid ? config?.switchesV2[uuid] : undefined

  const [draft, setDraft] = React.useState<SwitchV2 | undefined>(undefined)
  const [view, setView] = React.useState<"details" | "buttons">("details")
  const [saving, setSaving] = React.useState(false)
  const [version, setVersion] = React.useState<Version>(undefined)

  // Each time a switch is opened, start a fresh draft on the details view (or the button
  // editor when asked to)
  React.useEffect(() => {
    setSaving(false)
    const sw = uuid ? config?.switchesV2[uuid] : undefined
    setDraft(sw ? cloneSwitch(sw) : undefined)
    setView(startOnButtons ? "buttons" : "details")
    // Only when the opened switch changes, not when the config reloads under an edit in progress
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [uuid, startOnButtons])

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

  // Keep the last draft around while the dialog animates closed
  const lastDraft = React.useRef<SwitchV2 | undefined>(undefined)
  if (draft) lastDraft.current = draft
  const sw = draft ?? lastDraft.current

  const trimmedName = sw?.name.trim() ?? ""
  const dirty = !!saved && !!draft && JSON.stringify(saved) !== JSON.stringify(draft)
  const canSave = dirty && trimmedName !== ""

  const save = async () => {
    if (!config || !draft || !canSave) return

    setSaving(true)
    try {
      await saveConfig({ ...config, switchesV2: { ...config.switchesV2, [draft.uuid]: { ...draft, name: trimmedName } } })
      onClose()
    } catch (err) {
      console.error(err)
      snackbar.show(`Failed to save: ${String(err)}`, "error")
    } finally {
      setSaving(false)
    }
  }

  // The button editor works on a config containing just the draft; its updates land in the
  // draft instead of being saved
  const draftConfig: Config | undefined = config && draft
    ? { ...config, switchesV2: { ...config.switchesV2, [draft.uuid]: draft } }
    : undefined

  const areaName = sw?.areaId ? areas?.find(a => a.areaId === sw.areaId)?.name : undefined
  const editingButtons = view === "buttons"

  const versionText = !version
    ? "Loading…"
    : version.state === "known"
      ? version.value
      : version.state === "none" ? "Not reported yet" : "Unknown"

  return (
    <HaDialog
      open={!!uuid}
      width={editingButtons ? 720 : 440}
      titleId="switch-modal-title"
      title={(saved?.name ?? sw?.name) || "Switch"}
      supertitle={editingButtons ? "Edit buttons" : "Switch"}
      headerIcon={editingButtons ? "back" : "close"}
      busy={saving}
      onClose={editingButtons ? () => setView("details") : onClose}
      // Don't throw away edits with a stray click outside; Escape, the header button and Save still work
      onDismiss={reason => {
        if (!dirty) onClose()
        else if (reason === "escapeKeyDown") onClose()
      }}
      actions={
        <Button variant="contained" loading={saving} disabled={!canSave} onClick={save}>Save</Button>
      }
    >
      {sw && !editingButtons && (
        <Box sx={{ display: "flex", flexDirection: "column", gap: 2, pt: 1 }}>
          <TextField
            label="Name"
            variant="filled"
            value={sw.name}
            error={sw.name.trim() === ""}
            slotProps={{ htmlInput: { maxLength: 50 } }}
            onChange={event => setDraft({ ...sw, name: event.target.value })}
          />
          <FormControl variant="filled">
            <InputLabel id="switch-area-label">Area</InputLabel>
            <AreaPicker
              labelId="switch-area-label"
              areas={areas}
              value={sw.areaId}
              onChange={areaId => setDraft({ ...sw, areaId })}
            />
          </FormControl>
          <TextField
            label="Device ID"
            variant="filled"
            value={sw.uuid}
            disabled
          />
          <TextField
            label="Software version"
            variant="filled"
            value={versionText}
            disabled
          />
          <Button onClick={() => setView("buttons")}>Edit buttons</Button>
        </Box>
      )}

      {draft && draftConfig && editingButtons && (
        <LayoutEditor
          api={api}
          config={draftConfig}
          currentUuid={draft.uuid}
          onUpdate={async latest => {
            const next = latest.switchesV2[draft.uuid]
            if (next) setDraft(cloneSwitch(next))
          }}
        />
      )}
    </HaDialog>
  )
}

export default SwitchModal
