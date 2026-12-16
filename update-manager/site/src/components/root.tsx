import * as React from "react"
import { createTheme, CssBaseline, ThemeProvider } from "@mui/material"

// Colors are overridden from Home Assistant's variables in ha-theme.css; these
// themes only pick the stock light/dark fallbacks.
const makeTheme = (mode: "light" | "dark") =>
  createTheme({
    cssVariables: true,
    palette: { mode },
    typography: { fontFamily: "Roboto, system-ui, -apple-system, \"Segoe UI\", sans-serif" },
  })

const themes = { light: makeTheme("light"), dark: makeTheme("dark") }

// static/ha-theme.js puts the light/dark class (from Home Assistant, or the OS) on <html>
const readMode = (): "light" | "dark" =>
  typeof document !== "undefined" && document.documentElement.classList.contains("dark") ? "dark" : "light"

const Root: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [mode, setMode] = React.useState<"light" | "dark">("light")

  React.useEffect(() => {
    setMode(readMode())
    const observer = new MutationObserver(() => setMode(readMode()))
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] })
    return () => observer.disconnect()
  }, [])

  return (
    <ThemeProvider theme={themes[mode]}>
      <CssBaseline enableColorScheme />
      {children}
    </ThemeProvider>
  )
}

export default Root
