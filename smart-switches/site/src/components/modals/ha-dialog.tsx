import * as React from "react"
import ArrowBackIcon from "@mui/icons-material/ArrowBack"
import CloseIcon from "@mui/icons-material/Close"
import Box from "@mui/material/Box"
import Dialog from "@mui/material/Dialog"
import DialogActions from "@mui/material/DialogActions"
import DialogContent from "@mui/material/DialogContent"
import DialogTitle from "@mui/material/DialogTitle"
import IconButton from "@mui/material/IconButton"
import Typography from "@mui/material/Typography"
import type { DialogProps } from "@mui/material/Dialog"

export type HaDialogProps = {
  open: boolean
  title: React.ReactNode
  // Small text above the title giving context, like Home Assistant's dialogs
  supertitle?: React.ReactNode
  // Called by the header button and, unless `onDismiss` is given, by Escape/backdrop clicks
  onClose: () => void
  // Override what Escape/backdrop clicks do (e.g. protect unsaved edits)
  onDismiss?: (reason: "backdropClick" | "escapeKeyDown") => void
  // "close" shows an X, "back" an arrow (for stepping out of an editing view)
  headerIcon?: "close" | "back"
  // Locks the header button and dismissal while something is in flight
  busy?: boolean
  // Footer buttons, right-aligned
  actions?: React.ReactNode
  // Wraps header, content and actions in a <form> that calls this on submit
  onSubmit?: (event: React.FormEvent) => void
  // Content width in px (default: the "xs" breakpoint)
  width?: number
  role?: "dialog" | "alertdialog"
  titleId?: string
  children?: React.ReactNode
  slotProps?: DialogProps["slotProps"]
}

// A dialog in the style of Home Assistant's: close/back button in the title, a small
// supertitle above the title, rounded corners and rounded footer buttons (via the theme).
const HaDialog: React.FC<HaDialogProps> = ({
  open, title, supertitle, onClose, onDismiss, headerIcon = "close", busy, actions,
  onSubmit, width, role, titleId = "ha-dialog-title", children, slotProps,
}) => {
  const body = (
    <>
      <DialogTitle component="div" sx={{ display: "flex", alignItems: "center", gap: 1, py: 1.5, pl: 1.5 }}>
        <IconButton
          aria-label={headerIcon === "back" ? "Back" : "Close"}
          edge="start"
          disabled={busy}
          onClick={onClose}
        >
          {headerIcon === "back" ? <ArrowBackIcon /> : <CloseIcon />}
        </IconButton>
        <Box sx={{ minWidth: 0 }}>
          {supertitle && (
            <Typography variant="caption" color="text.secondary" component="div" noWrap>
              {supertitle}
            </Typography>
          )}
          <Typography id={titleId} variant="h6" component="h2" noWrap sx={{ lineHeight: 1.2 }}>
            {title}
          </Typography>
        </Box>
      </DialogTitle>
      <DialogContent>{children}</DialogContent>
      {actions && <DialogActions>{actions}</DialogActions>}
    </>
  )

  return (
    <Dialog
      open={open}
      fullWidth
      maxWidth={width ? false : "xs"}
      role={role}
      aria-labelledby={titleId}
      slotProps={{
        ...slotProps,
        paper: { ...(width ? { sx: { maxWidth: width } } : {}), ...(slotProps?.paper as object) },
      }}
      onClose={(_, reason) => {
        if (busy) return
        if (onDismiss) onDismiss(reason)
        else onClose()
      }}
    >
      {onSubmit ? <form onSubmit={onSubmit} noValidate>{body}</form> : body}
    </Dialog>
  )
}

export default HaDialog
