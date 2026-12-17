import * as React from "react"
import {
  Alert,
  Box,
  Button,
  Chip,
  CircularProgress,
  LinearProgress,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Tooltip,
  Typography,
} from "@mui/material"
import SystemUpdateAltIcon from "@mui/icons-material/SystemUpdateAlt"

import { installUpdate, Update } from "../apiClient"
import { formatScheduled } from "./labels"

function ScheduleCell({ update }: { update: Update }) {
  if (update.inProgress) {
    const hasPercent = update.progress !== undefined
    return (
      <Box sx={{ minWidth: 140 }}>
        <Typography variant="body2" color="info.main">
          {hasPercent ? `Installing… ${update.progress}%` : "Installing…"}
        </Typography>
        <LinearProgress
          variant={hasPercent ? "determinate" : "indeterminate"}
          value={update.progress}
          sx={{ mt: 0.5 }}
          aria-label={`Install progress for ${update.name || update.entityId}`}
        />
      </Box>
    )
  }

  if (update.autoInstall === "manual") {
    return (
      <Tooltip title="The install style is manual, so this is never installed automatically. Use Update now to install it.">
        <Chip size="small" color="warning" label="Manual" />
      </Tooltip>
    )
  }

  if (update.scheduledAt) {
    // Immediate updates install on the next pass once they are eligible
    if (update.installStyle === "immediate" && update.scheduledAt.getTime() <= Date.now() + 60_000) {
      return <>Installing shortly</>
    }

    return <>{formatScheduled(update.scheduledAt)}</>
  }

  return (
    <Typography variant="body2" color="text.secondary">
      Not scheduled yet
    </Typography>
  )
}

const AvailableUpdates: React.FC<{ updates: Update[] | null; error: string | null; load: () => void }> = ({
  updates,
  error,
  load,
}) => {
  const [installError, setInstallError] = React.useState<string | null>(null)
  const [starting, setStarting] = React.useState<Set<string>>(new Set())

  const updateNow = async (u: Update) => {
    setInstallError(null)
    setStarting(s => new Set(s).add(u.entityId))

    try {
      await installUpdate(u.entityId)
    } catch (err) {
      setInstallError(`Failed to start ${u.name || u.entityId}: ${err}`)
    } finally {
      setStarting(s => {
        const next = new Set(s)
        next.delete(u.entityId)
        return next
      })
      load()
    }
  }

  if (error) return <Alert severity="error">Failed to load updates: {error}</Alert>
  if (updates === null) return <Typography>Loading…</Typography>

  if (updates.length === 0) {
    return <Typography>Everything is up to date.</Typography>
  }

  return (
    <Box>
      {installError && (
        <Alert severity="error" sx={{ mb: 2 }} onClose={() => setInstallError(null)}>
          {installError}
        </Alert>
      )}
      <TableContainer>
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>Name</TableCell>
              <TableCell>Installed</TableCell>
              <TableCell>Available</TableCell>
              <TableCell>Scheduled</TableCell>
              <TableCell />
            </TableRow>
          </TableHead>
          <TableBody>
            {updates.map(u => {
              const busy = u.inProgress || starting.has(u.entityId)

              return (
                <TableRow key={u.entityId}>
                  <TableCell component="th" scope="row">
                    {u.name || u.entityId}
                  </TableCell>
                  <TableCell>{u.installedVersion}</TableCell>
                  <TableCell>{u.latestVersion}</TableCell>
                  <TableCell>
                    <ScheduleCell update={u} />
                  </TableCell>
                  <TableCell align="right">
                    <Button
                      variant="outlined"
                      size="small"
                      disabled={busy}
                      onClick={() => updateNow(u)}
                      aria-label={`Update ${u.name || u.entityId} now`}
                      startIcon={busy ? <CircularProgress size={16} color="inherit" /> : <SystemUpdateAltIcon />}
                    >
                      Update now
                    </Button>
                  </TableCell>
                </TableRow>
              )
            })}
          </TableBody>
        </Table>
      </TableContainer>
    </Box>
  )
}

export default AvailableUpdates
