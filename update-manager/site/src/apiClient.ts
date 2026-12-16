import {
  createConfiguration,
  DefaultApi,
  ServerConfiguration,
  Settings,
  Update,
  UpdateConfig,
  UpdateConfigInput,
} from "./api"

export type { Update, UpdateConfig }

// Cadences accepted by the API, shortest first (matches the OpenAPI enum)
export const CADENCES = ["1m", "15m", "30m", "1h", "3h", "6h", "1d", "2d", "7d"] as const
export type Cadence = (typeof CADENCES)[number]

// How long a version must have been available before it is installed
// automatically (matches the OpenAPI enum)
export const MIN_AGES = ["none", "6h", "1d", "3d", "7d", "14d"] as const
export type MinAge = (typeof MIN_AGES)[number]

// When an eligible update is installed (matches the OpenAPI enum): never,
// in the maintenance window, or as soon as it is eligible. Every automatic
// style still waits for the soak ("wait before installing") first.
export const INSTALL_STYLES = ["manual", "window", "immediate"] as const
export type InstallStyle = (typeof INSTALL_STYLES)[number]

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

// Per-entity settings; a missing field means "use the default".
export type EntityConfig = {
  cadence?: Cadence
  minAge?: MinAge
  installStyle?: InstallStyle
}

// Per-entity configs keyed by entity ID
export async function listConfigs(): Promise<Record<string, EntityConfig>> {
  const res = await client().listUpdateConfigs()
  const configs: Record<string, EntityConfig> = {}
  for (const c of res.update_configs ?? []) {
    configs[c.entity_id] = {
      cadence: c.refresh_cadence as Cadence | undefined,
      minAge: c.min_age as MinAge | undefined,
      installStyle: c.install_style as InstallStyle | undefined,
    }
  }

  return configs
}

// Global settings. The maintenance window is when eligible updates are
// installed: it opens at `maintenanceStart` ("HH:MM", the server's local time)
// and stays open for `maintenanceMinutes`. It cannot cross midnight.
export type Defaults = {
  cadence: Cadence
  minAge: MinAge
  installStyle: InstallStyle
  maintenanceStart: string
  maintenanceMinutes: number
}

export async function getDefaults(): Promise<Defaults> {
  const s = await client().getSettings()
  return {
    cadence: s.default_refresh_cadence as Cadence,
    minAge: s.default_min_age as MinAge,
    installStyle: s.default_install_style as InstallStyle,
    maintenanceStart: s.maintenance_start,
    maintenanceMinutes: s.maintenance_duration_minutes,
  }
}

export async function setDefaults(defaults: Defaults): Promise<void> {
  const settings = new Settings()
  settings.default_refresh_cadence = defaults.cadence as Settings["default_refresh_cadence"]
  settings.default_min_age = defaults.minAge as Settings["default_min_age"]
  settings.default_install_style = defaults.installStyle as Settings["default_install_style"]
  settings.maintenance_start = defaults.maintenanceStart
  settings.maintenance_duration_minutes = defaults.maintenanceMinutes
  await client().updateSettings(settings)
}

// Starts an update right away, ignoring the install style, soak and the maintenance window.
export async function installUpdate(entityId: string): Promise<void> {
  await client().installUpdateable(entityId)
}

// Saves an entity's config. A config that changes nothing (everything default) is deleted. `hadConfig` picks between create and update; the API
// has no upsert.
export async function saveConfig(entityId: string, config: EntityConfig, hadConfig: boolean): Promise<void> {
  const c = client()

  if (config.cadence === undefined && config.minAge === undefined && config.installStyle === undefined) {
    if (hadConfig) {
      await c.deleteUpdateConfig(entityId)
    }
    return
  }

  if (hadConfig) {
    await c.updateUpdateConfig(entityId, {
      refresh_cadence: config.cadence as UpdateConfigInput["refresh_cadence"],
      min_age: config.minAge as UpdateConfigInput["min_age"],
      install_style: config.installStyle as UpdateConfigInput["install_style"],
    })
    return
  }

  const cfg = new UpdateConfig()
  cfg.entity_id = entityId
  cfg.refresh_cadence = config.cadence as UpdateConfig["refresh_cadence"]
  cfg.min_age = config.minAge as UpdateConfig["min_age"]
  cfg.install_style = config.installStyle as UpdateConfig["install_style"]
  await c.createUpdateConfig(cfg)
}
