import * as React from "react"
import { navigate } from "gatsby"
import type { HeadFC, PageProps } from "gatsby"
import { Button, Text } from "@radix-ui/themes"
import { PlusIcon } from "@radix-ui/react-icons"

import PageShell, { layoutPath } from "../components/page-shell"
import AddonInfoLink from "../components/blocks/addon-info-link"
import ConfigurationsTable from "../components/blocks/configurations-table"
import NewConfigurationModal from "../components/modals/new-configuration"
import ConfirmModal from "../components/modals/confirm"
import { useConfig } from "../components/config-context"
import { useSnackbar } from "../components/snackbar"
import { useAreas } from "../hooks/useAreas"
import { groupConfigurations } from "../lib/configurations"

// What the delete confirmation is for: one layout, or a whole switch when layoutName is unset
type DeleteTarget = { switchName: string, layoutName?: string }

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

  const groups = React.useMemo(() => groupConfigurations(config, nameOf), [config, nameOf])

  const deleteTarget = async ({ switchName, layoutName }: DeleteTarget) => {
    if (!config) return

    const switches = { ...config.switches }
    if (layoutName) {
      const layouts = { ...switches[switchName]?.layouts }
      delete layouts[layoutName]
      switches[switchName] = { ...switches[switchName], layouts }
    } else {
      delete switches[switchName]
    }

    try {
      await saveConfig({ ...config, switches })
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
    content = <Text size="2" color="gray" style={{ display: "block", padding: "var(--space-5) var(--space-4)" }}>Add a configuration to get started</Text>
  } else {
    content = (
      <ConfigurationsTable
        groups={groups}
        onDeleteLayout={(switchName, layoutName) => setToDelete({ switchName, layoutName })}
        onDeleteSwitch={switchName => setToDelete({ switchName })}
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
        <PlusIcon /> Add configuration
      </Button>

      <ConfirmModal
        title="Confirm deletion"
        body={<>
          {toDelete?.layoutName
            ? `Are you sure you want to delete ${toDelete.layoutName} of ${toDelete.switchName}?`
            : `Are you sure you want to delete ${toDelete?.switchName}?`}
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

      <NewConfigurationModal
        show={showNew}
        onHide={() => setShowNew(false)}
        switches={config?.switches ?? {}}
        onConfirm={async (switchName, layout) => {
          const switches = config?.switches ?? {}
          const existing = switches[switchName]

          if (existing?.layouts[layout]) {
            throw new Error(`${switchName} already has the ${layout} layout`)
          }

          await saveConfig({
            ...config,
            switches: {
              ...switches,
              [switchName]: {
                ...existing,
                layouts: { ...existing?.layouts, [layout]: { version: layout, buttons: {}, flipped: false } },
              },
            },
          })
          navigate(layoutPath(switchName, layout))
        }}
      />
    </PageShell>
  )
}

export default IndexPage

export const Head: HeadFC = () => <title>Smart Switches</title>
