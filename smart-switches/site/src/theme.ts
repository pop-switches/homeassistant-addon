import { createTheme } from "@mui/material/styles"

// Prefer the platform's native UI font, falling back to common sans-serif fonts
const systemFontStack = [
  "system-ui",
  "-apple-system",
  "BlinkMacSystemFont",
  '"Segoe UI"',
  "Roboto",
  '"Helvetica Neue"',
  "Arial",
  "sans-serif",
  '"Apple Color Emoji"',
  '"Segoe UI Emoji"',
].join(",")

const theme = createTheme({
  // Expose the palette as --mui-* CSS variables. The light/dark scheme is chosen
  // by the data-mui-color-scheme attribute on <html>, which static/ha-theme.js
  // sets from Home Assistant (or prefers-color-scheme when standalone), before
  // first paint. ha-theme.css maps HA's theme variables onto the palette.
  cssVariables: {
    colorSchemeSelector: "data",
  },
  colorSchemes: {
    light: {
      palette: {
        primary: {
          main: "#1677ff",
        },
      },
    },
    dark: {
      palette: {
        primary: {
          main: "#4096ff",
        },
      },
    },
  },
  typography: {
    fontFamily: systemFontStack,
  },
})

export default theme
