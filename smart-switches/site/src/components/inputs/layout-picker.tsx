import * as React from "react"
import { Switch } from "../../api"
import { LayoutInstance } from "../../api/models/LayoutInstance"
import { Button, DropdownMenu, Flex, Text } from "@radix-ui/themes"
import { LayoutNames, LayoutDescriptions } from "../../api/convenience"

export type LayoutPickerProps = {
    switch?: Switch,
    onPick: (key: string, layout: LayoutInstance) => Promise<void>
}

const LayoutPicker: React.FC<LayoutPickerProps> = (props) => {
    const sw = props.switch ?? { layouts: {} }

    const pickLayout = (layout: string) => {
        console.log(layout)

        if (!layout) {
            return
        }

        const newLayout: LayoutInstance = {
            version: layout,
            buttons: {},
            flipped: false,
        }

        props.onPick(layout, newLayout)
    }

    return (
        <DropdownMenu.Root>
            <DropdownMenu.Trigger>
                <Button variant="outline">Add layout</Button>
            </DropdownMenu.Trigger>
            <DropdownMenu.Content>
                {LayoutNames.map(layout => (
                    <DropdownMenu.Item
                        key={layout}
                        disabled={!!sw.layouts[layout]}
                        onSelect={() => pickLayout(layout)}
                        style={{ height: 'auto', paddingTop: 6, paddingBottom: 6 }}
                    >
                        <Flex direction="column" gap="1" style={{ maxWidth: 200, whiteSpace: 'normal' }}>
                            <Text size="2" weight="bold">{layout}</Text>
                            <Text size="2">{LayoutDescriptions[layout] || "No description"}</Text>
                        </Flex>
                    </DropdownMenu.Item>
                ))}
            </DropdownMenu.Content>
        </DropdownMenu.Root>
    )
}

export default LayoutPicker
