import * as React from "react"
import TextField from "@mui/material/TextField"

export type NameInputProps = {
  value: string
  // Called with the trimmed new name when the user commits a change (Enter or blur)
  onCommit: (name: string) => Promise<void> | void
}

// Text field for renaming a switch. Saves on Enter or blur rather than on every keystroke,
// because names must be unique and each save is a round trip to the server.
const NameInput: React.FC<NameInputProps> = ({ value, onCommit }) => {
  const [draft, setDraft] = React.useState(value)

  // Follow the saved name (e.g. after a save, or when switching to another switch)
  React.useEffect(() => setDraft(value), [value])

  const commit = () => {
    const next = draft.trim()

    // An empty name is not allowed; put the saved one back
    if (next === "") {
      setDraft(value)
      return
    }

    if (next !== value) void onCommit(next)
  }

  return (
    <TextField
      size="small"
      value={draft}
      slotProps={{ htmlInput: { "aria-label": "Name", maxLength: 50 } }}
      onChange={event => setDraft(event.target.value)}
      onBlur={commit}
      onKeyDown={event => {
        if (event.key === "Enter") event.currentTarget.blur()
        if (event.key === "Escape") setDraft(value)
      }}
    />
  )
}

export default NameInput
