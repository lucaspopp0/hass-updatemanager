import * as React from "react"
import type { HeadFC, PageProps } from "gatsby"
import { AppBar, Box, Tab, Tabs, Toolbar, Typography } from "@mui/material"

import AvailableUpdates from "../components/AvailableUpdates"
import SettingsPage from "../components/SettingsPage"

const TABS = [
  { id: "updates", label: "Available Updates" },
  { id: "settings", label: "Settings" },
] as const

type TabId = (typeof TABS)[number]["id"]

// The tab lives in the URL hash so it survives a reload and works the same
// behind Home Assistant's ingress path without extra pages.
const readTab = (): TabId => {
  const hash = typeof window === "undefined" ? "" : window.location.hash.slice(1)
  return TABS.find(t => t.id === hash)?.id ?? "updates"
}

const IndexPage: React.FC<PageProps> = () => {
  const [tab, setTab] = React.useState<TabId>("updates")

  React.useEffect(() => {
    setTab(readTab())
    const onHashChange = () => setTab(readTab())
    window.addEventListener("hashchange", onHashChange)
    return () => window.removeEventListener("hashchange", onHashChange)
  }, [])

  const select = (_: React.SyntheticEvent, id: TabId) => {
    window.location.hash = id
    setTab(id)
  }

  return (
    <>
      <AppBar position="static" color="default" elevation={0} sx={{ borderBottom: 1, borderColor: "divider" }}>
        <Toolbar sx={{ gap: 4, flexWrap: "wrap" }}>
          <Typography variant="h6" component="h1" noWrap>
            Update Manager
          </Typography>
          <Tabs value={tab} onChange={select} aria-label="Navigation" sx={{ alignSelf: "flex-end" }}>
            {TABS.map(t => (
              <Tab key={t.id} value={t.id} label={t.label} />
            ))}
          </Tabs>
        </Toolbar>
      </AppBar>
      <Box component="main" sx={{ p: 3 }}>
        {tab === "updates" ? <AvailableUpdates /> : <SettingsPage />}
      </Box>
    </>
  )
}

export default IndexPage

export const Head: HeadFC = () => <title>Update Manager</title>
