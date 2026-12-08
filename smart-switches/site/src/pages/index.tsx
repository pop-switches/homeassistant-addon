import * as React from "react"
import type { HeadFC, PageProps } from "gatsby"

import NewSwitchModal from "../components/modals/new-switch";
import LayoutPicker from "../components/inputs/layout-picker";
import { Box, Button, Flex, Heading, IconButton, Text } from "@radix-ui/themes";
import { TrashIcon } from "@radix-ui/react-icons";
import ConfirmModal from "../components/modals/confirm";
import LayoutEditor from "../components/editors/layout";
import { Config, ListExecutablesResponseBody } from "../api";
import { createApi } from "../apiClient";
import { fetchLayoutDefinitions } from "../api/convenience";

// Theme tokens, which resolve to the light or dark value based on the active color scheme
const borderColor = 'var(--gray-a6)';
const backgroundColor = 'var(--color-panel-solid)';

const styles: { [key: string]: React.CSSProperties } = {
  page: {
    display: 'flex',
    position: 'absolute',
    top: 0,
    left: 0,
    flexDirection: 'column',
    height: '100vh',
    width: '100vw',
    margin: 0,
    padding: 0,
  },
  header: {
    height: 48,
    paddingLeft: 12,
    paddingRight: 12,
    background: backgroundColor,
  },
  content: {
    borderTop: `solid 1px ${borderColor}`,
    display: 'flex',
    color: "var(--gray-12)",
    flexDirection: 'row',
    flexGrow: 2,
    margin: 0,
    padding: 0,
  },
  sidebar: {
    display: 'flex',
    flexDirection: 'column',
    width: '20%',
    minWidth: 250,
    maxWidth: 500,
    height: '100%',
    background: backgroundColor,
    borderRight: `solid 1px ${borderColor}`,
    overflowY: 'auto',
  },
  sidebarItem: {
    display: 'flex',
    width: '100%',
    padding: 0,
    borderTop: 'none',
    borderLeft: 'none',
    borderRight: 'none',
    borderBottom: `solid 1px ${borderColor}`,
    borderRadius: 0,
    background: backgroundColor,
    color: 'inherit',
  },
}

/*
  * Rooms
    * Switches
      *  Configuration

  Sidebar for rooms and switches
  Main window for configuration?
 */

