import { createTheme } from "@mui/material/styles"

// Material UI theme. Colors are the stock MUI palette; when running inside Home Assistant,
// ha-theme.css overrides the resulting `--mui-palette-*` CSS variables with HA's own colors
// (copied onto <html> by static/ha-theme.js). `colorSchemeSelector: "class"` makes the
// light/dark palettes follow the `light`/`dark` class that script puts on <html>.
const theme = createTheme({
  cssVariables: { colorSchemeSelector: "class" },
  colorSchemes: { light: true, dark: true },
  shape: { borderRadius: 8 },
  typography: {
    fontFamily: [
      "Roboto", "system-ui", "-apple-system", "BlinkMacSystemFont", '"Segoe UI"',
      '"Helvetica Neue"', "Arial", "sans-serif", '"Apple Color Emoji"', '"Segoe UI Emoji"',
    ].join(","),
    button: { textTransform: "none" },
  },
  // Home Assistant style: fully rounded buttons, large rounded dialogs
  components: {
    MuiButton: { styleOverrides: { root: { borderRadius: 9999 } } },
    MuiDialog: { styleOverrides: { paper: { borderRadius: 28 } } },
    MuiDialogTitle: { styleOverrides: { root: { padding: "24px 24px 12px" } } },
    MuiDialogContent: { styleOverrides: { root: { padding: "8px 24px 16px" } } },
    MuiDialogActions: { styleOverrides: { root: { padding: "8px 24px 24px", gap: 8 } } },
  },
})

export default theme
