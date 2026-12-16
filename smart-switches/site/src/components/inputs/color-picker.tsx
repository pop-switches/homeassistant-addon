import * as React from "react"
import Popover from "@mui/material/Popover"
import { RgbColorPicker } from "react-colorful"

export type Rgb = { r: number, g: number, b: number }

export type ColorPickerProps = {
  value: Rgb,
  onChange: (color: Rgb) => void,
  disabled?: boolean,
}

const ColorPicker: React.FC<ColorPickerProps> = props => {
  const [anchor, setAnchor] = React.useState<HTMLElement | null>(null)
  const open = anchor !== null
  const [draft, setDraft] = React.useState<Rgb>(props.value)

  const { r, g, b } = props.value

  // Keep the draft in sync with the stored value while the popover is closed
  React.useEffect(() => {
    if (!open) {
      setDraft({ r, g, b })
    }
  }, [r, g, b, open])

  const close = () => {
    setAnchor(null)

    // Persist once on close rather than on every drag event
    if (draft.r !== r || draft.g !== g || draft.b !== b) {
      props.onChange(draft)
    }
  }

  return (
    <>
      <button
        type="button"
        aria-label="Pick color"
        disabled={props.disabled}
        onClick={event => setAnchor(event.currentTarget)}
        style={{
          width: 32,
          height: 32,
          padding: 0,
          cursor: props.disabled ? 'not-allowed' : 'pointer',
          opacity: props.disabled ? 0.45 : 1,
          borderRadius: 'var(--mui-shape-borderRadius)',
          border: '1px solid var(--mui-palette-divider)',
          backgroundColor: `rgb(${r},${g},${b})`,
        }}
      />
      <Popover
        open={open}
        anchorEl={anchor}
        onClose={close}
        anchorOrigin={{ vertical: 'bottom', horizontal: 'left' }}
        slotProps={{ paper: { sx: { p: 1 } } }}
      >
        <RgbColorPicker color={draft} onChange={setDraft} />
      </Popover>
    </>
  )
}

export default ColorPicker
