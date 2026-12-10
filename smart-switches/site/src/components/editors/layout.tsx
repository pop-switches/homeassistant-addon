import React from 'react';
import { PlayIcon } from '@radix-ui/react-icons';
import { Flex, IconButton, Switch, Text } from '@radix-ui/themes';
import ColorPicker from '../inputs/color-picker';
import ButtonIcon from '../inputs/button-icon';
import ExecutablePicker from '../inputs/executable-picker';
import AreaPicker from '../inputs/area-picker';
import { DefaultApi, Config, Area } from '../../api';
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
    currentSwitch?: string,
    currentLayout?: string,
    onUpdate: (latestConfig: Config) => Promise<void>,
}

const LayoutEditor: React.FC<LayoutEditorProps> = props => {
    // Hooks run before the early returns below
    const [selected, setSelected] = React.useState<string | undefined>(undefined)

    React.useEffect(() => {
      if (!selected) return
      document.getElementById(rowDomId(selected))?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
    }, [selected])

    if (!props.config || !props.currentSwitch || !props.currentLayout) {
        return <div style={styles.flexRow} />
    }

    const currentSwitch = props.config.switches[props.currentSwitch]
    const currentLayout = currentSwitch?.layouts[props.currentLayout];

    if (currentSwitch == undefined || currentLayout == undefined) {
        return <div style={styles.flexRow} />
    }

    const onUpdate = async () => {
      if (!props.currentLayout) return

      currentSwitch.layouts[props.currentLayout] = currentLayout

      return props.onUpdate({
        switches: {
          ...(props.config?.switches ?? {}),
          [props.currentSwitch as string]: currentSwitch,
        }
      })
    }

    const canFlip = ButtonsByLayout[props.currentLayout].includes('flipped');

    const basicButtons = ButtonsByLayout[props.currentLayout]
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
      Object.entries(currentLayout.buttons).filter(([, command]) => command?.cmd),
    )

    const row = (key: string, title: React.ReactNode, accessory: React.ReactNode) => (
      <div
        key={key}
        id={rowDomId(key)}
        style={key === selected
          ? { ...styles.editorRow, background: 'var(--accent-a3)', borderRadius: 'var(--radius-3)' }
          : styles.editorRow}
      >
        {title}
        <div style={{ display: 'flex', height: 0, flexGrow: 2, }} />
        {accessory}
      </div>
    )

    // Every button has a row; one that isn't configured yet shows "none" and is only stored once it has a command
    const commandRow = (key: string, title: React.ReactNode) => {
      const command = configuredButtons[key]

      const r = Math.round(command?.color?.[0] ?? DEFAULT_COMMAND.color[0])
      const g = Math.round(command?.color?.[1] ?? DEFAULT_COMMAND.color[1])
      const b = Math.round(command?.color?.[2] ?? DEFAULT_COMMAND.color[2])

      return row(key, title, <Flex align='center' gap='2'>
        <ColorPicker
          value={{ r, g, b }}
          disabled={!command}
          onChange={({ r, g, b }) => {
            ensureButton(currentLayout.buttons, key)
            currentLayout.buttons[key].color = [r, g, b]

            return onUpdate()
          }}
        />
        <ExecutablePicker
          value={command?.cmd}
          api={props.api}
          onPick={async picked => {
            if (picked) {
              ensureButton(currentLayout.buttons, key)
              currentLayout.buttons[key].cmd = picked.entityId
            } else if (currentLayout.buttons[key]) {
              // "none" removes the button rather than storing an empty command
              delete currentLayout.buttons[key]
            } else {
              return
            }

            return onUpdate()
          }}
        />
        <IconButton size="2" variant="ghost" aria-label="Press"
          disabled={!command?.cmd}
          onClick={() => {
            props.api
              .press({
                _switch: props.currentSwitch as string,
                layout: props.currentLayout as string,
                key,
              })
              .catch(err => {
                console.error(err)
              })
          }}
        >
          <PlayIcon />
        </IconButton>
      </Flex>)
    }

    return (
        <div style={{ ...styles.flexRow, flexWrap: 'wrap', gap: 24, alignItems: 'flex-start' }}>
          {getGeometry(props.currentLayout) && (
            <SwitchLayout
              version={props.currentLayout}
              buttons={configuredButtons}
              selected={selected}
              onSelect={setSelected}
            />
          )}
          <div style={{ display: 'flex', flexDirection: 'column', width: 400, maxWidth: '100%' }}>
            <Text size="1" color="gray" weight="bold" style={styles.caption}>Layout</Text>
            {row('area', 'Area', <AreaPicker
              areas={props.areas}
              value={currentLayout.areaId}
              onChange={areaId => {
                currentLayout.areaId = areaId
                return onUpdate()
              }}
            />)}
            {canFlip
              ? <>
              {
                row('flipped', 'Flipped?', <Switch
                  checked={canFlip ? !!(currentLayout as { flipped?: boolean }).flipped : false}
                  onCheckedChange={checked => {
                    if (canFlip) {
                      (currentLayout as { flipped?: boolean }).flipped = checked
                      return onUpdate()
                    }
                  }} 
                />
              )}</>
              : <></>
            }
            <Text size="1" color="gray" weight="bold" style={styles.caption}>Basic buttons</Text>
            {basicButtons.map(name => commandRow(name, <ButtonIcon name={name} />))}
            <Text size="1" color="gray" weight="bold" style={styles.caption}>Long press</Text>
            {basicButtons.map(name => commandRow(`${name}-long`, <ButtonIcon name={name} />))}
            <div style={{ display: 'flex', flexGrow: 2, }}/>
          </div>
        </div>
    )
}

export default LayoutEditor;
