# Update check scheduler

Status: implemented (tick loop, due-ness, batching, backoff, sightings for the soak, handler `Notify()` wiring); not yet: "check now", last-checked/error API fields

## Problem

Home Assistant decides when an `update.*` entity re-checks for a new version
(Supervisor-backed entities poll every 5 or 15 minutes, other integrations on
their own timers). Users can now configure a per-entity `refresh_cadence` and a
default (`update_configs`, `settings`; PRs 53 and 54), but nothing acts on them.
This doc designs the scheduler that does: it asks Home Assistant to re-check
each entity when that entity's cadence says it is due.

Related: `rearchitecture.md` (scheduler sketch, now superseded by this doc where
they differ), `update-delay-options.md` (soak), and open PR 30 (a single global
15-minute `update_entity` refresh, **not on main**; this design replaces it
rather than layering on it).

Legend: **[V]** verified against Home Assistant source on `dev` while writing
this; **[M]** from memory, verify before relying on it.

## What "check" means in Home Assistant

- `homeassistant.update_entity` takes a list of entity IDs and runs one update
  coroutine per entity with `asyncio.gather`; no throttling, no dedup, and no
  `force_refresh` visible in the handler. Errors propagate through `gather`
  without cancelling the other entities. **[V]** (`homeassistant/services.py`)
  The per-entity `async_update_entity` helper it calls is not in that file;
  I believe it calls `entity.async_update_ha_state(True)`. **[M]**
- Calls made with the Supervisor token carry no user, so the per-entity
  permission check is skipped. **[V]**
- `update_entity` is deprecated with removal planned for 2028.2.0
  (`_DEPRECATED_SERVICE_UPDATE_ENTITY`). It still works; keep the call behind
  one wrapper so a replacement is a one-file change. The successor is not
  known to me. **[V]** for the deprecation date.

### Are Supervisor-backed entities (Core, OS, Supervisor, add-ons) refreshed?

Yes, via a side effect, so Supervisor's own refresh endpoints are **not**
needed:

- Supervisor update entities are `CoordinatorEntity`s. Their
  `async_update` calls `coordinator.async_request_refresh()` (skipped if the
  entity is disabled). **[V]**
- In the hassio coordinators, a refresh that is neither scheduled nor the first
  one calls Supervisor `reload_updates()` (main coordinator: Core, OS,
  Supervisor) or `store.reload()` (add-on coordinator). So a manual
  `update_entity` makes Supervisor re-fetch version data instead of just
  re-reading its cache. **[V]** (`hassio/coordinator.py`)
- Scheduled polling is 5 minutes (main) and 15 minutes (add-ons), so without
  this the Supervisor only re-fetches on its own timer. **[V]**
  (`hassio/const.py`). Supervisor's own updater timer is on the order of
  hours. **[M]**

Two consequences that shape the design:

1. **Calls are debounced per coordinator**: 10 s cooldown (`REQUEST_REFRESH_DELAY`);
   requests inside the window are coalesced into a single run. **[V]** that the hassio coordinators use a 10 s
   cooldown with `immediate=False`, meaning even the first request waits for the
   cooldown. Either way, entities that share a coordinator
   (all add-ons; Core+OS+Supervisor) cost **one** Supervisor reload per burst,
   which is why batching is cheap, and the entity state read right after the
   call may not yet reflect the refresh.
2. **Entities with `disabled` state are silently skipped.** Those never change,
   so they are harmless, but "checked" does not prove "fresh". We treat a
   completed call as "check requested", not "version confirmed".

If `update_entity` later proves unreliable for some entity class, the fallback
is Supervisor `POST /supervisor/reload` / `POST /store/reload`, reachable with
the same token. **[M]** on the exact paths; not needed for v1.

## Persisting due-ness

`update_configs` holds only overrides, and most entities will have none, so
`last_checked_at` cannot live there. Add migration `0003_update_checks.sql`:

