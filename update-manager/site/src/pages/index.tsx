import * as React from "react"
import type { HeadFC, PageProps } from "gatsby"
import { Badge, Button, Callout, Dialog, Flex, Heading, IconButton, Select, Table, Text, Theme } from "@radix-ui/themes"
import { Pencil1Icon } from "@radix-ui/react-icons"
import "@radix-ui/themes/styles.css"

import {
  Cadence,
  CADENCES,
  getDefaultCadence,
  listOverrides,
  listUpdates,
  setDefaultCadence,
  setOverride,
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
  override: Cadence | undefined
  defaultCadence: Cadence
  onClose: () => void
  onSaved: () => void
}

const EditDialog: React.FC<EditDialogProps> = ({ update, override, defaultCadence, onClose, onSaved }) => {
  const [value, setValue] = React.useState<string>(USE_DEFAULT)
  const [saving, setSaving] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  React.useEffect(() => {
    setValue(override ?? USE_DEFAULT)
    setError(null)
  }, [update, override])

  const save = async () => {
    if (!update) return

    setSaving(true)
    setError(null)

    try {
      await setOverride(update.entityId, value === USE_DEFAULT ? null : (value as Cadence), override !== undefined)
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
        <Dialog.Title>Check frequency</Dialog.Title>
        <Dialog.Description size="2" mb="4">
          How often to check {update?.name || update?.entityId} for updates.
        </Dialog.Description>

        <Select.Root value={value} onValueChange={setValue}>
          <Select.Trigger aria-label="Check frequency" style={{ width: "100%" }} />
          <Select.Content>
            <Select.Item value={USE_DEFAULT}>Use default ({defaultCadence})</Select.Item>
            <Select.Separator />
            <CadenceItems />
          </Select.Content>
        </Select.Root>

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
  overrides: Record<string, Cadence>
  defaultCadence: Cadence
}

const IndexPage: React.FC<PageProps> = () => {
  const [data, setData] = React.useState<Data | null>(null)
  const [error, setError] = React.useState<string | null>(null)
  const [editing, setEditing] = React.useState<Update | null>(null)
  const [defaultError, setDefaultError] = React.useState<string | null>(null)

  const load = React.useCallback(() => {
    Promise.all([listUpdates(), listOverrides(), getDefaultCadence()])
      .then(([updates, overrides, defaultCadence]) => setData({ updates, overrides, defaultCadence }))
      .catch(err => setError(String(err)))
  }, [])

  React.useEffect(load, [load])

  const changeDefault = async (cadence: Cadence) => {
    setDefaultError(null)

    try {
      await setDefaultCadence(cadence)
      setData(d => (d ? { ...d, defaultCadence: cadence } : d))
    } catch (err) {
      setDefaultError(String(err))
    }
  }

  return (
    <Theme>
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
              <Select.Root value={data.defaultCadence} onValueChange={v => changeDefault(v as Cadence)}>
                <Select.Trigger aria-labelledby="default-cadence-label" />
                <Select.Content>
                  <CadenceItems />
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
                    <Table.ColumnHeaderCell />
                  </Table.Row>
                </Table.Header>
                <Table.Body>
                  {data.updates.map(u => {
                    const override = data.overrides[u.entityId]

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
                          {CADENCE_LABELS[override ?? data.defaultCadence]}
                          {override === undefined && (
                            <Text color="gray" ml="1">
                              (default)
                            </Text>
                          )}
                        </Table.Cell>
                        <Table.Cell justify="end">
                          <IconButton
                            variant="ghost"
                            aria-label={`Edit check frequency for ${u.name || u.entityId}`}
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
              override={editing ? data.overrides[editing.entityId] : undefined}
              defaultCadence={data.defaultCadence}
              onClose={() => setEditing(null)}
              onSaved={load}
            />
          </>
        )}
      </main>
    </Theme>
  )
}

export default IndexPage

export const Head: HeadFC = () => <title>Update Manager</title>
