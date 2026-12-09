import * as React from "react"
import type { HeadFC, PageProps } from "gatsby"
import { Button, Flex, Text } from "@radix-ui/themes"
import { PlusIcon } from "@radix-ui/react-icons"

import PageShell, { switchPath } from "../components/page-shell"
import AddonInfoLink from "../components/blocks/addon-info-link"
import NavRow from "../components/blocks/nav-row"
import NewSwitchModal from "../components/modals/new-switch"
import ConfirmModal from "../components/modals/confirm"
import { useConfig } from "../components/config-context"
import { useSnackbar } from "../components/snackbar"
import { createApi } from "../apiClient"

const IndexPage: React.FC<PageProps> = () => {
  const { config, loading, error, saveConfig } = useConfig()
  const snackbar = useSnackbar()

  const [showNewSwitch, setShowNewSwitch] = React.useState(false)
  const [switchToDelete, setSwitchToDelete] = React.useState<string | undefined>(undefined)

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

  const names = Object.keys(config?.switches ?? {})

  const deleteSwitch = async (name: string) => {
    if (!config) return

    const switches = { ...config.switches }
    delete switches[name]

    try {
      await saveConfig({ ...config, switches })
    } catch (err) {
      console.error(err)
      snackbar.show(`Failed to delete switch: ${String(err)}`, "error")
    }
  }

  let content: React.ReactNode
  if (loading) {
    content = <Text size="2" color="gray">Loading…</Text>
  } else if (error) {
    content = <Text size="2" color="red">Failed to load: {error}</Text>
  } else if (names.length === 0) {
    content = <Text size="2" color="gray">Add a switch to get started</Text>
  } else {
    content = (
      <Flex direction="column" gap="2">
        {names.map(name => {
          const count = Object.keys(config?.switches[name]?.layouts ?? {}).length
          return (
            <NavRow
              key={name}
              title={name}
              subtitle={`${count} ${count === 1 ? "layout" : "layouts"}`}
              to={switchPath(name)}
              onDelete={() => setSwitchToDelete(name)}
            />
          )
        })}
      </Flex>
    )
  }

  return (
    <PageShell title="Switches" actions={<AddonInfoLink />}>
      {content}

      <Button
        size="4"
        radius="full"
        onClick={() => setShowNewSwitch(true)}
        style={{ position: "fixed", right: 24, bottom: 24, boxShadow: "var(--shadow-5)" }}
      >
        <PlusIcon /> Add switch
      </Button>

      <ConfirmModal
        title="Confirm deletion"
        body={<>
          {`Are you sure you want to delete ${switchToDelete}?`}
          <br />
          {`This cannot be undone.`}
        </>}
        open={switchToDelete !== undefined}
        okText="Delete"
        okColor="error"
        onOk={async () => {
          await deleteSwitch(switchToDelete as string)
          setSwitchToDelete(undefined)
        }}
        onCancel={() => setSwitchToDelete(undefined)}
      />

      <NewSwitchModal
        show={showNewSwitch}
        onHide={() => setShowNewSwitch(false)}
        onConfirm={async name => {
          const switches = config?.switches ?? {}

          if (switches[name]) {
            throw new Error(`A switch named ${name} already exists`)
          }

          return saveConfig({ ...config, switches: { ...switches, [name]: { layouts: {} } } })
        }}
      />
    </PageShell>
  )
}

export default IndexPage

export const Head: HeadFC = () => <title>Smart Switches</title>
