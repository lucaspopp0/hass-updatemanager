import type { Cadence, InstallStyle, MinAge } from "../apiClient"

export const CADENCE_LABELS: Record<Cadence, string> = {
  "1m": "every minute",
  "15m": "every 15 minutes",
  "30m": "every 30 minutes",
  "1h": "every hour",
  "3h": "every 3 hours",
  "6h": "every 6 hours",
  "1d": "every day",
  "2d": "every 2 days",
  "7d": "every 7 days",
}

export const MIN_AGE_LABELS: Record<MinAge, string> = {
  none: "install right away",
  "6h": "wait 6 hours",
  "1d": "wait 1 day",
  "3d": "wait 3 days",
  "7d": "wait 7 days",
  "14d": "wait 14 days",
}

export const INSTALL_STYLE_LABELS: Record<InstallStyle, string> = {
  manual: "Manual",
  window: "Automatic, in the maintenance window",
  immediate: "Automatic, as soon as possible",
}

export const INSTALL_STYLE_HELP: Record<InstallStyle, string> = {
  manual: "Never installed automatically. Use Update now to install it.",
  window: "Installed during the maintenance window once the wait is over.",
  immediate: "Installed as soon as the wait is over, even outside the maintenance window.",
}

// "2d 4h", "5h 10m", "12m"
export function formatRemaining(ms: number): string {
  const minutes = Math.max(1, Math.ceil(ms / 60000))
  const days = Math.floor(minutes / 1440)
  const hours = Math.floor((minutes % 1440) / 60)

  if (days > 0) return `${days}d ${hours}h`
  if (hours > 0) return `${hours}h ${minutes % 60}m`
  return `${minutes}m`
}

// "Today at 17:00", "Tomorrow at 17:00", "Fri, Dec 18 at 17:00"
export function formatScheduled(at: Date, now: Date = new Date()): string {
  const time = at.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
  const startOfDay = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime()
  const days = Math.round((startOfDay(at) - startOfDay(now)) / 86400000)

  if (days <= 0) return `Today at ${time}`
  if (days === 1) return `Tomorrow at ${time}`

  const date = at.toLocaleDateString([], { weekday: "short", month: "short", day: "numeric" })
  return `${date} at ${time}`
}