```sql
-- One row per entity we have asked HA to check. No FK: entities live in HA.
CREATE TABLE update_checks (
    entity_id        TEXT NOT NULL PRIMARY KEY,
    last_checked_at  TEXT NOT NULL,   -- UTC RFC 3339, when we last requested a check
    last_error       TEXT,            -- NULL after a success
    failure_count    INTEGER NOT NULL DEFAULT 0
);
```

(`rearchitecture.md` sketched these columns on a table called `update_checks`
that also carried the cadence; the shipped schema split cadence into
`update_configs`, so this table now holds only check state.)

Due-ness, computed per entity each tick:

```
effective = update_configs.refresh_cadence ?? settings.default_refresh_cadence
due       = no row
         || now >= last_checked_at + effective            (success)
         || now >= last_checked_at + retry_delay(failure_count)   (failure)
```

`last_checked_at` is the time of the request, not of the response, so a slow
call cannot starve the next one. Because it is persisted, restarting the add-on
(which happens after every maintenance-window install) does not re-check
everything. A cadence is never re-derived from "time since boot".

Store additions (mockable; extend `Store`):

```go
ListUpdateChecks(ctx) ([]UpdateCheck, error)
RecordChecks(ctx, results []CheckResult) error   // one tx, upsert
```

## Loop structure and tick

A new `scheduler` type (in `updatemanager`, or a `scheduler` package if it grows)
owned by `main`, started beside `Manager.Run`.

```go
type Scheduler interface {
    Run(ctx context.Context) error // until ctx is cancelled
    Notify()                       // wake now (config changed, "check now")
    Tick(ctx context.Context) error // one pass; exported for tests
}
```

- **Tick every 30 s** (half the 1 m minimum cadence, so worst-case lateness is
  30 s and a 1 m cadence is honoured to within one tick). The loop waits on
  `clock.After(30s)`, `Notify()`, or `ctx.Done()`.
- A tick reads three small SQLite tables (configs, default, checks); cheap.
- **Do not call `ListUpdates` every tick.** It is `GET /core/api/states`, i.e.
  every entity in the install, which can be megabytes. The scheduler keeps an
  entity-ID list cached for 5 minutes and refreshes it when it is stale or when
  the previous call reported an unknown entity. New entities therefore start
  being checked within about 5 minutes, which is fine against a 1 m floor.
- Tick steps:
  1. If `hassUnavailable` backoff has not elapsed, return.
  2. Refresh entity cache if stale (also records version sightings, below).
  3. Compute the due set; drop entities with `in_progress == true` (never
     refresh something mid-install) and entities no longer in HA.
  4. Chunk (max 20) and call `CheckForUpdates` for each chunk.
  5. `RecordChecks` for the whole outcome in one transaction.
  6. If anything was checked, schedule one re-list ~15 s later (past the 10 s
     debounce) to record sightings and let the sensor loop see the result.

## Batching: one call or many

Recommendation: **one `update_entity` call per chunk of up to 20 due entities**,
falling back to per-entity calls only when a chunk call fails.

- Pro: HA's per-coordinator debounce means a batch triggers about one
  Supervisor reload, and one HTTP round trip per tick instead of N.
- Con: a failed batch cannot be attributed to an entity, because `gather` raises
  one exception while the others still run. So on a non-connection error the
  scheduler retries that chunk entity by entity (bounded: at most 20 extra
  calls, once) to record `last_error` per entity.
- The REST service call blocks until the service finishes **[M]**; use a 60 s
  context timeout per call.

`homeassistant.API` gains `CheckForUpdates(entityIDs []string) error`
(`update_entity` with `{"entity_id": [...]}`), mirroring `InstallUpdates`.

## Failures and Home Assistant being unavailable

Distinguish two classes by the error from `CallService` / `GetStates`:

