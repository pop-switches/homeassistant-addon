import * as React from "react"
import { Link as GatsbyLink, navigate } from "gatsby"
import { DropdownMenu, IconButton, Table, Text } from "@radix-ui/themes"
import { DotsVerticalIcon } from "@radix-ui/react-icons"

import type { ConfigGroup } from "../../lib/configurations"
import { layoutPath } from "../page-shell"

export type ConfigurationsTableProps = {
  groups: ConfigGroup[]
  onDeleteLayout: (switchName: string, layoutName: string) => void
  onDeleteSwitch: (switchName: string) => void
}

const COLUMNS = 4

// Configurations (switch + layout) grouped under area header rows, like Home Assistant's grouped
// data tables. Clicking a row opens the layout editor; actions live in the trailing menu.
const ConfigurationsTable: React.FC<ConfigurationsTableProps> = ({ groups, onDeleteLayout, onDeleteSwitch }) => (
  <Table.Root variant="surface">
    <Table.Header>
      <Table.Row>
        <Table.ColumnHeaderCell>Switch</Table.ColumnHeaderCell>
        <Table.ColumnHeaderCell>Layout</Table.ColumnHeaderCell>
        <Table.ColumnHeaderCell className="hide-narrow">Buttons configured</Table.ColumnHeaderCell>
        <Table.ColumnHeaderCell style={{ width: 1 }}><span className="sr-only">Actions</span></Table.ColumnHeaderCell>
      </Table.Row>
    </Table.Header>
    <Table.Body>
      {groups.map(group => (
        <React.Fragment key={group.key || "__none__"}>
          <Table.Row style={{ background: "var(--gray-a3)" }}>
            <Table.Cell colSpan={COLUMNS}>
              <Text size="2" weight="medium" color="gray">{group.title}</Text>
            </Table.Cell>
          </Table.Row>
          {group.rows.map(row => {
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
                  {to ? (
                    <GatsbyLink to={to} onClick={e => e.stopPropagation()} style={{ color: "inherit", textDecoration: "none" }}>
                      {switchName}
                    </GatsbyLink>
                  ) : switchName}
                </Table.RowHeaderCell>
                <Table.Cell>
                  {layoutName ?? <Text color="gray">No layouts</Text>}
                </Table.Cell>
                <Table.Cell className="hide-narrow">{layoutName ? row.buttons : ""}</Table.Cell>
                <Table.Cell onClick={e => e.stopPropagation()} style={{ verticalAlign: "middle" }}>
                  <DropdownMenu.Root>
                    <DropdownMenu.Trigger>
                      <IconButton variant="ghost" color="gray" aria-label={`Actions for ${switchName}${layoutName ? ` ${layoutName}` : ""}`}>
                        <DotsVerticalIcon />
                      </IconButton>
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
      ))}
    </Table.Body>
  </Table.Root>
)

export default ConfigurationsTable
