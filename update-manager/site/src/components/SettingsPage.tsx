import * as React from "react"
import {
  Alert,
  Box,
  Button,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogContentText,
  DialogTitle,
  Divider,
  FormControl,
  FormHelperText,
  IconButton,
  InputLabel,
  MenuItem,
  Paper,
  Select,
  Menu,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Tab,
  Tabs,
  Typography,
} from "@mui/material"
import AddIcon from "@mui/icons-material/Add"
import EditIcon from "@mui/icons-material/Edit"

import {
  Cadence,
  CADENCES,
  Defaults,
  EntityConfig,
  INSTALL_STYLES,
  InstallStyle,
  getDefaults,
  listConfigs,
  listUpdates,
  MinAge,
  MIN_AGES,
  saveConfig,
  setDefaults,
  Update,
} from "../apiClient"
import { CADENCE_LABELS, INSTALL_STYLE_HELP, INSTALL_STYLE_LABELS, MIN_AGE_LABELS } from "./labels"

const USE_DEFAULT = "default"

const DURATIONS = [30, 60, 120, 180, 240, 360, 480]

function durationLabel(minutes: number): string {
  const h = Math.floor(minutes / 60)
  const m = minutes % 60
  return [h > 0 ? `${h} hour${h === 1 ? "" : "s"}` : "", m > 0 ? `${m} minutes` : ""].filter(Boolean).join(" ")
}

// Select needs its MenuItems as direct children, so these return arrays, not fragments
function minAgeItems() {
  return MIN_AGES.map(m => (
    <MenuItem key={m} value={m}>
      {m} ({MIN_AGE_LABELS[m]})
    </MenuItem>
  ))
}

// Select needs its MenuItems as direct children, so these return arrays, not fragments
function cadenceItems() {
  return CADENCES.map(c => (
    <MenuItem key={c} value={c}>
      {c} ({CADENCE_LABELS[c]})
    </MenuItem>
  ))
}

// Select needs its MenuItems as direct children, so these return arrays, not fragments
function installStyleItems() {
  return INSTALL_STYLES.map(m => (
    <MenuItem key={m} value={m}>
      {INSTALL_STYLE_LABELS[m]}
    </MenuItem>
  ))
}

type Section = "install" | "check"
export type SettingsSection = Section

// Whether a config overrides any of the defaults that the given section edits
function hasOverride(section: Section, config: EntityConfig | undefined): boolean {
  if (!config) return false
  return section === "check" ? config.cadence !== undefined : config.minAge !== undefined || config.installStyle !== undefined
}

type EditDialogProps = {
  section: Section
  update: Update | null
  config: EntityConfig | undefined
  defaults: Defaults
  onClose: () => void
  onSaved: () => void
}

