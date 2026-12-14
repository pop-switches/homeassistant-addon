import * as React from "react"
import { navigate } from "gatsby"
import type { HeadFC, PageProps } from "gatsby"
import { Button, Text } from "@radix-ui/themes"
import { PlusIcon } from "@radix-ui/react-icons"

import PageShell, { switchPath } from "../components/page-shell"
import AddonInfoLink from "../components/blocks/addon-info-link"
import SwitchesV2Table from "../components/blocks/switches-v2-table"
import NewSwitchModal from "../components/modals/new-switch"
import ConfirmModal from "../components/modals/confirm"
import { useConfig } from "../components/config-context"
import { useSnackbar } from "../components/snackbar"
import { useAreas } from "../hooks/useAreas"
import { groupSwitchesV2 } from "../lib/switches-v2"

// What the delete confirmation is for
type DeleteTarget = { uuid: string, name: string }

const IndexPage: React.FC<PageProps> = () => {
  const { config, loading, error, saveConfig } = useConfig()
  const snackbar = useSnackbar()

  // Groups need area names, so wait for the areas to load (or fail) rather than flash "No area"
  const [areasFailed, setAreasFailed] = React.useState(false)
  const { areas, nameOf } = useAreas(err => {
    setAreasFailed(true)
    snackbar.show(`Failed to load areas: ${String(err)}`, "error")
  })

  const [showNew, setShowNew] = React.useState(false)
  const [toDelete, setToDelete] = React.useState<DeleteTarget | undefined>(undefined)

  const groups = React.useMemo(() => groupSwitchesV2(config, nameOf), [config, nameOf])

  const deleteTarget = async ({ uuid }: DeleteTarget) => {
    if (!config) return

    const switchesV2 = { ...config.switchesV2 }
    delete switchesV2[uuid]

    try {
      await saveConfig({ ...config, switchesV2 })
    } catch (err) {
      console.error(err)
      snackbar.show(`Failed to delete: ${String(err)}`, "error")
    }
  }

  let content: React.ReactNode
  if (loading || (areas === undefined && !areasFailed && !error)) {
    content = <Text size="2" color="gray">Loading…</Text>
  } else if (error) {
    content = <Text size="2" color="red">Failed to load: {error}</Text>
  } else if (groups.length === 0) {
    content = <Text size="2" color="gray" style={{ display: "block", padding: "var(--space-5) var(--space-4)" }}>Add a switch to get started</Text>
  } else {
    content = (
      <SwitchesV2Table
        groups={groups}
        onDelete={(uuid, name) => setToDelete({ uuid, name })}
      />
    )
  }

  return (
    <PageShell title="Switches" actions={<AddonInfoLink />} fullWidth={groups.length > 0 && !loading && !error}>
      {content}

      <Button
        size="4"
        radius="full"
        onClick={() => setShowNew(true)}
        style={{ position: "fixed", right: 24, bottom: 24, boxShadow: "var(--shadow-5)" }}
      >
        <PlusIcon /> Add switch
      </Button>

      <ConfirmModal
        title="Confirm deletion"
        body={<>
          {`Are you sure you want to delete ${toDelete?.name}?`}
          <br />
          {`This cannot be undone.`}
        </>}
        open={toDelete !== undefined}
        okText="Delete"
        okColor="error"
        onOk={async () => {
          await deleteTarget(toDelete as DeleteTarget)
          setToDelete(undefined)
        }}
        onCancel={() => setToDelete(undefined)}
      />

      <NewSwitchModal
        show={showNew}
        onHide={() => setShowNew(false)}
        switches={config?.switchesV2 ?? {}}
        onConfirm={async ({ uuid, name, layoutVersion }) => {
          await saveConfig({
            ...config,
            switchesV2: {
              ...config?.switchesV2,
              [uuid]: { uuid, name, layoutVersion, buttons: {}, flipped: false },
            },
          })
          navigate(switchPath(uuid))
        }}
      />
    </PageShell>
  )
}

export default IndexPage

export const Head: HeadFC = () => <title>Smart Switches</title>
