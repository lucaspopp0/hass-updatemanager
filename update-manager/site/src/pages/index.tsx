import * as React from "react"
import type { HeadFC, PageProps } from "gatsby"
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
  FormControlLabel,
  FormHelperText,
  IconButton,
  InputLabel,
  MenuItem,
  Select,
  Stack,
  Switch,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Typography,
} from "@mui/material"
import EditIcon from "@mui/icons-material/Edit"

import {
  Cadence,
  CADENCES,
  Defaults,
  EntityConfig,
  getDefaults,
  listConfigs,
  listUpdates,
  MinAge,
  MIN_AGES,
  saveConfig,
  setDefaults,
  Update,
} from "../apiClient"

const USE_DEFAULT = "default"

const CADENCE_LABELS: Record<Cadence, string> = {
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

const MIN_AGE_LABELS: Record<MinAge, string> = {
  none: "install right away",
  "6h": "wait 6 hours",
  "1d": "wait 1 day",
  "3d": "wait 3 days",
  "7d": "wait 7 days",
  "14d": "wait 14 days",
}

// Select needs its MenuItems as direct children, so these return arrays, not fragments
function minAgeItems() {
  return MIN_AGES.map(m => (
    <MenuItem key={m} value={m}>
      {m} ({MIN_AGE_LABELS[m]})
    </MenuItem>
  ))
}

// "2d 4h", "5h 10m", "12m"
function formatRemaining(ms: number): string {
  const minutes = Math.max(1, Math.ceil(ms / 60000))
  const days = Math.floor(minutes / 1440)
  const hours = Math.floor((minutes % 1440) / 60)

  if (days > 0) return `${days}d ${hours}h`
  if (hours > 0) return `${hours}h ${minutes % 60}m`
  return `${minutes}m`
}

function AutoInstallCell({ update }: { update: Update }) {
  switch (update.autoInstall) {
    case "held":
      return <Chip size="small" color="warning" label="Held" />
    case "eligible":
      return <Chip size="small" color="success" label="Installs in the next maintenance window" />
    case "waiting":
      return (
        <Chip
          size="small"
          variant="outlined"
          label={
            update.eligibleAt
              ? `Eligible in ${formatRemaining(update.eligibleAt.getTime() - Date.now())}`
              : "Waiting to be seen"
          }
        />
      )
    default:
      return null
  }
}

// Select needs its MenuItems as direct children, so these return arrays, not fragments
function cadenceItems() {
  return CADENCES.map(c => (
    <MenuItem key={c} value={c}>
      {c} ({CADENCE_LABELS[c]})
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
  const [hold, setHold] = React.useState(false)
  const [saving, setSaving] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  React.useEffect(() => {
    setCadence(config?.cadence ?? USE_DEFAULT)
    setMinAge(config?.minAge ?? USE_DEFAULT)
    setHold(config?.hold ?? false)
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
          hold,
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

          <FormControlLabel
            control={<Switch checked={hold} onChange={e => setHold(e.target.checked)} />}
            label="Never install automatically"
          />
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

const IndexPage: React.FC<PageProps> = () => {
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
      load()
    } catch (err) {
      setDefaultError(String(err))
    }
  }

  return (
    <Box component="main" sx={{ p: 3 }}>
      <Typography variant="h4" component="h1" sx={{ mb: 3 }}>
        Update Manager
      </Typography>
      {error && <Alert severity="error">Failed to load updates: {error}</Alert>}
      {!error && data === null && <Typography>Loading…</Typography>}
      {data && (
        <>
          <Stack direction="row" spacing={2} sx={{ mb: 3, alignItems: "center", flexWrap: "wrap", rowGap: 2 }}>
            <FormControl size="small" sx={{ minWidth: 240 }}>
              <InputLabel id="default-cadence-label">Default check frequency</InputLabel>
              <Select
                labelId="default-cadence-label"
                label="Default check frequency"
                value={data.defaults.cadence}
                onChange={e => changeDefaults({ ...data.defaults, cadence: e.target.value as Cadence })}
              >
                {cadenceItems()}
              </Select>
            </FormControl>
            <FormControl size="small" sx={{ minWidth: 280 }}>
              <InputLabel id="default-min-age-label">Default wait before installing</InputLabel>
              <Select
                labelId="default-min-age-label"
                label="Default wait before installing"
                value={data.defaults.minAge}
                onChange={e => changeDefaults({ ...data.defaults, minAge: e.target.value as MinAge })}
              >
                {minAgeItems()}
              </Select>
            </FormControl>
            {defaultError && <Alert severity="error">Failed to save: {defaultError}</Alert>}
          </Stack>

          {data.updates.length === 0 && <Typography>No update entities found.</Typography>}
          {data.updates.length > 0 && (
            <TableContainer>
              <Table>
                <TableHead>
                  <TableRow>
                    <TableCell>Name</TableCell>
                    <TableCell>Installed</TableCell>
                    <TableCell>Latest</TableCell>
                    <TableCell>Checks</TableCell>
                    <TableCell>Auto-install</TableCell>
                    <TableCell />
                  </TableRow>
                </TableHead>
                <TableBody>
                  {data.updates.map(u => {
                    const config = data.configs[u.entityId]
                    const override = config?.cadence

                    return (
                      <TableRow key={u.entityId}>
                        <TableCell component="th" scope="row">
                          {u.name || u.entityId}
                        </TableCell>
                        <TableCell>{u.installedVersion}</TableCell>
                        <TableCell>
                          {u.latestVersion}{" "}
                          {u.updateAvailable && <Chip size="small" color="primary" label="Update available" sx={{ ml: 0.5 }} />}
                        </TableCell>
                        <TableCell>
                          {CADENCE_LABELS[override ?? data.defaults.cadence]}
                          {override === undefined && (
                            <Typography component="span" variant="inherit" color="text.secondary" sx={{ ml: 0.5 }}>
                              (default)
                            </Typography>
                          )}
                        </TableCell>
                        <TableCell>
                          <AutoInstallCell update={u} />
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
            defaults={data.defaults}
            onClose={() => setEditing(null)}
            onSaved={load}
          />
        </>
      )}
    </Box>
  )
}

export default IndexPage

export const Head: HeadFC = () => <title>Update Manager</title>
