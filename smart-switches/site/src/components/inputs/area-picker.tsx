import * as React from "react"
import { Flex, Select, Text } from "@radix-ui/themes"
import { ExclamationTriangleIcon } from "@radix-ui/react-icons"

import { Area } from "../../api"

export type AreaPickerProps = {
  // Areas from Home Assistant, or undefined while they are still loading (or failed to load)
  areas?: Area[]
  value?: string
  onChange: (areaId: string | undefined) => Promise<void> | void
}

// Radix Select doesn't allow empty item values, so "no area" gets a sentinel
const NONE = "__none__"

const Warning: React.FC = () => (
  <ExclamationTriangleIcon color="var(--amber-11)" aria-label="Area no longer exists" />
)

// Dropdown for assigning a switch to a Home Assistant area. If the current value isn't in `areas`
// it is shown (with a warning) alongside the real areas; once another area is chosen the saved
// value changes and the stale entry disappears from the list.
const AreaPicker: React.FC<AreaPickerProps> = ({ areas, value, onChange }) => {
  const missing = !!value && areas !== undefined && !areas.some(a => a.areaId === value)

  return (
    <Flex align="center" gap="2">
      <Text size="2" color="gray">Area</Text>
      <Select.Root
        size="2"
        value={value || NONE}
        disabled={areas === undefined && !value}
        onValueChange={next => onChange(next === NONE ? undefined : next)}
      >
        <Select.Trigger placeholder="No area" aria-label="Area" />
        <Select.Content>
          <Select.Item value={NONE}>No area</Select.Item>
          {missing && (
            <Select.Item value={value}>
              <Flex align="center" gap="2">
                <Warning />
                {value}
              </Flex>
            </Select.Item>
          )}
          {(areas ?? []).map(area => (
            <Select.Item key={area.areaId} value={area.areaId}>{area.name}</Select.Item>
          ))}
        </Select.Content>
      </Select.Root>
      {missing && <Warning />}
    </Flex>
  )
}

export default AreaPicker
