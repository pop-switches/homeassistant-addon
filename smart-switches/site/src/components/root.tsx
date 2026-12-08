import * as React from "react"
import { Theme } from "@radix-ui/themes"
import { SnackbarProvider } from "./snackbar"
import { ConfigProvider } from "./config-context"

// appearance="inherit" lets the light/dark class on <html> (set by gatsby-ssr.tsx) drive the scheme
const Root: React.FC<{ children: React.ReactNode }> = ({ children }) => (
  <Theme accentColor="blue" grayColor="slate" appearance="inherit">
    <SnackbarProvider>
      <ConfigProvider>
        {children}
      </ConfigProvider>
    </SnackbarProvider>
  </Theme>
)

export default Root
