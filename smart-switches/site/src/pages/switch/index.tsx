import * as React from "react"
import { navigate } from "gatsby"
import type { HeadFC, PageProps } from "gatsby"
import { Flex, Text } from "@radix-ui/themes"

import PageShell, { homePath, layoutPath } from "../../components/page-shell"
import NavRow from "../../components/blocks/nav-row"
import NotFound from "../../components/blocks/not-found"
import LayoutPicker from "../../components/inputs/layout-picker"
import ConfirmModal from "../../components/modals/confirm"
import { useConfig } from "../../components/config-context"
import { useSnackbar } from "../../components/snackbar"

const SwitchPage: React.FC<PageProps> = ({ location }) => {
  const switchName = new URLSearchParams(location.search).get("name") ?? ""

  const { config, loading, error, saveConfig } = useConfig()
  const snackbar = useSnackbar()
  const [layoutToDelete, setLayoutToDelete] = React.useState<string | undefined>(undefined)

  const sw = config?.switches[switchName]
  const layouts = Object.keys(sw?.layouts ?? {})

  const crumbs = [
    { label: "Switches", to: homePath() },
    { label: switchName || "Switch" },
  ]

  const updateLayouts = (next: NonNullable<typeof sw>["layouts"]) =>
    saveConfig({
      ...config,
      switches: { ...config?.switches, [switchName]: { ...sw, layouts: next } },
    })

  const deleteLayout = async (name: string) => {
    const next = { ...sw?.layouts }
    delete next[name]

    try {
      await updateLayouts(next)
    } catch (err) {
      console.error(err)
      snackbar.show(`Failed to delete layout: ${String(err)}`, "error")
    }
  }

  if (loading || error || !sw) {
    return (
      <PageShell crumbs={crumbs}>
        {loading
          ? <Text size="2" color="gray">Loading…</Text>
          : error
            ? <Text size="2" color="red">Failed to load: {error}</Text>
            : <NotFound what={`Switch "${switchName}"`} backTo={homePath()} backLabel="Back to switches" />}
      </PageShell>
    )
  }

  return (
    <PageShell
      crumbs={crumbs}
      title={switchName}
      actions={
        <LayoutPicker
          switch={sw}
          onPick={async (key, layout) => {
            try {
              await updateLayouts({ ...sw.layouts, [key]: layout })
              navigate(layoutPath(switchName, key))
            } catch (err) {
              console.error(err)
              snackbar.show(`Failed to add layout: ${String(err)}`, "error")
            }
          }}
        />
      }
    >
      {layouts.length === 0 ? (
        <Text size="2" color="gray">Add a layout to set up commands</Text>
      ) : (
        <Flex direction="column" gap="2">
          {layouts.map(name => {
            const count = Object.keys(sw.layouts[name]?.buttons ?? {}).length
            return (
              <NavRow
                key={name}
                title={name}
                subtitle={`${count} ${count === 1 ? "button" : "buttons"} configured`}
                to={layoutPath(switchName, name)}
                onDelete={() => setLayoutToDelete(name)}
              />
            )
          })}
        </Flex>
      )}

      <ConfirmModal
        title="Confirm deletion"
        body={<>
          {`Are you sure you want to delete ${layoutToDelete} of ${switchName}?`}
          <br />
          {`This cannot be undone.`}
        </>}
        open={layoutToDelete !== undefined}
        okText="Delete"
        okColor="error"
        onOk={async () => {
          await deleteLayout(layoutToDelete as string)
          setLayoutToDelete(undefined)
        }}
        onCancel={() => setLayoutToDelete(undefined)}
      />
    </PageShell>
  )
}

export default SwitchPage

export const Head: HeadFC = () => <title>Switch · Smart Switches</title>
