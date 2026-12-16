import * as React from "react"
import { ListExecutablesResponseBody, Executable, DefaultApi } from "../../api"
import { Button, Flex, Popover, Text, TextField } from "@radix-ui/themes"
import { ChevronDownIcon } from "@radix-ui/react-icons"
import { monospace } from "../../styles"
import useForceRefresh from "../../hooks/useForceRefresh"

export type ExecuablePickerProps = {
    api: DefaultApi,
    value?: string
    onPick?: (executable: Executable | undefined) => Promise<void>
}

const ExecutablePicker: React.FC<ExecuablePickerProps> = (props) => {
    let [executables, setExecutables] = React.useState<ListExecutablesResponseBody['executables'] | undefined>(undefined)
    let [fetchingExecutables, setFetchingExecutables] = React.useState(false)
    let forceRefresh = useForceRefresh()

    const [open, setOpen] = React.useState(false)
    const [query, setQuery] = React.useState("")
    const [highlighted, setHighlighted] = React.useState(0)
    const listRef = React.useRef<HTMLDivElement>(null)

    React.useEffect(() => {
        if (fetchingExecutables) {
            return () => {}
        }

        setFetchingExecutables(true)

        props.api
            .listExecutables()
            .then(response => {
                setExecutables(response.executables)
                forceRefresh()
            })

        return () => {
        }
    }, [fetchingExecutables, setFetchingExecutables, executables, setExecutables])

    const ids = Object.keys(executables ?? {})
    const labelFor = (entityId: string) => (executables ?? {})[entityId]?.friendlyName ?? entityId

    const selected = props.value && ids.includes(props.value) ? props.value : null

    const lowered = query.toLowerCase()
    const filtered = ids.filter(entityId => (
        entityId.toLowerCase().includes(lowered) ||
        ((executables ?? {})[entityId]?.friendlyName ?? '').toLowerCase().includes(lowered)
    ))

    const pick = (entityId: string | null) => {
        console.log('executable picker changed to:', entityId)

        setOpen(false)

        if (props.onPick && executables) {
            props.onPick(entityId ? executables[entityId] : undefined)
        }
    }

    const onOpenChange = (next: boolean) => {
        setOpen(next)

        if (next) {
            setQuery("")
            setHighlighted(0)
        }
    }

    // Keep the highlighted option visible while navigating with the keyboard
    React.useEffect(() => {
        listRef.current
            ?.querySelector<HTMLElement>(`[data-index="${highlighted}"]`)
            ?.scrollIntoView({ block: 'nearest' })
    }, [highlighted])

    const onKeyDown = (event: React.KeyboardEvent) => {
        if (event.key === 'ArrowDown') {
            event.preventDefault()
            setHighlighted(index => Math.min(index + 1, filtered.length - 1))
        } else if (event.key === 'ArrowUp') {
            event.preventDefault()
            setHighlighted(index => Math.max(index - 1, 0))
        } else if (event.key === 'Enter') {
            event.preventDefault()

            if (filtered[highlighted]) {
                pick(filtered[highlighted])
            }
        }
    }

    return (
        <Popover.Root open={open} onOpenChange={onOpenChange}>
            <Popover.Trigger>
                <Button
                    variant="outline"
                    color="gray"
                    style={{ flex: '1 1 220px', minWidth: 0, justifyContent: 'space-between', fontWeight: 'normal' }}
                >
                    <Text truncate color={selected ? undefined : 'gray'}>
                        {selected ? labelFor(selected) : 'none'}
                    </Text>
                    <ChevronDownIcon />
                </Button>
            </Popover.Trigger>
            <Popover.Content size="1" align="start" style={{ width: 300, padding: 8 }}>
                <Flex direction="column" gap="2">
                    <TextField.Root
                        autoFocus
                        placeholder="Search…"
                        value={query}
                        onChange={event => {
                            setQuery(event.target.value)
                            setHighlighted(0)
                        }}
                        onKeyDown={onKeyDown}
                        role="combobox"
                        aria-expanded
                        aria-controls="executable-options"
                    />
                    <div
                        id="executable-options"
                        role="listbox"
                        ref={listRef}
                        style={{ maxHeight: 280, overflowY: 'auto' }}
                    >
                        {selected && (
                            <Button
                                variant="ghost"
                                color="gray"
                                size="1"
                                onClick={() => pick(null)}
                                style={{ margin: '0 0 4px' }}
                            >
                                Clear selection
                            </Button>
                        )}
                        {filtered.length === 0 && (
                            <Text size="2" color="gray" as="div" style={{ padding: 8 }}>No matches</Text>
                        )}
                        {filtered.map((entityId, index) => (
                            <div
                                key={entityId}
                                role="option"
                                data-index={index}
                                aria-selected={entityId === selected}
                                onClick={() => pick(entityId)}
                                onMouseMove={() => setHighlighted(index)}
                                style={{
                                    padding: '6px 8px',
                                    borderRadius: 'var(--radius-2)',
                                    cursor: 'pointer',
                                    background: index === highlighted ? 'var(--accent-a4)' : 'transparent',
                                    fontWeight: entityId === selected ? 'bold' : undefined,
                                }}
                            >
                                <Flex direction="column">
                                    <Text size="1" color="gray" style={{ ...monospace, fontStyle: 'italic' }}>
                                        {entityId}
                                    </Text>
                                    <Text size="2">
                                        {(executables ?? {})[entityId]?.friendlyName}
                                    </Text>
                                </Flex>
                            </div>
                        ))}
                    </div>
                </Flex>
            </Popover.Content>
        </Popover.Root>
    )
}

export default ExecutablePicker
