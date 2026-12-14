# Update Manager rearchitecture

Status: proposed (design only, nothing implemented yet)

## Why

The add-on should actively ask Home Assistant to check for updates, on a
per-entity schedule the user controls, instead of only reading whatever state
Home Assistant already has. Settings need to survive restarts, so the add-on
needs a real datastore.

## Goals

1. **Check for updates.** Call the `update.update_entity`-style refresh through
   the Supervisor core proxy (`POST core/api/services/homeassistant/update_entity`
   with `{"entity_id": [...]}`) so Home Assistant re-polls the source for that
   entity. The existing `CallService` in `homeassistant/api.go` already covers
   transport.
2. **Per-entity check interval with a global default.** Each update entity
   may have its own interval. Entities without an override use the default.
3. **Datastore** modeled after the pop-switches add-on's local database.
4. **UI**: a table of update entities with their effective check interval,
   and an edit modal to change it.

## Non-goals

- Installing updates on a schedule (the existing maintenance-window logic in
  `updatemanager/manager.go` is untouched by this work).
- Cron-style or time-of-day schedules. Only fixed intervals.
- Multi-user or per-user settings.

## Check intervals

The allowed values are a fixed set: `1m, 15m, 30m, 1h, 3h, 6h, 1d, 2d, 7d`.
The API validates against this set (an OpenAPI enum), and the UI dropdown shows
the same set plus a "Use default" option that clears the override.

The default interval is stored as a setting. Proposed initial value: `1d`
(my call, adjust as desired).

## Datastore

Modeled on `pop-switches/homeassistant-addon` (`smart-switches/server/store`):

- **SQLite** via the pure-Go `modernc.org/sqlite` driver (no CGO, works on all
  add-on architectures). File: `/data/update-manager.db`.
- Open with WAL, `busy_timeout(5000)`, `synchronous(NORMAL)`, foreign keys on,
  and `_txlock=immediate` so concurrent writers queue instead of failing.
- **Embedded, numbered migrations** (`store/migrations/NNNN_name.sql`, applied in
  order, tracked by version) via `go:embed`.
- A `Store` interface in `store/store.go` with a `SQLite` implementation, so the
  server and scheduler can be tested against mockery mocks, following the
  harness pattern used in pop-switches.
- One-time import of legacy config is **not needed**: the current add-on holds
  no durable user settings.

### Schema (migration 0001)

```sql
-- Single-row-per-key settings, e.g. default_check_interval.
CREATE TABLE settings (
    key   TEXT NOT NULL PRIMARY KEY,
    value TEXT NOT NULL
);

-- Per-entity overrides. No foreign key to any entity table: entities live in
-- Home Assistant, and an override should survive an entity briefly vanishing.
CREATE TABLE update_checks (
    entity_id        TEXT NOT NULL PRIMARY KEY,
    check_interval   TEXT,          -- NULL = use default
    last_checked_at  TEXT,          -- UTC RFC 3339
    last_check_error TEXT
);
```

`last_checked_at` is stored so the schedule survives restarts without every
entity being re-checked at boot.

## Scheduler

A single goroutine in the server process:

1. Wakes on a short tick (proposed: every 30s; the minimum interval is 1m).
2. Lists update entities from Home Assistant (`ListUpdates`).
3. For each entity, computes `due = last_checked_at + effective_interval`.
4. Calls `update_entity` for all due entities in one service call, then
   records `last_checked_at` (and any error) per entity.

Details: jitter on first run after boot to avoid a thundering herd; entities
removed from Home Assistant are ignored (their override rows are kept); a failed
call records the error and is retried on the next tick rather than waiting a
full interval.

## API

Huma v2 endpoints, spec regenerated with `make generate-server-sdk`:

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/api/updates` | existing; extended with `checkInterval`, `effectiveInterval`, `lastCheckedAt` |
| PUT | `/api/updates/{entityId}/interval` | set the override (`null` clears it) |
| GET | `/api/settings` | read the default interval |
| PUT | `/api/settings` | change the default interval |
| POST | `/api/updates/{entityId}/check` | optional "check now" action |

`/api/updates` currently lists only available updates; the table needs **all**
update entities, so either that endpoint broadens or a new `/api/entities`
endpoint is added. Proposed: broaden it and add an `updateAvailable` field.

## UI

Table, one row per update entity:

| Entity | Installed | Latest | Checks | |
|--------|-----------|--------|--------|--|
| Home Assistant Core | 2026.12.1 | 2026.12.2 | every 1d (default) | edit icon |

- "Checks" shows the effective interval, labelled "(default)" when inherited.
- The edit icon opens a modal with a dropdown (`1m, 15m, 30m, 1h, 3h, 6h, 1d,
  2d, 7d`, plus "Use default"), Save and Cancel.
- A small control above the table sets the default interval.
- Follows the Home Assistant design guidelines and theme variables, as in the
  existing site.

## Approaches considered

1. **SQLite (chosen).** Same as pop-switches, so one pattern across both add-ons
   with migrations and a mockable store. Slightly heavier than a file.
2. **JSON file** (as `config/config.go` does today). Simplest, but the user asked
   for a datastore modeled on pop-switches, and `last_checked_at` writes every
   tick are a poor fit for rewriting a whole file.
3. **Home Assistant helpers / entity attributes.** No local state, but couples the
   add-on to HA internals and makes the table awkward to build.

## Open questions

- Default interval value (proposed `1d`).
- Should the table also show entities with no update available? (Proposed: yes.)
- Is a "check now" button wanted in v1?

## Suggested build order

1. `store` package: SQLite open, migrations, `settings` and `update_checks`, tests.
2. `homeassistant`: `CheckForUpdates(entityIDs)` wrapper over `update_entity`.
3. Scheduler using the store and HA API, with unit tests and a fake clock.
4. API endpoints and regenerated OpenAPI spec and client.
5. Site: table, edit modal, default-interval control.
