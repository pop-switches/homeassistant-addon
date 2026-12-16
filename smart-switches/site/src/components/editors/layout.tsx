import React from 'react';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import Tab from '@mui/material/Tab';
import Tabs from '@mui/material/Tabs';
import Typography from '@mui/material/Typography';
import ColorPicker from '../inputs/color-picker';
import ButtonIcon from '../inputs/button-icon';
import ExecutablePicker from '../inputs/executable-picker';
import AreaPicker from '../inputs/area-picker';
import { DefaultApi, Config, Area } from '../../api';
import NameInput from './name-input';
import { ButtonsByLayout } from '../../api/convenience';
import SwitchLayout from '../switch/switch-layout';
import { getGeometry } from '../switch/geometry';
import { DEFAULT_COMMAND, ensureButton, rowDomId } from './layout-selection';


const styles: { [key: string]: React.CSSProperties } = {
  flexRow: {
    display: 'flex',
    flexDirection: 'row',
    flexGrow: 2,
    margin: 0,
    padding: 0,
  },
  caption: {
    paddingLeft: 12,
    paddingTop: 12,
  },
  editorRow: {
    display: 'flex',
    flexDirection: 'row',
    alignItems: 'center',
    padding: 12,
  },
}

export type LayoutEditorProps = {
    api: DefaultApi,
    areas?: Area[],
    config?: Config,
    currentUuid?: string,
    onUpdate: (latestConfig: Config) => Promise<void>,
}

