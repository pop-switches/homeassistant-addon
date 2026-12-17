import * as React from "react"
import type { HeadFC, PageProps } from "gatsby"
import Fab from "@mui/material/Fab"
import Typography from "@mui/material/Typography"
import AddIcon from "@mui/icons-material/Add"

import PageShell from "../components/page-shell"
import AddonInfoLink from "../components/blocks/addon-info-link"
import SwitchesV2Table from "../components/blocks/switches-v2-table"
import NewSwitchModal from "../components/modals/new-switch"
import SwitchModal from "../components/modals/switch-modal"
import ConfirmModal from "../components/modals/confirm"
import { useConfig } from "../components/config-context"
import { useSnackbar } from "../components/snackbar"
import { useAreas } from "../hooks/useAreas"
import { groupSwitchesV2, normalizeUuid } from "../lib/switches-v2"

// What the delete confirmation is for
type DeleteTarget = { uuid: string, name: string }

// The switch whose dialog is open, and whether it opens straight onto the button editor
type OpenSwitch = { uuid: string, buttons: boolean }

const IndexPage: React.FC<PageProps> = ({ location }) => {
  const { config, loading, error, saveConfig } = useConfig()
  const snackbar = useSnackbar()

  // Groups need area names, so wait for the areas to load (or fail) rather than flash "No area"
  const [areasFailed, setAreasFailed] = React.useState(false)
  const { areas, nameOf } = useAreas(err => {
    setAreasFailed(true)
    snackbar.show(`Failed to load areas: ${String(err)}`, "error")
  })

  const [showNew, setShowNew] = React.useState(false)
  // ?switch=<uuid> opens that switch's dialog (what old /switches/<uuid> links redirect to)
  const [open, setOpen] = React.useState<OpenSwitch | undefined>(() => {
    const uuid = new URLSearchParams(location.search).get("switch")
    return uuid ? { uuid: normalizeUuid(uuid), buttons: false } : undefined
  })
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
    content = <Typography variant="body2" color="text.secondary" sx={{ p: 2 }}>Loading…</Typography>
  } else if (error) {
    content = <Typography variant="body2" color="error" sx={{ p: 2 }}>Failed to load: {error}</Typography>
  } else if (groups.length === 0) {
    content = <Typography variant="body2" color="text.secondary" sx={{ px: 2, py: 3 }}>Add a switch to get started</Typography>
  } else {
    content = (
      <SwitchesV2Table
        groups={groups}
        onOpen={uuid => setOpen({ uuid, buttons: false })}
        onDelete={(uuid, name) => setToDelete({ uuid, name })}
      />
    )
  }

  return (
    <PageShell title="Switches" actions={<AddonInfoLink />} fullWidth={groups.length > 0 && !loading && !error}>
      {content}

      <Fab
        variant="extended"
        color="primary"
        onClick={() => setShowNew(true)}
        sx={{ position: "fixed", right: 24, bottom: 24 }}
      >
        <AddIcon sx={{ mr: 1 }} /> Add switch
      </Fab>

      <ConfirmModal
        title="Confirm deletion"
        supertitle={toDelete?.name}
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

      <SwitchModal
        uuid={open && config?.switchesV2[open.uuid] ? open.uuid : undefined}
        startOnButtons={open?.buttons}
        areas={areas}
        onClose={() => setOpen(undefined)}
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
          // Straight to the button editor so the new switch can be set up
          setOpen({ uuid, buttons: true })
        }}
      />
    </PageShell>
  )
}

export default IndexPage

export const Head: HeadFC = () => <title>Smart Switches</title>
