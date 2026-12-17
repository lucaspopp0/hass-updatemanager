import * as React from "react"

import { listUpdates, Update } from "../apiClient"

// The list is polled rather than streamed: Home Assistant ingress proxies plain
// requests reliably, and the installs we show take seconds to minutes.
// Poll quickly while something installs, and slowly otherwise so installs
// started elsewhere (HA, the auto-installer) show up without a reload.
const POLL_INSTALLING_MS = 2000
const POLL_IDLE_MS = 30000

// Shared by the tab bar (for the count badge) and the Available Updates tab
export function useUpdates() {
  const [updates, setUpdates] = React.useState<Update[] | null>(null)
  const [error, setError] = React.useState<string | null>(null)

  const load = React.useCallback(() => {
    listUpdates()
      .then(all => {
        setUpdates(all.filter(u => u.updateAvailable || u.inProgress))
        setError(null)
      })
      .catch(err => setError(String(err)))
  }, [])

  React.useEffect(load, [load])

  const installing = updates?.some(u => u.inProgress) ?? false
  React.useEffect(() => {
    const timer = setInterval(load, installing ? POLL_INSTALLING_MS : POLL_IDLE_MS)
    return () => clearInterval(timer)
  }, [installing, load])

  return { updates, error, reload: load }
}