const IndexPage: React.FC<PageProps> = () => {
  let [refresh, setRefresh] = React.useState(false)
  let [loading, setLoading] = React.useState(false)

  let [executables, setExecutables] = React.useState({} as ListExecutablesResponseBody['executables'])
  let [fetchingExecutables, setFetchingExecutables] = React.useState(false)

  let [config, setConfig] = React.useState<Config | undefined>(undefined)
  let [currentSwitch, setCurrentSwitch] = React.useState<string | undefined>(undefined)
  let [currentLayout, setCurrentLayout] = React.useState<string | undefined>(undefined)

  const deleteSwitch = async (name: string) => {
    if (config?.switches) {
      delete config.switches[name]

      try {
        await api.putConfig(config)
        setConfig(config)
        forceRefresh()
      } catch(e) {
        console.error(e)
      }
    }
  }

  const deleteLayout = async (name: string) => {
    if (config?.switches && currentSwitch && sw) {
      const updatedLayouts = { ...sw.layouts }
      delete updatedLayouts[name]

      let newConfig = {
        switches: {
          ...(config?.switches ?? {}),
          [currentSwitch as string]: {
            layouts: updatedLayouts
          }
        }
      }

      try {
        await api.putConfig(newConfig)
        setConfig(newConfig)
        forceRefresh()
      } catch(e) {
        console.error(e)
      }
    }
  }

  const forceRefresh = () => setRefresh(!refresh)

  let [showNewSwitch, setShowNewSwitch] = React.useState(false)

  // Base URL follows the page location so API calls resolve under the Home Assistant ingress prefix
  const api = createApi()

  let sw = currentSwitch ? config?.switches[currentSwitch] : undefined

  // Testing only: fetch Home Assistant areas once on first open and log them.
  // Failures are deliberately swallowed (console only) and never affect the UI.
  React.useEffect(() => {
    try {
      createApi()
        .listAreas()
        .then(response => console.log("Areas:", response.areas))
        .catch(e => console.warn("Failed to fetch areas:", e))
    } catch (e) {
      console.warn("Failed to fetch areas:", e)
    }
  }, [])

  React.useEffect(() => {
    if (loading) {
      return () => {}
    }

    let ignore = false
    setLoading(true)

    // Fetch layout definitions first
    fetchLayoutDefinitions().then(() => {
      api
        .getConfig()
        .then(response => {
          if (!response.switches) {
            response.switches = {}
          }

          setConfig(response)

          if (response.switches?.length) {
            setCurrentSwitch(Object.keys(response.switches)[0])

            if (Object.keys(response.switches[0].layouts).length > 0) {
              setCurrentLayout(Object.keys(response.switches[0].layouts)[0])
            }
          }
        })
    })

    return () => {
      ignore = true
    }
  }, [loading, setLoading, config, setConfig])

  React.useEffect(() => {
    if (fetchingExecutables) {
      return () => {}
    }

    let ignore = false
    setFetchingExecutables(true)

    api
      .listExecutables()
      .then(response => {
        setExecutables(response.executables ?? {})
      })

    return () => {
      ignore = true
    }
  }, [fetchingExecutables, setFetchingExecutables, executables, setExecutables])

  const [showConfirmDeleteSwitch, setShowConfirmDeleteSwitch] = React.useState(false)
  const confirmDeleteSwitchModal = (<ConfirmModal
    title={"Confirm deletion"}
    body={<>
      {`Are you sure you want to delete ${currentSwitch}?`}
      <br/>
      {`This cannot be undone.`}
    </>}
    open={showConfirmDeleteSwitch}
    okText="Delete"
    okColor="error"
    onOk={async () => {
      await deleteSwitch(currentSwitch as string)
      setShowConfirmDeleteSwitch(false)
    }}
    onCancel={() => {
      setShowConfirmDeleteSwitch(false)
    }}
  />)

  const [showConfirmDeleteLayout, setShowConfirmDeleteLayout] = React.useState(false)
  const confirmDeleteLayoutModal = (<ConfirmModal
    title={"Confirm deletion"}
    body={<>
      {`Are you sure you want to delete ${currentLayout} of ${currentSwitch}?`}
      <br/>
      {`This cannot be undone.`}
    </>}
    open={showConfirmDeleteLayout}
    okText="Delete"
    okColor="error"
    onOk={async () => {
      await deleteLayout(currentLayout as string)
      setShowConfirmDeleteLayout(false)
    }}
    onCancel={() => {
      setShowConfirmDeleteLayout(false)
    }}
  />)

  // One sidebar row: a selectable button plus a delete button
  const sidebarRow = (name: string, selected: boolean, onSelect: () => void, onDelete: () => void) => (
    <Flex key={name} align="center" style={styles.sidebarItem}>
      <Button
        variant={selected ? "soft" : "ghost"}
        color="gray"
        highContrast={selected}
        onClick={onSelect}
        style={{ flexGrow: 1, justifyContent: "flex-start", margin: 0, height: 40 }}
      >
        {name}
      </Button>
      <IconButton
        variant="ghost"
        color="red"
        aria-label={`Delete ${name}`}
        onClick={onDelete}
        style={{ margin: "0 8px" }}
      >
        <TrashIcon />
      </IconButton>
    </Flex>
  )

  const switchesMenu = (
    <Flex direction="column" style={styles.sidebar}>
      {Object.keys(config?.switches ?? {}).length
        ? Object.keys(config?.switches ?? {}).map((name: string) => sidebarRow(
          name,
          name === currentSwitch,
          () => {
            setCurrentSwitch(name)
            setCurrentLayout(Object.keys(config?.switches[name].layouts ?? {})[0])
          },
          () => {
            setCurrentSwitch(name)
            setShowConfirmDeleteSwitch(true)
          },
        ))
        : (
          <Box p="3">
            <Text size="2" color="gray">Add a switch to get started</Text>
          </Box>
        )}
      <Box p="3">
        <Button
          variant="outline"
          onClick={() => {
            setShowNewSwitch(true)
          }}
        >Add switch</Button>
      </Box>
    </Flex>
  )

  const layoutsMenu = (
    <Flex direction="column" style={styles.sidebar}>
      {sw && (
        <>
          {Object.keys(sw.layouts).length
            ? Object.keys(sw.layouts).map((name: string) => sidebarRow(
              name,
              name === currentLayout,
              () => {
                console.log(`Selecting ${name}`, sw?.layouts[name])
                setCurrentLayout(name)
              },
              () => {
                setCurrentLayout(name)
                setShowConfirmDeleteLayout(true)
              },
            ))
            : (
              <Box p="3">
                <Text size="2" color="gray">Add a layout set up commands</Text>
              </Box>
            )}
          <Box p="3">
            <LayoutPicker
              switch={sw}
              onPick={async (key, layout) => {
                if (!sw) return

                sw.layouts[key] = layout
                if (!!config?.switches && !!currentSwitch) {
                  config.switches[currentSwitch] = sw
                  await api.putConfig(config)
                  setCurrentLayout(key)
                }
              }}
            />
          </Box>
        </>
      )}
    </Flex>
  )

  return (
    <main style={styles.page}>
      <Flex align="center" style={styles.header}>
        <Heading as="h1" size="4">Smart Switches</Heading>
      </Flex>
      <div style={styles.content}>
        {switchesMenu}
        {layoutsMenu}
        <LayoutEditor
          api={api}
          config={config}
          currentSwitch={currentSwitch}
          currentLayout={currentLayout}
          onUpdate={async (latestConfig) => {
            console.log('Updating config:', latestConfig)

            try {
              await api.putConfig(latestConfig)
              setConfig(latestConfig)
              forceRefresh()
            } catch (err) {
              console.error(err)
            }
          }}        
        />
      </div>
      {confirmDeleteSwitchModal}
      {confirmDeleteLayoutModal}
      <NewSwitchModal 
        show={showNewSwitch}
        onHide={() => {
          setShowNewSwitch(false)
        }}
        onConfirm={async remoteName => {
          if (!config) {
            config = {
              switches: {}
            }
          }

          if (!config.switches) {
            config = {
              switches: {}
            }
          }

          if (config.switches[remoteName]) {
            throw new Error('Cannot add remote')
          }
          
          config.switches[remoteName] = {
            layouts: {},
          }

          const res = await api.putConfig(config)
          setConfig(res)

          return res
        }}
      />
    </main>
  )
}

export default IndexPage

export const Head: HeadFC = () => <title>Smart Switches</title>