const EditDialog: React.FC<EditDialogProps> = ({ section, update, config, defaults, onClose, onSaved }) => {
  const [cadence, setCadence] = React.useState<string>(USE_DEFAULT)
  const [minAge, setMinAge] = React.useState<string>(USE_DEFAULT)
  const [installStyle, setInstallStyle] = React.useState<string>(USE_DEFAULT)
  const [saving, setSaving] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  React.useEffect(() => {
    setCadence(config?.cadence ?? USE_DEFAULT)
    setMinAge(config?.minAge ?? USE_DEFAULT)
    setInstallStyle(config?.installStyle ?? USE_DEFAULT)
    setError(null)
  }, [update, config])

  // Removing the override is saving with every field of this section back at its default
  const save = async (remove = false) => {
    if (!update) return

    setSaving(true)
    setError(null)

    const pick = <T extends string>(v: string): T | undefined => (remove || v === USE_DEFAULT ? undefined : (v as T))

    try {
      // The API replaces the whole config, so the fields this section doesn't edit are carried over unchanged
      await saveConfig(
        update.entityId,
        section === "check"
          ? { ...config, cadence: pick<Cadence>(cadence) }
          : { ...config, minAge: pick<MinAge>(minAge), installStyle: pick<InstallStyle>(installStyle) },
        config !== undefined,
      )
      onSaved()
      onClose()
    } catch (err) {
      setError(String(err))
    } finally {
      setSaving(false)
    }
  }

  return (
    <Dialog open={update !== null} onClose={onClose} fullWidth maxWidth="xs">
      <DialogTitle>{update?.name || update?.entityId}</DialogTitle>
      <DialogContent>
        <DialogContentText sx={{ mb: 3 }}>
          {section === "check" ? "How often to check for updates." : "When to install updates automatically."}
        </DialogContentText>

        <Stack spacing={3}>
          {section === "check" && (
            <FormControl fullWidth>
              <InputLabel id="edit-cadence-label">Check frequency</InputLabel>
              <Select labelId="edit-cadence-label" label="Check frequency" value={cadence} onChange={e => setCadence(e.target.value)}>
                <MenuItem value={USE_DEFAULT}>Use default ({defaults.cadence})</MenuItem>
                <Divider />
                {cadenceItems()}
              </Select>
            </FormControl>
          )}

          {section === "install" && (
            <FormControl fullWidth>
              <InputLabel id="edit-min-age-label">Wait before installing</InputLabel>
              <Select labelId="edit-min-age-label" label="Wait before installing" value={minAge} onChange={e => setMinAge(e.target.value)}>
                <MenuItem value={USE_DEFAULT}>Use default ({defaults.minAge})</MenuItem>
                <Divider />
                {minAgeItems()}
              </Select>
              <FormHelperText>
                A version is installed once it has been available this long. A newer release restarts the wait.
              </FormHelperText>
            </FormControl>
          )}

          {section === "install" && (
            <FormControl fullWidth>
              <InputLabel id="edit-install-style-label">Install style</InputLabel>
              <Select
                labelId="edit-install-style-label"
                label="Install style"
                value={installStyle}
                onChange={e => setInstallStyle(e.target.value)}
              >
                <MenuItem value={USE_DEFAULT}>Use default ({INSTALL_STYLE_LABELS[defaults.installStyle]})</MenuItem>
                <Divider />
                {installStyleItems()}
              </Select>
              <FormHelperText>
                {INSTALL_STYLE_HELP[(installStyle === USE_DEFAULT ? defaults.installStyle : installStyle) as InstallStyle]}
              </FormHelperText>
            </FormControl>
          )}
        </Stack>

        {error && (
          <Alert severity="error" sx={{ mt: 2 }}>
            Failed to save: {error}
          </Alert>
        )}
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2 }}>
        {hasOverride(section, config) && (
          <Button color="error" onClick={() => save(true)} disabled={saving} sx={{ mr: "auto" }}>
            Remove override
          </Button>
        )}
        <Button color="inherit" onClick={onClose}>
          Cancel
        </Button>
        <Button
          variant="contained"
          onClick={() => save()}
          disabled={saving}
          startIcon={saving ? <CircularProgress size={16} color="inherit" /> : undefined}
        >
          Save
        </Button>
      </DialogActions>
    </Dialog>
  )
}

type Data = {
  updates: Update[]
  configs: Record<string, EntityConfig>
  defaults: Defaults
}

type SettingsPageProps = {
  section: SettingsSection
  onSectionChange: (section: SettingsSection) => void
}

