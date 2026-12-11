import * as React from "react"
import { Link as GatsbyLink, navigate } from "gatsby"
import { DropdownMenu, IconButton as RadixIconButton, Table, Text } from "@radix-ui/themes"
import { ChevronDownIcon, ChevronUpIcon, DotsVerticalIcon } from "@radix-ui/react-icons"

import type { ConfigGroup } from "../../lib/configurations"
import { layoutPath } from "../page-shell"
import IconButton from "../inputs/icon-button"
import PopswitchIcon from "../popswitch-icon"

export type ConfigurationsTableProps = {
  groups: ConfigGroup[]
  onDeleteLayout: (switchName: string, layoutName: string) => void
  onDeleteSwitch: (switchName: string) => void
}

const COLUMNS = 4

// Configurations (switch + layout) grouped under collapsible area header rows, like Home
// Assistant's grouped data tables. Clicking a row opens the layout editor; actions live in the
// trailing menu.
const ConfigurationsTable: React.FC<ConfigurationsTableProps> = ({ groups, onDeleteLayout, onDeleteSwitch }) => {
  const [collapsed, setCollapsed] = React.useState<Set<string>>(new Set())

  const toggle = (key: string) =>
    setCollapsed(prev => {
      const next = new Set(prev)
      if (!next.delete(key)) next.add(key)
      return next
    })

  return (
  <Table.Root variant="ghost" className="config-table">
    <Table.Header>
      <Table.Row>
        <Table.ColumnHeaderCell>Switch</Table.ColumnHeaderCell>
        <Table.ColumnHeaderCell>Layout</Table.ColumnHeaderCell>
        <Table.ColumnHeaderCell className="hide-narrow">Buttons configured</Table.ColumnHeaderCell>
        <Table.ColumnHeaderCell style={{ width: 56 }}><span className="sr-only">Actions</span></Table.ColumnHeaderCell>
      </Table.Row>
    </Table.Header>
    <Table.Body>
      {groups.map(group => {
        const id = group.key || "__none__"
        const open = !collapsed.has(id)
        return (
        <React.Fragment key={id}>
          <Table.Row className="config-group-header" onClick={() => toggle(id)} style={{ cursor: "pointer" }}>
            <Table.Cell colSpan={COLUMNS}>
              <div className="config-group-toggle">
                <IconButton
                  aria-label={`${open ? "Collapse" : "Expand"} ${group.title}`}
                  aria-expanded={open}
                  onClick={e => { e.stopPropagation(); toggle(id) }}
                >
                  {open ? <ChevronUpIcon /> : <ChevronDownIcon />}
                </IconButton>
                {group.title}
              </div>
            </Table.Cell>
          </Table.Row>
          {open && group.rows.map(row => {
            const { switchName, layoutName } = row
            const to = layoutName ? layoutPath(switchName, layoutName) : undefined
            return (
              <Table.Row
                key={`${switchName}/${layoutName ?? ""}`}
                onClick={to ? () => navigate(to) : undefined}
                style={{ cursor: to ? "pointer" : "default" }}
                className={to ? "row-clickable" : undefined}
              >
                <Table.RowHeaderCell>
                  <div style={{ display: "flex", alignItems: "center", gap: "var(--space-3)" }}>
                    <PopswitchIcon size={24} style={{ color: "var(--accent-9)" }} />
                    {to ? (
                      <GatsbyLink to={to} onClick={e => e.stopPropagation()} style={{ color: "inherit", textDecoration: "none" }}>
                        {switchName}
                      </GatsbyLink>
                    ) : switchName}
                  </div>
                </Table.RowHeaderCell>
                <Table.Cell>
                  {layoutName ?? <Text color="gray">No layouts</Text>}
                </Table.Cell>
                <Table.Cell className="hide-narrow">{layoutName ? row.buttons : ""}</Table.Cell>
                <Table.Cell onClick={e => e.stopPropagation()} style={{ verticalAlign: "middle" }}>
                  <DropdownMenu.Root>
                    <DropdownMenu.Trigger>
                      <RadixIconButton variant="ghost" color="gray" aria-label={`Actions for ${switchName}${layoutName ? ` ${layoutName}` : ""}`}>
                        <DotsVerticalIcon />
                      </RadixIconButton>
                    </DropdownMenu.Trigger>
                    <DropdownMenu.Content align="end">
                      <DropdownMenu.Item
                        color="red"
                        onSelect={() => layoutName ? onDeleteLayout(switchName, layoutName) : onDeleteSwitch(switchName)}
                      >
                        {layoutName ? "Delete layout" : "Delete switch"}
                      </DropdownMenu.Item>
                    </DropdownMenu.Content>
                  </DropdownMenu.Root>
                </Table.Cell>
              </Table.Row>
            )
          })}
        </React.Fragment>
        )
      })}
    </Table.Body>
  </Table.Root>
  )
}

export default ConfigurationsTable