const LayoutEditor: React.FC<LayoutEditorProps> = props => {
    // Hooks run before the early returns below
    const [selected, setSelected] = React.useState<string | undefined>(undefined)
    const [tab, setTab] = React.useState('basic')

    React.useEffect(() => {
      if (!selected) return
      document.getElementById(rowDomId(selected))?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
    }, [selected])

    if (!props.config || !props.currentUuid) {
        return <div style={styles.flexRow} />
    }

    const currentSwitch = props.config.switchesV2[props.currentUuid]

    if (currentSwitch == undefined) {
        return <div style={styles.flexRow} />
    }

    const layoutVersion = currentSwitch.layoutVersion

    // Saves the config with `next` in place of the current switch. Edits other than renaming
    // mutate currentSwitch in place; a rename passes a copy, so a rejected name (they must be
    // unique) is never left in the shared config.
    const onUpdate = async (next: typeof currentSwitch = currentSwitch) => {
      return props.onUpdate({
        ...props.config,
        switchesV2: {
          ...(props.config?.switchesV2 ?? {}),
          [next.uuid]: next,
        }
      })
    }

    const buttonsOfLayout = ButtonsByLayout[layoutVersion] ?? []

    const canFlip = buttonsOfLayout.includes('flipped');

    const basicButtons = buttonsOfLayout
      .filter(button => button != 'flipped')
      .sort((a, b): number => {
        // Handle the equal condition right away
        if (a == b) {
          return 0
        }

        let intA = parseInt(a)
        let aIsInt = !Number.isNaN(intA)

        let intB = parseInt(b)
        let bIsInt = !Number.isNaN(intB)

        // Remember, at this point elements will not be equal
        if (bIsInt && aIsInt) {
          return intA < intB ? -1 : 1
        } else if (aIsInt) {
          return 1
        } else if (bIsInt) {
          return -1
        } else {
          return a < b ? -1 : 1
        }
      })

    // Buttons with no command are "none": they aren't stored, so selecting one saves nothing
    const configuredButtons = Object.fromEntries(
      Object.entries(currentSwitch.buttons).filter(([, command]) => command?.cmd),
    )

    const row = (key: string, title: React.ReactNode, accessory: React.ReactNode, fill = false) => (
      <div
        key={key}
        id={rowDomId(key)}
        style={key === selected
          ? { ...styles.editorRow, background: 'color-mix(in srgb, var(--mui-palette-primary-main) 12%, transparent)', borderRadius: 'var(--mui-shape-borderRadius)' }
          : styles.editorRow}
      >
        {fill ? <div style={{ flexShrink: 0, minWidth: 64 }}>{title}</div> : title}
        {fill ? null : <div style={{ display: 'flex', height: 0, flexGrow: 2, }} />}
        {accessory}
      </div>
    )

    // Every button has a row; one that isn't configured yet shows "none" and is only stored once it has a command
    const commandRow = (key: string, title: React.ReactNode) => {
      const command = configuredButtons[key]

      const r = Math.round(command?.color?.[0] ?? DEFAULT_COMMAND.color[0])
      const g = Math.round(command?.color?.[1] ?? DEFAULT_COMMAND.color[1])
      const b = Math.round(command?.color?.[2] ?? DEFAULT_COMMAND.color[2])

      return row(key, title, <Stack direction='row' spacing={1} sx={{ flex: 1, minWidth: 0, alignItems: 'center' }}>
        <div style={{ flexShrink: 0, display: 'flex' }}><ColorPicker
          value={{ r, g, b }}
          disabled={!command}
          onChange={({ r, g, b }) => {
            ensureButton(currentSwitch.buttons, key)
            currentSwitch.buttons[key].color = [r, g, b]

            return onUpdate()
          }}
        /></div>
        <ExecutablePicker
          value={command?.cmd}
          api={props.api}
          onPick={async picked => {
            if (picked) {
              ensureButton(currentSwitch.buttons, key)
              currentSwitch.buttons[key].cmd = picked.entityId
            } else if (currentSwitch.buttons[key]) {
              // "none" removes the button rather than storing an empty command
              delete currentSwitch.buttons[key]
            } else {
              return
            }

            return onUpdate()
          }}
        />
      </Stack>, true)
    }

    return (
        <div style={{ ...styles.flexRow, flexWrap: 'wrap', gap: 24, alignItems: 'flex-start' }}>
          {getGeometry(layoutVersion) && (
            <SwitchLayout
              version={layoutVersion}
              buttons={configuredButtons}
              selected={selected}
              onSelect={setSelected}
            />
          )}
          <div style={{ display: 'flex', flexDirection: 'column', flex: '1 1 400px', minWidth: 0, maxWidth: '100%' }}>
            <Typography variant="caption" component="div" color="text.secondary" style={{ ...styles.caption, fontWeight: 'bold' }}>Switch</Typography>
            {row('name', 'Name', <NameInput
              value={currentSwitch.name}
              onCommit={name => onUpdate({ ...currentSwitch, name })}
            />)}
            {row('layout', 'Layout', <Typography variant="body2" color="text.secondary">{layoutVersion}</Typography>)}
            {row('uuid', 'Device id', <Typography variant="body2" color="text.secondary">{currentSwitch.uuid}</Typography>)}
            {row('area', 'Area', <AreaPicker
              areas={props.areas}
              value={currentSwitch.areaId}
              onChange={areaId => {
                currentSwitch.areaId = areaId
                return onUpdate()
              }}
            />)}
            {canFlip
              ? <>
              {
                row('flipped', 'Flipped?', <Switch
                  checked={canFlip ? currentSwitch.flipped : false}
                  onChange={(_, checked) => {
                    if (canFlip) {
                      currentSwitch.flipped = checked
                      return onUpdate()
                    }
                  }} 
                />
              )}</>
              : <></>
            }
            <Tabs value={tab} onChange={(_, next) => setTab(next)}>
              <Tab value="basic" label="Basic" />
              <Tab value="long" label="Long press" />
            </Tabs>
            {tab === 'basic'
              ? basicButtons.map(name => commandRow(name, <ButtonIcon name={name} />))
              : basicButtons.map(name => commandRow(`${name}-long`, <ButtonIcon name={name} />))}
            <div style={{ display: 'flex', flexGrow: 2, }}/>
          </div>
        </div>
    )
}

export default LayoutEditor;
