import * as React from "react"
import { DropdownMenu, IconButton as RadixIconButton, Table } from "@radix-ui/themes"
import { ChevronDownIcon, ChevronUpIcon, DotsVerticalIcon } from "@radix-ui/react-icons"

import type { SwitchGroup } from "../../lib/switches-v2"
import { switchPath } from "../page-shell"
import IconButton from "../inputs/icon-button"
import PopswitchIcon from "../popswitch-icon"

export type SwitchesV2TableProps = {
  groups: SwitchGroup[]
  onOpen: (uuid: string) => void
  onDelete: (uuid: string, name: string) => void
}

const COLUMNS = 4

// Switches grouped under collapsible area header rows, like Home Assistant's grouped data
// tables. Clicking a row opens the switch dialog; actions live in the trailing menu.
const SwitchesV2Table: React.FC<SwitchesV2TableProps> = ({ groups, onOpen, onDelete }) => {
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
            const to = switchPath(row.uuid)
            return (
              <Table.Row
                key={row.uuid}
                onClick={() => onOpen(row.uuid)}
                style={{ cursor: "pointer" }}
                className="row-clickable"
              >
                <Table.RowHeaderCell>
                  <div style={{ display: "flex", alignItems: "center", gap: "var(--space-3)" }}>
                    <PopswitchIcon size={24} style={{ color: "var(--accent-9)" }} />
                    <a
                      href={to}
                      onClick={e => {
                        // Plain clicks open the dialog; modified clicks keep the link behaviour
                        if (e.metaKey || e.ctrlKey || e.shiftKey || e.button !== 0) return
                        e.preventDefault()
                        e.stopPropagation()
                        onOpen(row.uuid)
                      }}
                      style={{ color: "inherit", textDecoration: "none" }}>
                      {row.name}
                    </a>
                  </div>
                </Table.RowHeaderCell>
                <Table.Cell>{row.layoutVersion}</Table.Cell>
                <Table.Cell className="hide-narrow">{row.buttons}</Table.Cell>
                <Table.Cell onClick={e => e.stopPropagation()} style={{ verticalAlign: "middle" }}>
                  <DropdownMenu.Root>
                    <DropdownMenu.Trigger>
                      <RadixIconButton variant="ghost" color="gray" aria-label={`Actions for ${row.name}`}>
                        <DotsVerticalIcon />
                      </RadixIconButton>
                    </DropdownMenu.Trigger>
                    <DropdownMenu.Content align="end">
                      <DropdownMenu.Item color="red" onSelect={() => onDelete(row.uuid, row.name)}>
                        Delete switch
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

export default SwitchesV2Table