| Class | Examples | Behaviour |
|-------|----------|-----------|
| HA unavailable | dial/timeout errors, 502/503/504, 401 during startup | Mark nothing; global backoff 30 s, 1 m, 2 m, 5 m cap, with ±20% jitter; log on state change only; reset on first success |
| Entity error | 400/404 for one entity, per-entity retry failed | Record `last_error`, `failure_count++`, retry after `min(effective, 2^n minutes)` capped at 1 h; surfaced as `lastCheckError` in the API |

A failed check never advances `last_checked_at` by the full cadence, so a 1-day
entity that fails is retried in minutes, not tomorrow. Unlike today's
`Manager.Run`, the scheduler must **never return on a transient error**: the
current loop returns on any error and the goroutine dies silently, which would
stop checks permanently. `Run` returns only when its context ends.

HA's own restart after an install (`Restart()` in the maintenance window) falls
out of this: HA is unavailable, the scheduler backs off, and resumes when
`/states` answers.

## Startup behaviour

- Begin with a random delay of 0 to 30 s, then wait for HA readiness (the first
  successful `GET /states`), using the same backoff as above.
- Entities with a `update_checks` row keep their schedule (no thundering herd
  after the post-install restart). Entities with no row are due immediately,
  chunked 20 at a time, one chunk per tick, which spreads the first run of a
  large install over several minutes without extra machinery.
- No catch-up storm: if the add-on was down for three days, an entity with a
  1 d cadence is simply due once, not three times.

## Config changes without restart

The scheduler holds no cadence state; every tick reads configs and the default
from the store, so edits apply on the next tick (at most 30 s). To make it
immediate, the settings and update-config handlers call `scheduler.Notify()`
after a successful write (a buffered channel of size 1, non-blocking send).
Shortening a cadence can make an entity due at once, which is intended;
lengthening simply moves its due time out. Deleting a config reverts the entity
to the default. A "check now" endpoint (already planned in `rearchitecture.md`)
is `Notify()` plus forcing one entity ID into the due set, bypassing the 1 m
floor but not the in-progress guard.

## Interaction with the existing sensor loop

`Manager.Run` today loops every minute: `ListUpdates`, post
`sensor.updatemanager_available_updates`, and (in the maintenance window)
install and restart. It never calls `update_entity`.

- **Keep the loops separate.** The scheduler only requests checks; the manager
  only reads state. The sensor therefore sees new versions within about a
  minute of Home Assistant noticing them, whether the scheduler or HA's own
  polling caused it.
- PR 30's global refresh goes away; the scheduler's per-entity cadence
  subsumes it. Entities with the `1d` default are checked less often by us than
  PR 30 would, but HA's own polling still runs on top; the cadence only controls
  how often *we* force an extra check. This should be stated in the UI help
  text.
- Rename `CheckForUpdates` in `Manager` to `AvailableUpdates` to avoid two
  different "check" meanings. (Optional cleanup, part of the same PR as the
  soak gate.)

## Interaction with the update delay (soak)

From `update-delay-options.md`: `updateable_versions(entity_id, version,
first_seen_at)`, written "on every check".

- Record sightings from **every** entity listing the scheduler performs, not only
  from the post-check re-list. That includes the 5 minute cache refresh, so a
  version that HA found on its own is stamped with the time we first observed it,
  independent of cadence.
- Insert is `INSERT OR IGNORE` keyed on `(entity_id, latest_version)`, only when
  `latest_version` is non-empty and differs from `installed_version`. A single
  transaction per listing.
- Because of the debounce, the re-list ~15 s after a check is what actually
  catches "new version found by this check". `first_seen_at` can be late by up
  to that margin plus the cache interval; since it can only delay installation,
  this is safe (same argument as the soak doc).
- Resolution of the soak is bounded by the cadence, as the soak doc already
  notes: a `1d` cadence with a `6h` soak is effectively `1d`, except that HA's own
  polling can stamp sooner. The UI warning for `min_age < cadence` stays.
- The gate itself lives outside the scheduler (in the manager's available-updates
  path), so scheduler and soak share only the store.

