import React from 'react';
import { PlayIcon } from '@radix-ui/react-icons';
import { Button, Flex, IconButton, Select, Switch, Text } from '@radix-ui/themes';
import ColorPicker from '../inputs/color-picker';
import ButtonIcon from '../inputs/button-icon';
import ExecutablePicker from '../inputs/executable-picker';
import AreaPicker from '../inputs/area-picker';
import { DefaultApi, Config, Area } from '../../api';
import { ButtonsByLayout } from '../../api/convenience';
import SwitchLayout from '../switch/switch-layout';
import { getGeometry } from '../switch/geometry';
import { ensureButton, rowDomId } from './layout-selection';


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

    const onSelectButton = async (name: string) => {
      if (ensureButton(currentLayout.buttons, name)) {
        await onUpdate()
      }

      setSelected(name)
    }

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

    return (
        <div style={{ ...styles.flexRow, flexWrap: 'wrap', gap: 24, alignItems: 'flex-start' }}>
          {getGeometry(props.currentLayout) && (
            <SwitchLayout
              version={props.currentLayout}
              buttons={currentLayout.buttons}
              selected={selected}
              onSelect={onSelectButton}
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
            {
              basicButtons
                .map(buttonName => {
                  const command = currentLayout.buttons[buttonName]
                  if (!command) return <></>

                  const r = Math.round(command.color?.[0] ?? 50)
                  const g = Math.round(command.color?.[1] ?? 100)
                  const b = Math.round(command.color?.[2] ?? 255)

                  return row(buttonName, <ButtonIcon name={buttonName} />, <Flex align='center' gap='2'>
                    <ColorPicker
                      value={{ r, g, b }}
                      onChange={({ r, g, b }) => {
                        command.color = [r, g, b]
                        currentLayout.buttons[buttonName] = command

                        return onUpdate()
                      }}
                    />
                    <ExecutablePicker
                        value={currentLayout.buttons[buttonName]?.cmd}
                        api={props.api}
                        onPick={async picked => {
                          let currentButton = currentLayout.buttons[buttonName]

                          if (currentButton && picked) {
                            currentButton.cmd = picked.entityId
                            currentLayout.buttons[buttonName] = currentButton
                          }

                          return onUpdate()
                        }}
                      />
                      <IconButton size="2" variant="ghost" aria-label="Press"
                        disabled={!currentLayout.buttons[buttonName]}
                        onClick={() => {
                          props.api
                            .press({
                              _switch: props.currentSwitch as string,
                              layout: props.currentLayout as string,
                              key: buttonName,
                            })
                            .catch(err => {
                              console.error(err)
                            })
                        }}
                      >
                        <PlayIcon />
                      </IconButton>
                    </Flex>,
                  )
                })
            }
            {
              (() => {
                const longPressButtons = basicButtons.filter(btn => currentLayout.buttons[`${btn}-long`])

                if (longPressButtons.length === 0) return <></>

                return <>
                  <Text size="1" color="gray" weight="bold" style={styles.caption}>Long press</Text>
                  {
                    longPressButtons.map(buttonName => {
                      const longPressKey = `${buttonName}-long`
                      const command = currentLayout.buttons[longPressKey]
                      if (!command) return <></>

                      const r = Math.round(command.color?.[0] ?? 50)
                      const g = Math.round(command.color?.[1] ?? 100)
                      const b = Math.round(command.color?.[2] ?? 255)

                      return row(longPressKey, <ButtonIcon name={buttonName} />, <Flex align='center' gap='2'>
                        <ColorPicker
                          value={{ r, g, b }}
                          onChange={({ r, g, b }) => {
                            command.color = [r, g, b]
                            currentLayout.buttons[longPressKey] = command

                            return onUpdate()
                          }}
                        />
                        <ExecutablePicker
                            value={currentLayout.buttons[longPressKey]?.cmd}
                            api={props.api}
                            onPick={async picked => {
                              let currentButton = currentLayout.buttons[longPressKey]

                              if (currentButton && picked) {
                                currentButton.cmd = picked.entityId
                                currentLayout.buttons[longPressKey] = currentButton
                              }

                              return onUpdate()
                            }}
                          />
                          <IconButton size="2" variant="ghost" aria-label="Press"
                            disabled={!currentLayout.buttons[longPressKey]}
                            onClick={() => {
                              props.api
                                .press({
                                  _switch: props.currentSwitch as string,
                                  layout: props.currentLayout as string,
                                  key: longPressKey,
                                })
                                .catch(err => {
                                  console.error(err)
                                })
                            }}
                        >
                            <PlayIcon />
                          </IconButton>
                          <Button
                            color="red"
                            variant="soft"
                            size="1"
                            onClick={() => {
                              delete currentLayout.buttons[longPressKey]
                              return onUpdate()
                            }}
                        >
                            Remove
                          </Button>
                        </Flex>,
                      )
                    })
                  }
                </>
              })()
            }
            {
              // Add button / configure long press dropdowns
              (() => {
                const unconfiguredButtons = basicButtons.filter(btn => !currentLayout.buttons[btn])
                const longPressableButtons = basicButtons.filter(btn => (
                  currentLayout.buttons[btn] && !currentLayout.buttons[`${btn}-long`]
                ))

                if (unconfiguredButtons.length === 0 && longPressableButtons.length === 0) {
                  return <></>
                }

                return (
                  <div style={{ ...styles.editorRow, justifyContent: 'flex-start' }}>
                    <Flex align='center' gap='2'>
                      {unconfiguredButtons.length > 0 && (
                        <Select.Root
                          size="2"
                          value=""
                          onValueChange={async (value) => {
                            if (value) {
                              // Initialize the button with default values
                              currentLayout.buttons[value] = {
                                cmd: '',
                                color: [0, 0, 255]
                              }
                              await onUpdate()
                            }
                          }}
                        >
                          <Select.Trigger placeholder="Add button" style={{ width: 150 }} />
                          <Select.Content>
                            {unconfiguredButtons.map(btn => (
                              <Select.Item key={btn} value={btn}>{btn}</Select.Item>
                            ))}
                          </Select.Content>
                        </Select.Root>
                      )}
                      {longPressableButtons.length > 0 && (
                        <Select.Root
                          size="2"
                          value=""
                          onValueChange={async (value) => {
                            if (value) {
                              // Initialize the long press command with default values
                              currentLayout.buttons[`${value}-long`] = {
                                cmd: '',
                                color: [0, 0, 255]
                              }
                              await onUpdate()
                            }
                          }}
                        >
                          <Select.Trigger placeholder="Configure long press" style={{ width: 190 }} />
                          <Select.Content>
                            {longPressableButtons.map(btn => (
                              <Select.Item key={btn} value={btn}>{btn}</Select.Item>
                            ))}
                          </Select.Content>
                        </Select.Root>
                      )}
                    </Flex>
                  </div>
                )
              })()
            }
            <div style={{ display: 'flex', flexGrow: 2, }}/>
          </div>
        </div>
    )
}

export default LayoutEditor;
