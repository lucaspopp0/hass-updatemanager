import * as React from "react"
import type { HeadFC, PageProps } from "gatsby"
import { Badge, Button, Callout, Dialog, Flex, Heading, IconButton, Select, Switch, Table, Text } from "@radix-ui/themes"
import { Pencil1Icon } from "@radix-ui/react-icons"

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

function MinAgeItems() {
  return (
    <>
      {MIN_AGES.map(m => (
        <Select.Item key={m} value={m}>
          {m} ({MIN_AGE_LABELS[m]})
        </Select.Item>
      ))}
    </>
  )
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
      return <Badge color="orange">Held</Badge>
    case "eligible":
      return <Badge color="green">Installs in the next maintenance window</Badge>
    case "waiting":
      return (
        <Badge color="gray">
          {update.eligibleAt
            ? `Eligible in ${formatRemaining(update.eligibleAt.getTime() - Date.now())}`
            : "Waiting to be seen"}
        </Badge>
      )
    default:
      return null
  }
}

function CadenceItems() {
  return (
    <>
      {CADENCES.map(c => (
        <Select.Item key={c} value={c}>
          {c} ({CADENCE_LABELS[c]})
        </Select.Item>
      ))}
    </>
  )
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
    <Dialog.Root open={update !== null} onOpenChange={open => !open && onClose()}>
      <Dialog.Content maxWidth="420px">
        <Dialog.Title>{update?.name || update?.entityId}</Dialog.Title>
        <Dialog.Description size="2" mb="4">
          How often to check for updates, and when to install them automatically.
        </Dialog.Description>

        <Flex direction="column" gap="4">
          <Flex direction="column" gap="1">
            <Text as="label" size="2" weight="medium" id="edit-cadence-label">
              Check frequency
            </Text>
            <Select.Root value={cadence} onValueChange={setCadence}>
              <Select.Trigger aria-labelledby="edit-cadence-label" style={{ width: "100%" }} />
              <Select.Content>
                <Select.Item value={USE_DEFAULT}>Use default ({defaults.cadence})</Select.Item>
                <Select.Separator />
                <CadenceItems />
              </Select.Content>
            </Select.Root>
          </Flex>

          <Flex direction="column" gap="1">
            <Text as="label" size="2" weight="medium" id="edit-min-age-label">
              Wait before installing
            </Text>
            <Select.Root value={minAge} onValueChange={setMinAge}>
              <Select.Trigger aria-labelledby="edit-min-age-label" style={{ width: "100%" }} />
              <Select.Content>
                <Select.Item value={USE_DEFAULT}>Use default ({defaults.minAge})</Select.Item>
                <Select.Separator />
                <MinAgeItems />
              </Select.Content>
            </Select.Root>
            <Text size="1" color="gray">
              A version is installed once it has been available this long. A newer release restarts the wait.
            </Text>
          </Flex>

          <Text as="label" size="2">
            <Flex gap="2" align="center">
              <Switch checked={hold} onCheckedChange={setHold} aria-label="Never install automatically" />
              Never install automatically
            </Flex>
          </Text>
        </Flex>

        {error && (
          <Callout.Root color="red" mt="3" size="1">
            <Callout.Text>Failed to save: {error}</Callout.Text>
          </Callout.Root>
        )}

        <Flex gap="3" mt="4" justify="end">
          <Dialog.Close>
            <Button variant="soft" color="gray">
              Cancel
            </Button>
          </Dialog.Close>
          <Button onClick={save} loading={saving}>
            Save
          </Button>
        </Flex>
      </Dialog.Content>
    </Dialog.Root>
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
    <main style={{ padding: 24 }}>
      <Heading mb="4">Update Manager</Heading>
      {error && <Text color="red">Failed to load updates: {error}</Text>}
      {!error && data === null && <Text>Loading…</Text>}
      {data && (
        <>
          <Flex align="center" gap="3" mb="4">
            <Text as="label" size="2" id="default-cadence-label">
              Default check frequency
            </Text>
            <Select.Root
              value={data.defaults.cadence}
              onValueChange={v => changeDefaults({ ...data.defaults, cadence: v as Cadence })}
            >
              <Select.Trigger aria-labelledby="default-cadence-label" />
              <Select.Content>
                <CadenceItems />
              </Select.Content>
            </Select.Root>
            <Text as="label" size="2" id="default-min-age-label" ml="4">
              Default wait before installing
            </Text>
            <Select.Root
              value={data.defaults.minAge}
              onValueChange={v => changeDefaults({ ...data.defaults, minAge: v as MinAge })}
            >
              <Select.Trigger aria-labelledby="default-min-age-label" />
              <Select.Content>
                <MinAgeItems />
              </Select.Content>
            </Select.Root>
            {defaultError && <Text color="red">Failed to save: {defaultError}</Text>}
          </Flex>

          {data.updates.length === 0 && <Text>No update entities found.</Text>}
          {data.updates.length > 0 && (
            <Table.Root>
              <Table.Header>
                <Table.Row>
                  <Table.ColumnHeaderCell>Name</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell>Installed</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell>Latest</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell>Checks</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell>Auto-install</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell />
                </Table.Row>
              </Table.Header>
              <Table.Body>
                {data.updates.map(u => {
                  const config = data.configs[u.entityId]
                  const override = config?.cadence

                  return (
                    <Table.Row key={u.entityId}>
                      <Table.RowHeaderCell>{u.name || u.entityId}</Table.RowHeaderCell>
                      <Table.Cell>{u.installedVersion}</Table.Cell>
                      <Table.Cell>
                        {u.latestVersion}{" "}
                        {u.updateAvailable && (
                          <Badge color="blue" ml="1">
                            Update available
                          </Badge>
                        )}
                      </Table.Cell>
                      <Table.Cell>
                        {CADENCE_LABELS[override ?? data.defaults.cadence]}
                        {override === undefined && (
                          <Text color="gray" ml="1">
                            (default)
                          </Text>
                        )}
                      </Table.Cell>
                      <Table.Cell>
                        <AutoInstallCell update={u} />
                      </Table.Cell>
                      <Table.Cell justify="end">
                        <IconButton
                          variant="ghost"
                          aria-label={`Edit settings for ${u.name || u.entityId}`}
                          onClick={() => setEditing(u)}
                        >
                          <Pencil1Icon />
                        </IconButton>
                      </Table.Cell>
                    </Table.Row>
                  )
                })}
              </Table.Body>
            </Table.Root>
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
    </main>
  )
}

export default IndexPage

export const Head: HeadFC = () => <title>Update Manager</title>