const SettingsPage: React.FC<SettingsPageProps> = ({ section, onSectionChange }) => {
  const [data, setData] = React.useState<Data | null>(null)
  const [error, setError] = React.useState<string | null>(null)
  const [editing, setEditing] = React.useState<{
    section: Section
    update: Update
  } | null>(null)
  const [defaultError, setDefaultError] = React.useState<string | null>(null)
  const [addMenu, setAddMenu] = React.useState<HTMLElement | null>(null)

  const load = React.useCallback(() => {
    Promise.all([listUpdates(), listConfigs(), getDefaults()])
      .then(([updates, configs, defaults]) => setData({ updates, configs, defaults }))
      .catch(err => setError(String(err)))
  }, [])

  React.useEffect(load, [load])

  const changeDefaults = async (defaults: Defaults) => {
    setDefaultError(null)

    try {
      await setDefaults(defaults)
      setData(d => (d ? { ...d, defaults } : d))
    } catch (err) {
      setDefaultError(String(err))
    }
  }

  if (error) return <Alert severity="error">Failed to load settings: {error}</Alert>
  if (data === null) return <Typography>Loading…</Typography>

  const { defaults } = data
  const durations = DURATIONS.includes(defaults.maintenanceMinutes)
    ? DURATIONS
    : [...DURATIONS, defaults.maintenanceMinutes].sort((a, b) => a - b)

  const select = (id: string, label: string, minWidth: number, value: string, items: React.ReactNode, onChange: (v: string) => void) => (
    <FormControl size="small" sx={{ minWidth }}>
      <InputLabel id={id}>{label}</InputLabel>
      <Select labelId={id} label={label} value={value} onChange={e => onChange(e.target.value)}>
        {items}
      </Select>
    </FormControl>
  )

  const editButton = (section: Section, u: Update) => (
    <IconButton aria-label={`Edit ${section} settings for ${u.name || u.entityId}`} onClick={() => setEditing({ section, update: u })}>
      <EditIcon fontSize="small" />
    </IconButton>
  )

  const table = (head: React.ReactNode, row: (u: Update, config: EntityConfig | undefined) => React.ReactNode, section: Section) => {
    const overridden = data.updates.filter(u => hasOverride(section, data.configs[u.entityId]))
    const available = data.updates.filter(u => !hasOverride(section, data.configs[u.entityId]))

    return (
      <>
        {overridden.length === 0 ? (
          <Typography color="text.secondary">No overrides. Every entity uses the defaults.</Typography>
        ) : (
          <TableContainer>
            <Table>
              <TableHead>
                <TableRow>
                  <TableCell>Name</TableCell>
                  {head}
                  <TableCell />
                </TableRow>
              </TableHead>
              <TableBody>
                {overridden.map(u => (
                  <TableRow key={u.entityId}>
                    <TableCell component="th" scope="row">
                      {u.name || u.entityId}
                    </TableCell>
                    {row(u, data.configs[u.entityId])}
                    <TableCell align="right">{editButton(section, u)}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        )}

        <Button startIcon={<AddIcon />} sx={{ mt: 1 }} disabled={available.length === 0} onClick={e => setAddMenu(e.currentTarget)}>
          Add override
        </Button>
        <Menu anchorEl={addMenu} open={addMenu !== null} onClose={() => setAddMenu(null)} slotProps={{ paper: { sx: { maxHeight: 360 } } }}>
          {available.map(u => (
            <MenuItem
              key={u.entityId}
              onClick={() => {
                setAddMenu(null)
                setEditing({ section, update: u })
              }}
            >
              {u.name || u.entityId}
            </MenuItem>
          ))}
        </Menu>
      </>
    )
  }

  return (
    <>
      <Tabs
        value={section}
        onChange={(_, id: SettingsSection) => onSectionChange(id)}
        aria-label="Settings sections"
        sx={{ mb: 3, borderBottom: 1, borderColor: "divider" }}
      >
        <Tab value="install" label="When to install updates" />
        <Tab value="check" label="When to check for updates" />
      </Tabs>

      {section === "install" && (
        <>
      <Typography variant="h4" component="h2" sx={{ mb: 1 }}>
        When to install updates...
      </Typography>
      <Typography color="text.secondary" sx={{ mb: 2 }}>
        Updates are installed automatically, in the maintenance window or as soon as possible, once they have been available long enough.
      </Typography>

      <Typography variant="h6" component="h3" sx={{ mb: 1, mt: 1 }}>
        Maintenance window
      </Typography>
      <Paper variant="outlined" sx={{ p: 2, mb: 3 }}>
        <Stack direction="row" spacing={2} sx={{ alignItems: "flex-start", flexWrap: "wrap", rowGap: 2 }}>
          <TextField
            size="small"
            type="time"
            label="Maintenance window starts"
            value={defaults.maintenanceStart}
            onChange={e => e.target.value && changeDefaults({ ...defaults, maintenanceStart: e.target.value })}
            slotProps={{ inputLabel: { shrink: true } }}
            sx={{ minWidth: 220 }}
          />
          {select(
            "maintenance-duration-label",
            "Maintenance window lasts",
            200,
            String(defaults.maintenanceMinutes),
            durations.map(d => (
              <MenuItem key={d} value={String(d)}>
                {durationLabel(d)}
              </MenuItem>
            )),
            v => changeDefaults({ ...defaults, maintenanceMinutes: Number(v) }),
          )}
        </Stack>
      </Paper>

      <Typography variant="h6" component="h3" sx={{ mb: 1, mt: 1 }}>
        Defaults
      </Typography>
      <Paper variant="outlined" sx={{ p: 2, mb: 3 }}>
        <Stack direction="row" spacing={2} sx={{ alignItems: "flex-start", flexWrap: "wrap", rowGap: 2 }}>
          {select("default-min-age-label", "Default wait before installing", 280, defaults.minAge, minAgeItems(), v =>
            changeDefaults({ ...defaults, minAge: v as MinAge }),
          )}
          {select("default-install-style-label", "Default install style", 280, defaults.installStyle, installStyleItems(), v =>
            changeDefaults({ ...defaults, installStyle: v as InstallStyle }),
          )}
        </Stack>
      </Paper>

      <Typography variant="h6" component="h3" sx={{ mb: 1, mt: 1 }}>
        Per-entity overrides
      </Typography>
      <Box sx={{ mb: 5 }}>
        {table(
          <>
            <TableCell>Wait before installing</TableCell>
            <TableCell>Install style</TableCell>
          </>,
          (_u, config) => {
            const minAge = config?.minAge
            const installStyle = config?.installStyle

            return (
              <>
                <TableCell>
                  {MIN_AGE_LABELS[minAge ?? defaults.minAge]}
                  {minAge === undefined && <DefaultNote />}
                </TableCell>
                <TableCell>
                  {installStyle === "manual" || (installStyle === undefined && defaults.installStyle === "manual") ? (
                    <Chip size="small" color="warning" label={INSTALL_STYLE_LABELS.manual} />
                  ) : (
                    INSTALL_STYLE_LABELS[installStyle ?? defaults.installStyle]
                  )}
                  {installStyle === undefined && <DefaultNote />}
                </TableCell>
              </>
            )
          },
          "install",
        )}
      </Box>

        </>
      )}

      {section === "check" && (
        <>
      <Typography variant="h4" component="h2" sx={{ mb: 1 }}>
        When to check for updates...
      </Typography>
      <Typography color="text.secondary" sx={{ mb: 2 }}>
        How often each entity is asked to look for a new version.
      </Typography>

      <Typography variant="h6" component="h3" sx={{ mb: 1, mt: 1 }}>
        Default
      </Typography>
      <Paper variant="outlined" sx={{ p: 2, mb: 3 }}>
        {select("default-cadence-label", "Default check frequency", 240, defaults.cadence, cadenceItems(), v =>
          changeDefaults({ ...defaults, cadence: v as Cadence }),
        )}
      </Paper>

      <Typography variant="h6" component="h3" sx={{ mb: 1, mt: 1 }}>
        Per-entity overrides
      </Typography>
      {table(
        <TableCell>Check frequency</TableCell>,
        (_u, config) => (
          <TableCell>
            {CADENCE_LABELS[config?.cadence ?? defaults.cadence]}
            {config?.cadence === undefined && <DefaultNote />}
          </TableCell>
        ),
        "check",
      )}
        </>
      )}

      {defaultError && (
        <Alert severity="error" sx={{ mt: 2 }}>
          Failed to save: {defaultError}
        </Alert>
      )}

      <EditDialog
        section={editing?.section ?? "install"}
        update={editing?.update ?? null}
        config={editing ? data.configs[editing.update.entityId] : undefined}
        defaults={defaults}
        onClose={() => setEditing(null)}
        onSaved={load}
      />
    </>
  )
}

const DefaultNote: React.FC = () => (
  <Typography component="span" variant="inherit" color="text.secondary" sx={{ ml: 0.5 }}>
    (default)
  </Typography>
)

export default SettingsPage
