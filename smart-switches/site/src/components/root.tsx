import * as React from "react"
import { ThemeProvider, useColorScheme } from "@mui/material/styles"
import CssBaseline from "@mui/material/CssBaseline"

import theme from "../theme"
import { SnackbarProvider } from "./snackbar"
import { ConfigProvider } from "./config-context"

// static/ha-theme.js owns the light/dark choice (from Home Assistant, or the OS) and records it
// as a class on <html>. Feed that into MUI's color scheme so its palette follows along.
const ColorSchemeSync: React.FC = () => {
  const { setMode } = useColorScheme()

  React.useEffect(() => {
    const root = document.documentElement
    const sync = () => setMode(root.classList.contains("dark") ? "dark" : "light")
    sync()

    const observer = new MutationObserver(sync)
    observer.observe(root, { attributes: true, attributeFilter: ["class"] })
    return () => observer.disconnect()
  }, [setMode])

  return null
}

const Root: React.FC<{ children: React.ReactNode }> = ({ children }) => (
  // storageManager={null}: the mode comes from <html>, never from localStorage
  <ThemeProvider theme={theme} storageManager={null} disableTransitionOnChange>
    <CssBaseline enableColorScheme />
    <ColorSchemeSync />
    <SnackbarProvider>
      <ConfigProvider>
        {children}
      </ConfigProvider>
    </SnackbarProvider>
  </ThemeProvider>
)

export default Root
