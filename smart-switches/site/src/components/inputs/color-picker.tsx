import * as React from "react"
import { Popover } from "@radix-ui/themes"
import { RgbColorPicker } from "react-colorful"

export type Rgb = { r: number, g: number, b: number }

export type ColorPickerProps = {
  value: Rgb,
  onChange: (color: Rgb) => void,
  disabled?: boolean,
}

const ColorPicker: React.FC<ColorPickerProps> = props => {
  const [open, setOpen] = React.useState(false)
  const [draft, setDraft] = React.useState<Rgb>(props.value)

  const { r, g, b } = props.value

  // Keep the draft in sync with the stored value while the popover is closed
  React.useEffect(() => {
    if (!open) {
      setDraft({ r, g, b })
    }
  }, [r, g, b, open])

  const onOpenChange = (next: boolean) => {
    setOpen(next)

    // Persist once on close rather than on every drag event
    if (!next && (draft.r !== r || draft.g !== g || draft.b !== b)) {
      props.onChange(draft)
    }
  }

  return (
    <Popover.Root open={open} onOpenChange={onOpenChange}>
      <Popover.Trigger>
        <button
          type="button"
          aria-label="Pick color"
          disabled={props.disabled}
          style={{
            width: 32,
            height: 32,
            padding: 0,
            cursor: props.disabled ? 'not-allowed' : 'pointer',
            opacity: props.disabled ? 0.45 : 1,
            borderRadius: 'var(--radius-2)',
            border: '1px solid var(--gray-a7)',
            backgroundColor: `rgb(${r},${g},${b})`,
          }}
        />
      </Popover.Trigger>
      <Popover.Content size="1" align="start" style={{ width: 'auto' }}>
        <RgbColorPicker color={draft} onChange={setDraft} />
      </Popover.Content>
    </Popover.Root>
  )
}

export default ColorPicker
