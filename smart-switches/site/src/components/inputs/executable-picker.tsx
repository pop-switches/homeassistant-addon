import * as React from "react"
import { ListExecutablesResponseBody, Executable, DefaultApi } from "../../api"
import Button from "@mui/material/Button"
import Popover from "@mui/material/Popover"
import Stack from "@mui/material/Stack"
import TextField from "@mui/material/TextField"
import Typography from "@mui/material/Typography"
import ExpandMoreIcon from "@mui/icons-material/ExpandMore"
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

    const [anchor, setAnchor] = React.useState<HTMLElement | null>(null)
    const open = anchor !== null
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

        setAnchor(null)

        if (props.onPick && executables) {
            props.onPick(entityId ? executables[entityId] : undefined)
        }
    }

    const openPicker = (target: HTMLElement) => {
        setAnchor(target)
        setQuery("")
        setHighlighted(0)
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
        <>
            <Button
                variant="outlined"
                color="inherit"
                onClick={event => openPicker(event.currentTarget)}
                endIcon={<ExpandMoreIcon />}
                sx={{
                    flex: '1 1 220px',
                    minWidth: 0,
                    justifyContent: 'space-between',
                    fontWeight: 'normal',
                    borderColor: 'divider',
                    '& .MuiButton-endIcon': { flexShrink: 0 },
                }}
            >
                <Typography noWrap component="span" color={selected ? undefined : 'text.secondary'} sx={{ font: 'inherit' }}>
                    {selected ? labelFor(selected) : 'none'}
                </Typography>
            </Button>
            <Popover
                open={open}
                anchorEl={anchor}
                onClose={() => setAnchor(null)}
                anchorOrigin={{ vertical: 'bottom', horizontal: 'left' }}
                slotProps={{ paper: { sx: { width: 300, p: 1 } } }}
            >
                <Stack spacing={1}>
                    <TextField
                        autoFocus
                        size="small"
                        placeholder="Search…"
                        value={query}
                        onChange={event => {
                            setQuery(event.target.value)
                            setHighlighted(0)
                        }}
                        onKeyDown={onKeyDown}
                        slotProps={{
                            htmlInput: {
                                role: 'combobox',
                                'aria-expanded': true,
                                'aria-controls': 'executable-options',
                                'aria-label': 'Search',
                            },
                        }}
                    />
                    <div
                        id="executable-options"
                        role="listbox"
                        ref={listRef}
                        style={{ maxHeight: 280, overflowY: 'auto' }}
                    >
                        {selected && (
                            <Button
                                size="small"
                                color="inherit"
                                onClick={() => pick(null)}
                                sx={{ mb: 0.5 }}
                            >
                                Clear selection
                            </Button>
                        )}
                        {filtered.length === 0 && (
                            <Typography variant="body2" color="text.secondary" sx={{ p: 1 }}>No matches</Typography>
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
                                    borderRadius: 'var(--mui-shape-borderRadius)',
                                    cursor: 'pointer',
                                    background: index === highlighted ? 'var(--mui-palette-action-selected)' : 'transparent',
                                    fontWeight: entityId === selected ? 'bold' : undefined,
                                }}
                            >
                                <Typography variant="caption" color="text.secondary" component="div" sx={{ ...monospace, fontStyle: 'italic' }}>
                                    {entityId}
                                </Typography>
                                <Typography variant="body2" sx={{ fontWeight: 'inherit' }}>
                                    {(executables ?? {})[entityId]?.friendlyName}
                                </Typography>
                            </div>
                        ))}
                    </div>
                </Stack>
            </Popover>
        </>
    )
}

export default ExecutablePicker
