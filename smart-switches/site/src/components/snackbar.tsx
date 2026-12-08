import * as React from "react"
import * as Toast from "@radix-ui/react-toast"
import { Cross2Icon } from "@radix-ui/react-icons"
import { IconButton, Text } from "@radix-ui/themes"

type Severity = "error" | "success" | "info" | "warning"

type SnackbarContextValue = {
  show: (message: string, severity?: Severity) => void,
}

const SnackbarContext = React.createContext<SnackbarContextValue>({
  show: () => {},
})

export const useSnackbar = () => React.useContext(SnackbarContext)

const severityColor: Record<Severity, string> = {
  error: "var(--red-9)",
  success: "var(--green-9)",
  info: "var(--blue-9)",
  warning: "var(--amber-9)",
}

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

  return (
    <SnackbarContext.Provider value={value}>
      <Toast.Provider duration={6000} swipeDirection="down">
        {children}
        <Toast.Root
          className="ToastRoot"
          open={open}
          onOpenChange={setOpen}
          style={{
            background: severityColor[severity],
            display: "flex",
            alignItems: "center",
            gap: 12,
          }}
        >
          <Toast.Description asChild>
            <Text size="2" style={{ flexGrow: 1, color: "white" }}>{message}</Text>
          </Toast.Description>
          <Toast.Close asChild>
            <IconButton size="1" variant="ghost" highContrast aria-label="Dismiss" style={{ color: "white" }}>
              <Cross2Icon />
            </IconButton>
          </Toast.Close>
        </Toast.Root>
        <Toast.Viewport className="ToastViewport" />
      </Toast.Provider>
    </SnackbarContext.Provider>
  )
}
