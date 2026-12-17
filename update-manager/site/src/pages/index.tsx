import * as React from "react"
import type { HeadFC, PageProps } from "gatsby"
import { AppBar, Badge, Box, Tab, Tabs, Toolbar, Typography } from "@mui/material"

import AvailableUpdates from "../components/AvailableUpdates"
import { useUpdates } from "../components/useUpdates"
import SettingsPage, { type SettingsSection } from "../components/SettingsPage"

const TABS = [
  { id: "updates", label: "Available Updates" },
  { id: "settings", label: "Settings" },
] as const

type TabId = (typeof TABS)[number]["id"]

// The tab lives in the URL hash so it survives a reload and works the same
// behind Home Assistant's ingress path without extra pages.
// Settings has sub-sections, addressed as "#settings/install" and "#settings/check".
const readHash = (): { tab: TabId; section: SettingsSection } => {
  const hash = typeof window === "undefined" ? "" : window.location.hash.slice(1)
  const [id, sub] = hash.split("/")
  return {
    tab: TABS.find(t => t.id === id)?.id ?? "updates",
    section: sub === "check" ? "check" : "install",
  }
}

const IndexPage: React.FC<PageProps> = () => {
  const [tab, setTab] = React.useState<TabId>("updates")
  const [section, setSection] = React.useState<SettingsSection>("install")
  const { updates, error, reload } = useUpdates()
  const count = updates?.length ?? 0

  React.useEffect(() => {
    const sync = () => {
      const h = readHash()
      setTab(h.tab)
      setSection(h.section)
    }
    sync()
    const onHashChange = sync
    window.addEventListener("hashchange", onHashChange)
    return () => window.removeEventListener("hashchange", onHashChange)
  }, [])

  const select = (_: React.SyntheticEvent, id: TabId) => {
    window.location.hash = id === "settings" ? `settings/${section}` : id
    setTab(id)
  }

  const selectSection = (next: SettingsSection) => {
    window.location.hash = `settings/${next}`
    setSection(next)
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
              <Tab
                key={t.id}
                value={t.id}
                label={
                  t.id === "updates" ? (
                    <Box sx={{ display: "flex", alignItems: "center", gap: 1.5 }}>
                      {t.label}
                      {/* Rendered inline (not overlaid) because Tab clips overflowing content */}
                      {count > 0 && (
                        <Badge
                          badgeContent={count}
                          color="primary"
                          max={99}
                          sx={{ "& .MuiBadge-badge": { position: "static", transform: "none" } }}
                        />
                      )}
                    </Box>
                  ) : (
                    t.label
                  )
                }
                aria-label={t.id === "updates" && count > 0 ? `${t.label}, ${count} available` : undefined}
              />
            ))}
          </Tabs>
        </Toolbar>
      </AppBar>
      <Box component="main" sx={{ p: 3 }}>
        {tab === "updates" ? <AvailableUpdates updates={updates} error={error} load={reload} /> : <SettingsPage section={section} onSectionChange={selectSection} />}
      </Box>
    </>
  )
}

export default IndexPage

export const Head: HeadFC = () => <title>Update Manager</title>