## Rate limiting and jitter

- Floor of 1 m per entity is enforced by the cadence enum; the scheduler also
  never checks the same entity twice within 1 m regardless (guards "check now"
  spam).
- At most 20 entities per call and one chunk per tick (so at most 40 entities
  per minute), and no more than one `update_entity` call in flight.
- Startup delay jitter (above) and failure-backoff jitter (above). No steady-state
  jitter: `due = last_checked_at + cadence` preserves the stagger the first run
  created, and the HA-side debounce already coalesces bursts.
- Per-call context timeout 60 s; a hung HA cannot wedge the loop because the
  tick itself is bounded.

## Test plan

Follows `server/AGENTS.md`: testify, mockery mocks (`make generate-mocks`),
a harness per entity under test, one `Test*` per function with `t.Run`
subtests, `map`-keyed tables for input variations.

- New exported interfaces to mock: `Clock` (`Now() time.Time`,
  `After(d) <-chan time.Time`), the extended `store.Store`, and
  `homeassistant.API` (already mocked; regenerate for `CheckForUpdates`).
- `newSchedulerHarness(t)` embeds the scheduler and exposes `MockStore`,
  `MockHomeAssistant`, `MockClock` (with `Now()` expectations set to a fixed
  time that tests advance).
- Drive everything through `Tick(ctx)`; add one `Run` test that cancels the
  context to prove it returns, and one that proves it does not return on a
  transient error.
- `TestTick` subtests:
  - never-checked entity is due; checked-recently is not; due exactly at
    `last + cadence`
  - override beats default; deleting an override reverts to default
  - cadence change takes effect on the next tick without restart
  - in-progress entity is skipped; entity missing from HA is skipped
  - chunking: 45 due entities yield chunks of 20 over successive ticks
  - chunk failure retries per entity and records per-entity errors
  - HA unavailable: no rows written, backoff grows, resets on success
  - sightings recorded for new `latest_version`, not duplicated, not recorded
    when equal to installed
  - `Notify()` wakes `Run`
- `store`: a real-SQLite test (as in `store_test.go`) for `update_checks`
  upsert and `ListUpdateChecks`, and a migration test for 0003.
- `homeassistant`: `CheckForUpdates` payload test via `httptest`.

## Implementation order

1. Migration 0003 and `Store` methods (`ListUpdateChecks`, `RecordChecks`),
   store tests, regenerate mocks.
2. `homeassistant.API.CheckForUpdates` and test.
3. `Clock` interface and the scheduler core: due computation, chunking,
   failure/backoff handling, `Tick` tests.
4. `Run` loop, `Notify()`, startup readiness and jitter; wire into `main.go`.
5. Call `Notify()` from the settings and update-config handlers; extend
   `GET /api/updateables` with `lastCheckedAt`, `lastCheckError`, and optional
   "check now" endpoint; regenerate spec and SDK.
6. Sighting writes (lands with the soak work if that ships first; the
   scheduler only needs the store method).
7. Site: show last-checked and error in the table.

## Open questions for Lucas

1. **PR 30**: close it in favour of this design, or keep its global 15-minute
   refresh as a stopgap until the scheduler lands?
2. **Tick and cache constants**: 30 s tick and 5 min entity-list cache are
   proposed; is up to 5 min for a newly added entity to be checked acceptable?
3. **Batch vs per-entity**: recommended batch with per-entity fallback. Prefer
   the simpler always-per-entity (more calls, trivially attributable errors)?
4. **Disabled or skipped entities**: should entities that are disabled in HA, or
   whose `skipped_version` equals `latest_version`, be excluded from checks?
5. **Retention**: keep `update_checks` rows for entities that vanished, as
   `update_configs` rows are kept, or prune after, say, 30 days?
6. **"Check now" endpoint**: include it in this work, or leave for later?
7. **Deprecation**: `update_entity` is deprecated for 2028.2.0. Accept that for
   now, or investigate the replacement before building on it?
