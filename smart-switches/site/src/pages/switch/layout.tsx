import * as React from "react"
import type { HeadFC, PageProps } from "gatsby"
import { Text } from "@radix-ui/themes"

import PageShell, { homePath, switchPath } from "../../components/page-shell"
import NotFound from "../../components/blocks/not-found"
import LayoutEditor from "../../components/editors/layout"
import { useConfig } from "../../components/config-context"
import { useSnackbar } from "../../components/snackbar"

const LayoutPage: React.FC<PageProps> = ({ location }) => {
  const params = new URLSearchParams(location.search)
  const switchName = params.get("name") ?? ""
  const layoutName = params.get("layout") ?? ""

  const { api, config, loading, error, saveConfig } = useConfig()
  const snackbar = useSnackbar()

  const crumbs = [
    { label: "Switches", to: homePath() },
    { label: switchName || "Switch", to: switchPath(switchName) },
    { label: layoutName || "Layout" },
  ]

  const sw = config?.switches[switchName]
  const layout = sw?.layouts[layoutName]

  if (loading || error || !sw || !layout) {
    return (
      <PageShell crumbs={crumbs}>
        {loading
          ? <Text size="2" color="gray">Loading…</Text>
          : error
            ? <Text size="2" color="red">Failed to load: {error}</Text>
            : !sw
              ? <NotFound what={`Switch "${switchName}"`} backTo={homePath()} backLabel="Back to switches" />
              : <NotFound what={`Layout "${layoutName}"`} backTo={switchPath(switchName)} backLabel={`Back to ${switchName}`} />}
      </PageShell>
    )
  }

  return (
    <PageShell crumbs={crumbs} title={layoutName}>
      <LayoutEditor
        api={api}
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

export default LayoutPage

export const Head: HeadFC = () => <title>Layout · Smart Switches</title>
