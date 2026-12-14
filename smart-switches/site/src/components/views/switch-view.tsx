import * as React from "react"
import { Text } from "@radix-ui/themes"

import PageShell, { homePath } from "../page-shell"
import NotFound from "../blocks/not-found"
import LayoutEditor from "../editors/layout"
import { useConfig } from "../config-context"
import { useDocumentTitle } from "../../hooks/useDocumentTitle"
import { useSnackbar } from "../snackbar"
import { useAreas } from "../../hooks/useAreas"
import { normalizeUuid } from "../../lib/switches-v2"

const SwitchView: React.FC<{ uuid: string }> = ({ uuid }) => {
  const { api, config, loading, error, saveConfig } = useConfig()
  const snackbar = useSnackbar()
  const sw = config?.switchesV2[normalizeUuid(uuid)]
  const title = sw?.name ?? "Switch"
  useDocumentTitle(title)
  const { areas } = useAreas(err => snackbar.show(`Failed to load areas: ${String(err)}`, "error"))

  if (loading || error || !sw) {
    return (
      <PageShell title={title} backTo={homePath()} backLabel="Back to switches">
        {loading
          ? <Text size="2" color="gray">Loading…</Text>
          : error
            ? <Text size="2" color="red">Failed to load: {error}</Text>
            : <NotFound what="This switch" backTo={homePath()} backLabel="Back to switches" />}
      </PageShell>
    )
  }

  return (
    <PageShell title={title} backTo={homePath()} backLabel="Back to switches">
      <LayoutEditor
        api={api}
        areas={areas}
        config={config}
        currentUuid={sw.uuid}
        onUpdate={async latestConfig => {
          try {
            await saveConfig(latestConfig)
          } catch (err) {
            console.error(err)
            snackbar.show(`Failed to save: ${String(err)}`, "error")
          }
        }}
      />
    </PageShell>
  )
}

export default SwitchView
