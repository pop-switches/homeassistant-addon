import React from "react"
import Button from "@mui/material/Button"
import Dialog from "@mui/material/Dialog"
import DialogActions from "@mui/material/DialogActions"
import DialogContent from "@mui/material/DialogContent"
import DialogTitle from "@mui/material/DialogTitle"
import FormControl from "@mui/material/FormControl"
import FormHelperText from "@mui/material/FormHelperText"
import InputLabel from "@mui/material/InputLabel"
import MenuItem from "@mui/material/MenuItem"
import Select from "@mui/material/Select"
import Stack from "@mui/material/Stack"
import TextField from "@mui/material/TextField"
import { z } from "zod"

import type { Config } from "../../api"
import { LayoutDescriptions, LayoutNames } from "../../api/convenience"
import { normalizeUuid } from "../../lib/switches-v2"
import { useSnackbar } from "../snackbar"

const schema = z.object({
  name: z.string()
    .min(1, "Switch name is required")
    .max(50, "Name must be 50 characters or less"),
  uuid: z.string()
    .min(1, "Device id is required")
    .regex(/^[0-9A-F]+$/, "Device id must be hexadecimal, e.g. E6614103E7A5A437"),
  layout: z.string().min(1, "Choose a layout"),
})

type Field = "name" | "uuid" | "layout"

export type NewSwitchModalProps = {
  show?: boolean
  onHide?: () => void
  switches: Config["switchesV2"]
  onConfirm: (input: { uuid: string, name: string, layoutVersion: string }) => Promise<void>
}

// Adds a switch: a device (by its id) running one layout
const NewSwitchModal: React.FC<NewSwitchModalProps> = ({ show, onHide, switches, onConfirm }) => {
  const snackbar = useSnackbar()
  const [name, setName] = React.useState("")
  const [uuid, setUuid] = React.useState("")
  const [layout, setLayout] = React.useState("")
  const [errors, setErrors] = React.useState<Partial<Record<Field, string>>>({})
  const [submitting, setSubmitting] = React.useState(false)

  // Start from a clean form each time the dialog opens
  React.useEffect(() => {
    if (show) {
      setName("")
      setUuid("")
      setLayout("")
      setErrors({})
    }
  }, [show])

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault()

    const parsed = schema.safeParse({ name: name.trim(), uuid: normalizeUuid(uuid), layout })
    if (!parsed.success) {
      const next: typeof errors = {}
      for (const issue of parsed.error.issues) next[issue.path[0] as Field] ??= issue.message
      setErrors(next)
      return
    }

    const existing = Object.values(switches)
    const taken: typeof errors = {}
    if (existing.some(sw => sw.uuid === parsed.data.uuid)) {
      taken.uuid = "A switch with this device id already exists"
    }
    if (existing.some(sw => sw.name.toLowerCase() === parsed.data.name.toLowerCase())) {
      taken.name = "A switch with this name already exists"
    }
    if (Object.keys(taken).length > 0) {
      setErrors(taken)
      return
    }

    setErrors({})
    setSubmitting(true)
    try {
      await onConfirm({ uuid: parsed.data.uuid, name: parsed.data.name, layoutVersion: parsed.data.layout })
      onHide?.()
    } catch (err) {
      snackbar.show(`Failed to add switch: ${String(err)}`, "error")
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={!!show} onClose={() => onHide?.()} maxWidth="xs" fullWidth>
      <form onSubmit={handleSubmit} noValidate>
        <DialogTitle>Add switch</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <TextField
              id="new-switch-name"
              label="Name"
              autoFocus
              placeholder="Living room"
              value={name}
              error={!!errors.name}
              helperText={errors.name}
              onChange={event => setName(event.target.value)}
            />
            <TextField
              id="new-switch-uuid"
              label="Device id"
              placeholder="E6614103E7A5A437"
              value={uuid}
              error={!!errors.uuid}
              helperText={errors.uuid ?? "The id the switch sends with every button press"}
              onChange={event => setUuid(event.target.value)}
            />
            <FormControl error={!!errors.layout}>
              <InputLabel id="new-switch-layout-label">Layout</InputLabel>
              <Select
                labelId="new-switch-layout-label"
                label="Layout"
                value={layout}
                onChange={event => setLayout(event.target.value)}
              >
                {LayoutNames.map(key => (
                  <MenuItem key={key} value={key}>
                    {key}{LayoutDescriptions[key] ? ` – ${LayoutDescriptions[key]}` : ""}
                  </MenuItem>
                ))}
              </Select>
              {errors.layout && <FormHelperText>{errors.layout}</FormHelperText>}
            </FormControl>
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button type="button" color="inherit" onClick={() => onHide?.()}>Cancel</Button>
          <Button type="submit" variant="contained" loading={submitting}>Save</Button>
        </DialogActions>
      </form>
    </Dialog>
  )
}

export default NewSwitchModal
