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
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from "@mui/material"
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

type EditDialogProps = {
  update: Update | null
  config: EntityConfig | undefined
  defaults: Defaults
  onClose: () => void
  onSaved: () => void
}

const EditDialog: React.FC<EditDialogProps> = ({ update, config, defaults, onClose, onSaved }) => {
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

  const save = async () => {
    if (!update) return

    setSaving(true)
    setError(null)

    try {
      await saveConfig(
        update.entityId,
        {
          cadence: cadence === USE_DEFAULT ? undefined : (cadence as Cadence),
          minAge: minAge === USE_DEFAULT ? undefined : (minAge as MinAge),
          installStyle: installStyle === USE_DEFAULT ? undefined : (installStyle as InstallStyle),
        },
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
          How often to check for updates, and when to install them automatically.
        </DialogContentText>

        <Stack spacing={3}>
          <FormControl fullWidth>
            <InputLabel id="edit-cadence-label">Check frequency</InputLabel>
            <Select
              labelId="edit-cadence-label"
              label="Check frequency"
              value={cadence}
              onChange={e => setCadence(e.target.value)}
            >
              <MenuItem value={USE_DEFAULT}>Use default ({defaults.cadence})</MenuItem>
              <Divider />
              {cadenceItems()}
            </Select>
          </FormControl>

          <FormControl fullWidth>
            <InputLabel id="edit-min-age-label">Wait before installing</InputLabel>
            <Select
              labelId="edit-min-age-label"
              label="Wait before installing"
              value={minAge}
              onChange={e => setMinAge(e.target.value)}
            >
              <MenuItem value={USE_DEFAULT}>Use default ({defaults.minAge})</MenuItem>
              <Divider />
              {minAgeItems()}
            </Select>
            <FormHelperText>
              A version is installed once it has been available this long. A newer release restarts the wait.
            </FormHelperText>
          </FormControl>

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
        </Stack>

        {error && (
          <Alert severity="error" sx={{ mt: 2 }}>
            Failed to save: {error}
          </Alert>
        )}
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2 }}>
        <Button color="inherit" onClick={onClose}>
          Cancel
        </Button>
        <Button
          variant="contained"
          onClick={save}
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

const SettingsPage: React.FC = () => {
  const [data, setData] = React.useState<Data | null>(null)
  const [error, setError] = React.useState<string | null>(null)
  const [editing, setEditing] = React.useState<Update | null>(null)
  const [defaultError, setDefaultError] = React.useState<string | null>(null)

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

  return (
    <>
      <Typography variant="h6" component="h2" sx={{ mb: 1 }}>
        Schedule
      </Typography>
      <Typography color="text.secondary" sx={{ mb: 2 }}>
        Updates are installed automatically, in the maintenance window or as soon as possible, once they have been available long enough.
        These apply to every entity unless it has its own settings below.
      </Typography>
      <Paper variant="outlined" sx={{ p: 2, mb: 4 }}>
        <Stack direction="row" spacing={2} sx={{ alignItems: "flex-start", flexWrap: "wrap", rowGap: 2 }}>
          <FormControl size="small" sx={{ minWidth: 240 }}>
            <InputLabel id="default-cadence-label">Default check frequency</InputLabel>
            <Select
              labelId="default-cadence-label"
              label="Default check frequency"
              value={defaults.cadence}
              onChange={e => changeDefaults({ ...defaults, cadence: e.target.value as Cadence })}
            >
              {cadenceItems()}
            </Select>
          </FormControl>
          <FormControl size="small" sx={{ minWidth: 280 }}>
            <InputLabel id="default-min-age-label">Default wait before installing</InputLabel>
            <Select
              labelId="default-min-age-label"
              label="Default wait before installing"
              value={defaults.minAge}
              onChange={e => changeDefaults({ ...defaults, minAge: e.target.value as MinAge })}
            >
              {minAgeItems()}
            </Select>
          </FormControl>
          <FormControl size="small" sx={{ minWidth: 280 }}>
            <InputLabel id="default-install-style-label">Default install style</InputLabel>
            <Select
              labelId="default-install-style-label"
              label="Default install style"
              value={defaults.installStyle}
              onChange={e => changeDefaults({ ...defaults, installStyle: e.target.value as InstallStyle })}
            >
              {installStyleItems()}
            </Select>
          </FormControl>
          <TextField
            size="small"
            type="time"
            label="Maintenance window starts"
            value={defaults.maintenanceStart}
            onChange={e => e.target.value && changeDefaults({ ...defaults, maintenanceStart: e.target.value })}
            slotProps={{ inputLabel: { shrink: true } }}
            sx={{ minWidth: 220 }}
          />
          <FormControl size="small" sx={{ minWidth: 200 }}>
            <InputLabel id="maintenance-duration-label">Maintenance window lasts</InputLabel>
            <Select
              labelId="maintenance-duration-label"
              label="Maintenance window lasts"
              value={defaults.maintenanceMinutes}
              onChange={e => changeDefaults({ ...defaults, maintenanceMinutes: Number(e.target.value) })}
            >
              {durations.map(d => (
                <MenuItem key={d} value={d}>
                  {durationLabel(d)}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
        </Stack>
        {defaultError && (
          <Alert severity="error" sx={{ mt: 2 }}>
            Failed to save: {defaultError}
          </Alert>
        )}
      </Paper>

      <Typography variant="h6" component="h2" sx={{ mb: 1 }}>
        Per-entity settings
      </Typography>
      {data.updates.length === 0 && <Typography>No update entities found.</Typography>}
      {data.updates.length > 0 && (
        <TableContainer>
          <Table>
            <TableHead>
              <TableRow>
                <TableCell>Name</TableCell>
                <TableCell>Checks</TableCell>
                <TableCell>Wait before installing</TableCell>
                <TableCell>Install style</TableCell>
                <TableCell />
              </TableRow>
            </TableHead>
            <TableBody>
              {data.updates.map(u => {
                const config = data.configs[u.entityId]
                const cadence = config?.cadence
                const minAge = config?.minAge
                const installStyle = config?.installStyle

                return (
                  <TableRow key={u.entityId}>
                    <TableCell component="th" scope="row">
                      {u.name || u.entityId}
                    </TableCell>
                    <TableCell>
                      {CADENCE_LABELS[cadence ?? defaults.cadence]}
                      {cadence === undefined && <DefaultNote />}
                    </TableCell>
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
                    <TableCell align="right">
                      <IconButton aria-label={`Edit settings for ${u.name || u.entityId}`} onClick={() => setEditing(u)}>
                        <EditIcon fontSize="small" />
                      </IconButton>
                    </TableCell>
                  </TableRow>
                )
              })}
            </TableBody>
          </Table>
        </TableContainer>
      )}

      <EditDialog
        update={editing}
        config={editing ? data.configs[editing.entityId] : undefined}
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
