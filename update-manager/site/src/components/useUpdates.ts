import * as React from "react"

import { listUpdates, Update } from "../apiClient"

// How often the list refreshes while an install is running
const POLL_MS = 5000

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
    if (!installing) return
    const timer = setInterval(load, POLL_MS)
    return () => clearInterval(timer)
  }, [installing, load])

  return { updates, error, reload: load }
}
