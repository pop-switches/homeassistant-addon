import * as React from "react"
import ListItemIcon from "@mui/material/ListItemIcon"
import MenuItem from "@mui/material/MenuItem"
import Select from "@mui/material/Select"
import WarningAmberIcon from "@mui/icons-material/WarningAmber"

import { Area } from "../../api"

export type AreaPickerProps = {
  // Areas from Home Assistant, or undefined while they are still loading (or failed to load)
  areas?: Area[]
  value?: string
  // For use inside a FormControl with an InputLabel
  label?: string
  labelId?: string
  onChange: (areaId: string | undefined) => Promise<void> | void
}

// "No area" gets a sentinel so it can be a regular menu item (and the Select's value is never empty)
const NONE = "__none__"

// Dropdown for assigning a switch to a Home Assistant area. If the current value isn't in `areas`
// it is shown (with a warning) alongside the real areas; once another area is chosen the saved
// value changes and the stale entry disappears from the list.
const AreaPicker: React.FC<AreaPickerProps> = ({ areas, value, label, labelId, onChange }) => {
  const missing = !!value && areas !== undefined && !areas.some(a => a.areaId === value)

  return (
    <Select
      size="small"
      label={label}
      labelId={labelId}
      value={value || NONE}
      disabled={areas === undefined && !value}
      onChange={event => onChange(event.target.value === NONE ? undefined : event.target.value)}
      inputProps={{ "aria-label": "Area" }}
      sx={{ minWidth: 180 }}
    >
      <MenuItem value={NONE}>No area</MenuItem>
      {missing && (
        <MenuItem value={value}>
          <ListItemIcon sx={{ minWidth: 28 }}>
            <WarningAmberIcon fontSize="small" color="warning" titleAccess="Area no longer exists" />
          </ListItemIcon>
          {value}
        </MenuItem>
      )}
      {(areas ?? []).map(area => (
        <MenuItem key={area.areaId} value={area.areaId}>{area.name}</MenuItem>
      ))}
    </Select>
  )
}

export default AreaPicker
