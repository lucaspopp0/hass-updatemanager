import * as React from "react"
import { Theme } from "@radix-ui/themes"

// appearance="inherit" lets the light/dark class on <html> (set by static/ha-theme.js) drive the scheme
const Root: React.FC<{ children: React.ReactNode }> = ({ children }) => (
  <Theme accentColor="blue" grayColor="slate" appearance="inherit">
    {children}
  </Theme>
)

export default Root
