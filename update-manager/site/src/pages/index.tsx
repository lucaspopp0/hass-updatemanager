import * as React from "react"
import type { HeadFC, PageProps } from "gatsby"
import { Heading, Table, Text, Theme } from "@radix-ui/themes"
import "@radix-ui/themes/styles.css"

import { listUpdates, Update } from "../apiClient"

const IndexPage: React.FC<PageProps> = () => {
  const [updates, setUpdates] = React.useState<Update[] | null>(null)
  const [error, setError] = React.useState<string | null>(null)

  React.useEffect(() => {
    listUpdates()
      .then(setUpdates)
      .catch(err => setError(String(err)))
  }, [])

  return (
    <Theme>
      <main style={{ padding: 24 }}>
        <Heading mb="4">Update Manager</Heading>
        {error && <Text color="red">Failed to load updates: {error}</Text>}
        {!error && updates === null && <Text>Loading…</Text>}
        {updates && updates.length === 0 && <Text>Everything is up to date.</Text>}
        {updates && updates.length > 0 && (
          <Table.Root>
            <Table.Header>
              <Table.Row>
                <Table.ColumnHeaderCell>Name</Table.ColumnHeaderCell>
                <Table.ColumnHeaderCell>Installed</Table.ColumnHeaderCell>
                <Table.ColumnHeaderCell>Latest</Table.ColumnHeaderCell>
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {updates.map(u => (
                <Table.Row key={u.entityId}>
                  <Table.RowHeaderCell>{u.name || u.entityId}</Table.RowHeaderCell>
                  <Table.Cell>{u.installedVersion}</Table.Cell>
                  <Table.Cell>{u.latestVersion}</Table.Cell>
                </Table.Row>
              ))}
            </Table.Body>
          </Table.Root>
        )}
      </main>
    </Theme>
  )
}

export default IndexPage

export const Head: HeadFC = () => <title>Update Manager</title>
