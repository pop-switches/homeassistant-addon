import * as React from "react"
import Menu from "@mui/material/Menu"
import MenuItem from "@mui/material/MenuItem"
import Table from "@mui/material/Table"
import TableBody from "@mui/material/TableBody"
import TableCell from "@mui/material/TableCell"
import TableHead from "@mui/material/TableHead"
import TableRow from "@mui/material/TableRow"
import ExpandLessIcon from "@mui/icons-material/ExpandLess"
import ExpandMoreIcon from "@mui/icons-material/ExpandMore"
import MoreVertIcon from "@mui/icons-material/MoreVert"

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

  // The row whose actions menu is open, and the button it is anchored to
  const [menu, setMenu] = React.useState<{ anchor: HTMLElement, uuid: string, name: string } | undefined>(undefined)

  const toggle = (key: string) =>
    setCollapsed(prev => {
      const next = new Set(prev)
      if (!next.delete(key)) next.add(key)
      return next
    })

  return (
  <>
  <Table className="config-table">
    <TableHead>
      <TableRow>
        <TableCell>Switch</TableCell>
        <TableCell>Layout</TableCell>
        <TableCell className="hide-narrow">Buttons configured</TableCell>
        <TableCell sx={{ width: 56 }}><span className="sr-only">Actions</span></TableCell>
      </TableRow>
    </TableHead>
    <TableBody>
      {groups.map(group => {
        const id = group.key || "__none__"
        const open = !collapsed.has(id)
        return (
        <React.Fragment key={id}>
          <TableRow className="config-group-header" onClick={() => toggle(id)} sx={{ cursor: "pointer" }}>
            <TableCell colSpan={COLUMNS}>
              <div className="config-group-toggle">
                <IconButton
                  aria-label={`${open ? "Collapse" : "Expand"} ${group.title}`}
                  aria-expanded={open}
                  onClick={e => { e.stopPropagation(); toggle(id) }}
                >
                  {open ? <ExpandLessIcon /> : <ExpandMoreIcon />}
                </IconButton>
                {group.title}
              </div>
            </TableCell>
          </TableRow>
          {open && group.rows.map(row => {
            const to = switchPath(row.uuid)
            return (
              <TableRow
                key={row.uuid}
                hover
                onClick={() => onOpen(row.uuid)}
                sx={{ cursor: "pointer" }}
              >
                <TableCell component="th" scope="row">
                  <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
                    <PopswitchIcon size={24} style={{ color: "var(--mui-palette-primary-main)" }} />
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
                </TableCell>
                <TableCell>{row.layoutVersion}</TableCell>
                <TableCell className="hide-narrow">{row.buttons}</TableCell>
                <TableCell onClick={e => e.stopPropagation()}>
                  <IconButton
                    aria-label={`Actions for ${row.name}`}
                    aria-haspopup="menu"
                    onClick={e => setMenu({ anchor: e.currentTarget, uuid: row.uuid, name: row.name })}
                  >
                    <MoreVertIcon />
                  </IconButton>
                </TableCell>
              </TableRow>
            )
          })}
        </React.Fragment>
        )
      })}
    </TableBody>
  </Table>
  <Menu
    open={menu !== undefined}
    anchorEl={menu?.anchor}
    onClose={() => setMenu(undefined)}
    anchorOrigin={{ vertical: "bottom", horizontal: "right" }}
    transformOrigin={{ vertical: "top", horizontal: "right" }}
  >
    <MenuItem
      sx={{ color: "error.main" }}
      onClick={() => {
        if (menu) onDelete(menu.uuid, menu.name)
        setMenu(undefined)
      }}
    >
      Delete switch
    </MenuItem>
  </Menu>
  </>
  )
}

export default SwitchesV2Table
