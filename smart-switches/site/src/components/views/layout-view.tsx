import * as React from "react"
import { Text } from "@radix-ui/themes"

import PageShell, { homePath } from "../page-shell"
import NotFound from "../blocks/not-found"
import LayoutEditor from "../editors/layout"
import { useConfig } from "../config-context"
import { useDocumentTitle } from "../../hooks/useDocumentTitle"
import { useSnackbar } from "../snackbar"
import { useAreas } from "../../hooks/useAreas"

const LayoutView: React.FC<{ switchName: string, layoutName: string }> = ({ switchName, layoutName }) => {
  const { api, config, loading, error, saveConfig } = useConfig()
  const snackbar = useSnackbar()
  const title = `${switchName} (${layoutName})`
  useDocumentTitle(title)
  const { areas } = useAreas(err => snackbar.show(`Failed to load areas: ${String(err)}`, "error"))

  const sw = config?.switches[switchName]
  const layout = sw?.layouts[layoutName]

  if (loading || error || !sw || !layout) {
    return (
      <PageShell title={title} backTo={homePath()} backLabel="Back to switches">
        {loading
          ? <Text size="2" color="gray">Loading…</Text>
          : error
            ? <Text size="2" color="red">Failed to load: {error}</Text>
            : !sw
              ? <NotFound what={`Switch "${switchName}"`} backTo={homePath()} backLabel="Back to switches" />
              : <NotFound what={`Layout "${layoutName}"`} backTo={homePath()} backLabel="Back to switches" />}
      </PageShell>
    )
  }

  return (
    <PageShell title={title} backTo={homePath()} backLabel="Back to switches">
      <LayoutEditor
        api={api}
        areas={areas}
        config={config}
        currentSwitch={switchName}
        currentLayout={layoutName}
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

export default LayoutView
