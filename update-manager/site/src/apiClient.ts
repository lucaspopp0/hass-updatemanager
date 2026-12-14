import {
  createConfiguration,
  DefaultApi,
  ServerConfiguration,
  Settings,
  Update,
  UpdateConfig,
  UpdateConfigInput,
} from "@update-manager/server"

export type { Update, UpdateConfig }

// Cadences accepted by the API, shortest first (matches the OpenAPI enum)
export const CADENCES = ["1m", "15m", "30m", "1h", "3h", "6h", "1d", "2d", "7d"] as const
export type Cadence = (typeof CADENCES)[number]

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

let api: DefaultApi | undefined

function client(): DefaultApi {
  if (!api) {
    api = new DefaultApi(createConfiguration({ baseServer: new ServerConfiguration(apiBaseUrl(), {}) }))
  }

  return api
}

export async function listUpdates(): Promise<Update[]> {
  return (await client().listUpdateables()).updates ?? []
}

// Per-entity overrides keyed by entity ID
export async function listOverrides(): Promise<Record<string, Cadence>> {
  const res = await client().listUpdateConfigs()
  const overrides: Record<string, Cadence> = {}
  for (const c of res.update_configs ?? []) {
    overrides[c.entity_id] = c.refresh_cadence as Cadence
  }

  return overrides
}

export async function getDefaultCadence(): Promise<Cadence> {
  return (await client().getSettings()).default_refresh_cadence as Cadence
}

export async function setDefaultCadence(cadence: Cadence): Promise<void> {
  const settings = new Settings()
  settings.default_refresh_cadence = cadence as Settings["default_refresh_cadence"]
  await client().updateSettings(settings)
}

// Sets an entity's cadence override, or clears it when cadence is null.
// `hadOverride` picks between create and update; the API has no upsert.
export async function setOverride(entityId: string, cadence: Cadence | null, hadOverride: boolean): Promise<void> {
  const c = client()

  if (cadence === null) {
    if (hadOverride) {
      await c.deleteUpdateConfig(entityId)
    }
    return
  }

  if (hadOverride) {
    await c.updateUpdateConfig(entityId, { refresh_cadence: cadence as UpdateConfigInput["refresh_cadence"] })
    return
  }

  const cfg = new UpdateConfig()
  cfg.entity_id = entityId
  cfg.refresh_cadence = cadence as UpdateConfig["refresh_cadence"]
  await c.createUpdateConfig(cfg)
}
