// Hand-written client for the endpoints in server/spec/openapi.yaml

export type Update = {
  entityId: string
  name: string
  installedVersion: string
  latestVersion: string
}

// Defined by Gatsby's webpack config; the placeholder is swapped for the Home
// Assistant ingress path when files are served (nothing for direct access).
declare const __PATH_PREFIX__: string | undefined

export function apiBaseUrl(): string {
  if (typeof window === "undefined") {
    // Gatsby server-side rendering; no requests are made during the build
    return ""
  }

  const prefix = typeof __PATH_PREFIX__ !== "undefined" ? __PATH_PREFIX__ : ""
  return window.location.origin + prefix.replace(/\/$/, "")
}

export async function listUpdates(): Promise<Update[]> {
  const res = await fetch(`${apiBaseUrl()}/api/updateables`)
  if (!res.ok) {
    throw new Error(`Request failed: ${res.status}`)
  }

  const body = await res.json()
  return body.updates
}
