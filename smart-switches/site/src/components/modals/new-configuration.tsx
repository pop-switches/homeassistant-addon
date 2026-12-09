import React from "react"
import { Button, Dialog, Flex, Select, Text, TextField } from "@radix-ui/themes"
import { z } from "zod"

import type { Config } from "../../api"
import { LayoutDescriptions, LayoutNames } from "../../lib/convenience"
import { useSnackbar } from "../snackbar"

const schema = z.object({
  name: z.string()
    .min(1, "Switch name is required")
    .max(50, "Name must be 50 characters or less"),
  layout: z.string().min(1, "Choose a layout"),
})

export type NewConfigurationModalProps = {
  show?: boolean
  onHide?: () => void
  switches: Config["switches"]
  onConfirm: (switchName: string, layout: string) => Promise<void>
}

// Creates a configuration: a layout on a new or existing switch
const NewConfigurationModal: React.FC<NewConfigurationModalProps> = ({ show, onHide, switches, onConfirm }) => {
  const snackbar = useSnackbar()
  const [name, setName] = React.useState("")
  const [layout, setLayout] = React.useState("")
  const [errors, setErrors] = React.useState<{ name?: string, layout?: string }>({})
  const [submitting, setSubmitting] = React.useState(false)

  // Start from a clean form each time the dialog opens
  React.useEffect(() => {
    if (show) {
      setName("")
      setLayout("")
      setErrors({})
    }
  }, [show])

  const taken = (key: string) => !!switches[name.trim() || name]?.layouts[key]

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault()

    const parsed = schema.safeParse({ name: name.trim(), layout })
    if (!parsed.success) {
      const next: typeof errors = {}
      for (const issue of parsed.error.issues) next[issue.path[0] as "name" | "layout"] ??= issue.message
      setErrors(next)
      return
    }
    if (taken(parsed.data.layout)) {
      setErrors({ layout: `${parsed.data.name} already has this layout` })
      return
    }

    setErrors({})
    setSubmitting(true)
    try {
      await onConfirm(parsed.data.name, parsed.data.layout)
      onHide?.()
    } catch (err) {
      snackbar.show(`Failed to add configuration: ${String(err)}`, "error")
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog.Root open={!!show} onOpenChange={open => { if (!open) onHide?.() }}>
      <Dialog.Content maxWidth="400px">
        <form onSubmit={handleSubmit} noValidate>
          <Dialog.Title>Add configuration</Dialog.Title>
          <Flex direction="column" gap="3">
            <Flex direction="column" gap="1">
              <Text as="label" size="2" weight="medium" htmlFor="new-config-switch">Switch</Text>
              <TextField.Root
                id="new-config-switch"
                autoFocus
                list="new-config-switches"
                placeholder="New or existing switch name"
                value={name}
                color={errors.name ? "red" : undefined}
                aria-invalid={!!errors.name}
                onChange={event => setName(event.target.value)}
              />
              <datalist id="new-config-switches">
                {Object.keys(switches).map(s => <option key={s} value={s} />)}
              </datalist>
              {errors.name && <Text size="1" color="red">{errors.name}</Text>}
            </Flex>
            <Flex direction="column" gap="1">
              <Text as="label" size="2" weight="medium" id="new-config-layout-label">Layout</Text>
              <Select.Root value={layout} onValueChange={setLayout}>
                <Select.Trigger
                  placeholder="Choose a layout"
                  aria-labelledby="new-config-layout-label"
                  color={errors.layout ? "red" : undefined}
                />
                <Select.Content>
                  {LayoutNames.map(key => (
                    <Select.Item key={key} value={key} disabled={taken(key)}>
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

export default NewConfigurationModal
