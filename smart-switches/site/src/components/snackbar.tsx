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

// Radix scale steps 3 (subtle background) and 12 (high-contrast text) are designed to meet
// WCAG AA text contrast against each other in both light and dark mode. Solid step 9 fills
// with white text do not (amber especially), so use these instead.
const severityColors: Record<Severity, { background: string, color: string, border: string }> = {
  error: { background: "var(--red-3)", color: "var(--red-12)", border: "var(--red-7)" },
  success: { background: "var(--green-3)", color: "var(--green-12)", border: "var(--green-7)" },
  info: { background: "var(--blue-3)", color: "var(--blue-12)", border: "var(--blue-7)" },
  warning: { background: "var(--amber-3)", color: "var(--amber-12)", border: "var(--amber-7)" },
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
            background: severityColors[severity].background,
            color: severityColors[severity].color,
            border: `1px solid ${severityColors[severity].border}`,
            display: "flex",
            alignItems: "center",
            gap: 12,
          }}
        >
          <Toast.Description asChild>
            <Text size="2" style={{ flexGrow: 1, color: "inherit" }}>{message}</Text>
          </Toast.Description>
          <Toast.Close asChild>
            <IconButton size="1" variant="ghost" color="gray" aria-label="Dismiss" style={{ color: "inherit" }}>
              <Cross2Icon />
            </IconButton>
          </Toast.Close>
        </Toast.Root>
        <Toast.Viewport className="ToastViewport" />
      </Toast.Provider>
    </SnackbarContext.Provider>
  )
}
