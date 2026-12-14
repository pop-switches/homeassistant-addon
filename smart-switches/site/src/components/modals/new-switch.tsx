import React from "react"
import { Button, Dialog, Flex, Select, Text, TextField } from "@radix-ui/themes"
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
    <Dialog.Root open={!!show} onOpenChange={open => { if (!open) onHide?.() }}>
      <Dialog.Content maxWidth="400px">
        <form onSubmit={handleSubmit} noValidate>
          <Dialog.Title>Add switch</Dialog.Title>
          <Flex direction="column" gap="3">
            <Flex direction="column" gap="1">
              <Text as="label" size="2" weight="medium" htmlFor="new-switch-name">Name</Text>
              <TextField.Root
                id="new-switch-name"
                autoFocus
                placeholder="Living room"
                value={name}
                color={errors.name ? "red" : undefined}
                aria-invalid={!!errors.name}
                onChange={event => setName(event.target.value)}
              />
              {errors.name && <Text size="1" color="red">{errors.name}</Text>}
            </Flex>
            <Flex direction="column" gap="1">
              <Text as="label" size="2" weight="medium" htmlFor="new-switch-uuid">Device id</Text>
              <TextField.Root
                id="new-switch-uuid"
                placeholder="E6614103E7A5A437"
                value={uuid}
                color={errors.uuid ? "red" : undefined}
                aria-invalid={!!errors.uuid}
                onChange={event => setUuid(event.target.value)}
              />
              {errors.uuid
                ? <Text size="1" color="red">{errors.uuid}</Text>
                : <Text size="1" color="gray">The id the switch sends with every button press</Text>}
            </Flex>
            <Flex direction="column" gap="1">
              <Text as="label" size="2" weight="medium" id="new-switch-layout-label">Layout</Text>
              <Select.Root value={layout} onValueChange={setLayout}>
                <Select.Trigger
                  placeholder="Choose a layout"
                  aria-labelledby="new-switch-layout-label"
                  color={errors.layout ? "red" : undefined}
                />
                <Select.Content>
                  {LayoutNames.map(key => (
                    <Select.Item key={key} value={key}>
                      {key}{LayoutDescriptions[key] ? ` – ${LayoutDescriptions[key]}` : ""}
                    </Select.Item>
                  ))}
                </Select.Content>
              </Select.Root>
              {errors.layout && <Text size="1" color="red">{errors.layout}</Text>}
            </Flex>
          </Flex>
          <Flex gap="3" mt="4" justify="end">
            <Dialog.Close>
              <Button type="button" variant="soft" color="gray">Cancel</Button>
            </Dialog.Close>
            <Button type="submit" loading={submitting}>Save</Button>
          </Flex>
        </form>
      </Dialog.Content>
    </Dialog.Root>
  )
}

export default NewSwitchModal
