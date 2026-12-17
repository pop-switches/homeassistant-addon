import * as React from "react"
import Autocomplete, { createFilterOptions } from "@mui/material/Autocomplete"
import TextField from "@mui/material/TextField"
import Typography from "@mui/material/Typography"
import { ListExecutablesResponseBody, Executable, DefaultApi } from "../../api"
import { monospace } from "../../styles"

export type ExecuablePickerProps = {
    api: DefaultApi,
    value?: string
    onPick?: (executable: Executable | undefined) => Promise<void>
}

type Executables = ListExecutablesResponseBody['executables']

const ExecutablePicker: React.FC<ExecuablePickerProps> = (props) => {
    const [executables, setExecutables] = React.useState<Executables | undefined>(undefined)

    React.useEffect(() => {
        let cancelled = false

        props.api
            .listExecutables()
            .then(response => { if (!cancelled) setExecutables(response.executables) })
            .catch(err => console.error(err))

        return () => { cancelled = true }
    }, [props.api])

    const ids = Object.keys(executables ?? {})
    const labelFor = (entityId: string) => (executables ?? {})[entityId]?.friendlyName ?? entityId

    const selected = props.value && ids.includes(props.value) ? props.value : null

    // Search both the friendly name and the entity id
    const filterOptions = React.useMemo(() => createFilterOptions<string>({
        stringify: entityId => `${labelFor(entityId)} ${entityId}`,
    // eslint-disable-next-line react-hooks/exhaustive-deps
    }), [executables])

    return (
        <Autocomplete
            fullWidth
            size="small"
            sx={{ flex: '1 1 220px', minWidth: 0 }}
            options={ids}
            value={selected}
            loading={executables === undefined}
            filterOptions={filterOptions}
            getOptionLabel={labelFor}
            isOptionEqualToValue={(option, value) => option === value}
            // Clearing the field (or picking "none") removes the button's command
            onChange={(_, entityId) => {
                console.log('executable picker changed to:', entityId)

                if (props.onPick && executables) {
                    props.onPick(entityId ? executables[entityId] : undefined)
                }
            }}
            renderOption={({ key, ...optionProps }, entityId) => (
                <li key={key} {...optionProps}>
                    <div style={{ minWidth: 0 }}>
                        <Typography variant="caption" color="text.secondary" component="div" noWrap sx={{ ...monospace, fontStyle: 'italic' }}>
                            {entityId}
                        </Typography>
                        <Typography variant="body2" noWrap sx={{ fontWeight: entityId === selected ? 'bold' : undefined }}>
                            {labelFor(entityId)}
                        </Typography>
                    </div>
                </li>
            )}
            renderInput={params => (
                <TextField
                    {...params}
                    variant="filled"
                    hiddenLabel
                    placeholder="none"
                    slotProps={{ ...params.slotProps, htmlInput: { ...params.slotProps?.htmlInput, 'aria-label': 'Command' } }}
                />
            )}
        />
    )
}

export default ExecutablePicker
