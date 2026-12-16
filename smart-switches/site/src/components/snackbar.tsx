import * as React from "react"
import Alert from "@mui/material/Alert"
import Snackbar from "@mui/material/Snackbar"

type Severity = "error" | "success" | "info" | "warning"

type SnackbarContextValue = {
  show: (message: string, severity?: Severity) => void,
}

const SnackbarContext = React.createContext<SnackbarContextValue>({
  show: () => {},
})

export const useSnackbar = () => React.useContext(SnackbarContext)

export const SnackbarProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [open, setOpen] = React.useState(false)
  const [message, setMessage] = React.useState("")
  const [severity, setSeverity] = React.useState<Severity>("info")

  const show = React.useCallback((text: string, level: Severity = "info") => {
    setMessage(text)
    setSeverity(level)
    setOpen(true)
  }, [])

  const value = React.useMemo(() => ({ show }), [show])

  const close = (_: unknown, reason?: string) => {
    // A click elsewhere on the page shouldn't dismiss it
    if (reason === "clickaway") return
    setOpen(false)
  }

  return (
    <SnackbarContext.Provider value={value}>
      {children}
      <Snackbar open={open} autoHideDuration={6000} onClose={close} anchorOrigin={{ vertical: "bottom", horizontal: "center" }}>
        <Alert severity={severity} variant="standard" onClose={close} sx={{ width: "min(480px, calc(100vw - 32px))", boxShadow: 6 }}>
          {message}
        </Alert>
      </Snackbar>
    </SnackbarContext.Provider>
  )
}
