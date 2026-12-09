import * as React from "react"
import { navigate } from "gatsby"
import { Flex, Text } from "@radix-ui/themes"

import PageShell, { homePath, layoutPath } from "../page-shell"
import NavRow from "../blocks/nav-row"
import NotFound from "../blocks/not-found"
import LayoutPicker from "../inputs/layout-picker"
import AreaPicker from "../inputs/area-picker"
import ConfirmModal from "../modals/confirm"
import { useConfig } from "../config-context"
import { useDocumentTitle } from "../../hooks/useDocumentTitle"
import { useSnackbar } from "../snackbar"
import { createApi } from "../../apiClient"
import type { Area } from "../../api"

const SwitchView: React.FC<{ switchName: string }> = ({ switchName }) => {
  const { config, loading, error, saveConfig } = useConfig()
  const snackbar = useSnackbar()
  useDocumentTitle(switchName)
  const [layoutToDelete, setLayoutToDelete] = React.useState<string | undefined>(undefined)

  const [areas, setAreas] = React.useState<Area[] | undefined>(undefined)

  React.useEffect(() => {
    createApi()
      .listAreas()
      .then(response => setAreas(response.areas ?? []))
      .catch(err => {
        console.error(err)
        snackbar.show(`Failed to load areas: ${String(err)}`, "error")
      })
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const sw = config?.switches[switchName]
  const layouts = Object.keys(sw?.layouts ?? {})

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

  const updateArea = async (areaId: string | undefined) => {
    try {
      await saveConfig({
        ...config,
        switches: { ...config?.switches, [switchName]: { layouts: {}, ...sw, areaId } },
      })
    } catch (err) {
      console.error(err)
      snackbar.show(`Failed to update area: ${String(err)}`, "error")
    }
  }

  if (loading || error || !sw) {
    return (
      <PageShell title={switchName || "Switch"} backTo={homePath()} backLabel="Back to switches">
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
      title={switchName}
      backTo={homePath()}
      backLabel="Back to switches"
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
      <Flex mb="4">
        <AreaPicker areas={areas} value={sw.areaId} onChange={updateArea} />
      </Flex>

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

export default SwitchView
