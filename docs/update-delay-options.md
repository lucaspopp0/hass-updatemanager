# Update delay ("how close to the cutting edge")

Status: implemented (sightings, soak gate, per-entity `min_age` and `hold`, UI); pre-release filter and external publish dates not built

## Problem

Users want to avoid buggy releases by waiting to see whether a release gets
follow-up fixes, and to choose how long to wait. The add-on currently treats
`update.*` state `on` as "install now" (`updatemanager/manager.go`), so any new
release is eligible as soon as Home Assistant sees it.

## Constraints from Home Assistant

Update entity attributes
([docs](https://contributors.home-assistant.io/core/entities/update/)):
`installed_version`, `latest_version`, `title`, `release_summary` (max 255
chars), `release_url`, `auto_update`, `in_progress`, `skipped_version`.

- **There is no release date.** We only see the version string.
- **Only the newest version is exposed.** We never see a list of versions.
- **Installing an older version is generally not possible.** `update.install`
  has an optional `version` for entities that support a specific version, but
  I believe the Supervisor-backed entities (Core, OS, Supervisor, add-ons) do
  not (from memory of the developer docs, not verified for each entity).
  `InstallUpdates` in `homeassistant/updateable.go` sends only `entity_id`.
- Skipping is owned by HA (`skipped_version`); an add-on cannot set it.
- Supervisor channels (stable/beta/dev) are a Supervisor-wide setting, not per
  entity.

Consequence: any delay mechanism must record when *we* first saw a version, or
fetch a date from an external source, and can only ever hold back the latest
version, not install an older one.

## Accepted approach

A **first-seen soak with a quiet period**. An update is eligible only when its
`latest_version` was first seen at least `min_age` ago. Because the clock is
keyed on the current `latest_version`, a new release arriving during the wait
starts a fresh clock, so quickly superseded releases are never installed.

### Behavior

- Setting `min_age` with a fixed set of choices, in the same style as the check
  intervals: `none, 6h, 1d, 3d, 7d, 14d`. A global default plus a per-entity
  override ("use default" clears it). Proposed default `1d` (my call, mirrors
  pnpm's default; adjust as desired).
- Per-entity `hold` flag: never auto-install while set (notify-only style).
- Pre-release filter, default on: ignore `latest_version` values that look like
  pre-releases (`b`, `rc`, `dev`, `-beta`, ...), with a manual override per
  entity. Heuristic, and mostly redundant on the Supervisor stable channel, so
  it mainly helps custom or HACS entities.
- On first ever run, seed existing latest versions as already aged so users
  are not blocked on day one.
- The table shows the gate state, e.g. "eligible in 2d 4h".

### Storage

Track only `first_seen_at`; there is no `published_at` column and no mode
setting.

```sql
CREATE TABLE updateable_versions (
    entity_id     TEXT NOT NULL,
    version       TEXT NOT NULL,
    first_seen_at TEXT NOT NULL,   -- UTC RFC 3339
    PRIMARY KEY (entity_id, version)
);
```

A row is kept for every version seen, not only the latest: history is cheap,
supports a "recent versions" view, and leaves room for churn-based rules
(for example "wait longer if several versions shipped this week") without a
migration. `min_age` (nullable) lives on the per-entity table, with the
default in `settings`, following `rearchitecture.md`.

### Design notes

- The scheduler writes `updateable_versions` on every check. Resolution is
  bounded by the check interval: a `1d` interval with a `6h` soak behaves like
  roughly `1d`. Validate or warn in the UI when `min_age < interval`.
- The gate lives in `updatemanager.CheckForUpdates`, so both the
  maintenance-window install and the `sensor.updatemanager_available_updates`
  count can choose whether to include held updates (suggest reporting
  "available" and "held" separately).
- Use a clock behind an interface so scheduler tests can use a fake clock, as
  planned in `rearchitecture.md`.
- No security bypass is possible today, since HA exposes no severity flag. The
  per-entity override to `none` plus manual install in HA is the escape hatch;
  call this out in the UI help text.
- The first-seen clock starts when we notice a version, not when it was
  published, so it can only delay, never install early.

### Suggested build order

1. Migration and store methods for `updateable_versions` and `min_age`.
2. Scheduler records sightings on each check.
3. Gate in `CheckForUpdates` with a fake-clock unit test.
4. API: `min_age` on update configs and settings, `hold`, eligibility fields.
5. UI: `min_age` dropdown, hold toggle, "eligible in ..." column.

## Alternatives considered

### How comparable tools do it

| Tool | Mechanism | Notes |
|------|-----------|-------|
| [Renovate `minimumReleaseAge`](https://docs.renovatebot.com/key-concepts/minimum-release-age/) | Wait N time after each version's publish date, per version. Held updates show as pending. | Needs a registry-supplied timestamp; if missing, the update is held by default. Security updates bypass. |
| [Dependabot `cooldown`](https://docs.github.com/en/code-security/dependabot/working-with-dependabot/dependabot-options-reference) | `default-days`, plus separate days for semver major/minor/patch, include/exclude lists. | Default 3 days even if unset. Security updates never delayed. Some ecosystems only support `default-days`. |
| pnpm `minimumReleaseAge` | Refuse versions published in the last N minutes. | Default 1 day per a [few](https://github.com/HugoRCD/renovate-config/pull/26) repos' notes. Registry-side date. I could not confirm an npm equivalent. |
| [Watchtower](https://containrrr.dev/watchtower/arguments/) | Monitor-only mode and per-container label overrides, but no age or cooldown option that I found. | Closer to "notify instead of install". |

The common pattern is a per-version age gate with a global default, optional
per-item override, optional per-bump-size values, and a security bypass. All
of them rely on an upstream timestamp, which we mostly lack.

### Comparison

| Option | Effort | Reliability | User complexity | Outcome |
|--------|--------|-------------|-----------------|---------|
| Strict per-version age, first-seen clock | Low | Medium (never early) | Low | Same rule as the accepted approach, since only the latest version is exposed |
| External publish date | High | Patchy | Low | Deferred |
| Pre-release filter | Low | Medium | Low | Accepted, part of v1 |
| Hold / notify only | Low | High | Low | Accepted, part of v1 |
| Minor holdback ("wait for .1") | Low | Medium | Low | Deferred |
| Per-bump-size delays | Medium | Medium | Higher | Deferred |
| N-1 policy | n/a | Not feasible | n/a | Rejected |

### Strict per-version age (Renovate style)

Each version has its own clock; it is eligible once that version is `min_age`
old. With only the latest version exposed and installable, this is the same
rule as the accepted approach when the clock is first-seen time: a newer
version has its own fresh clock either way. Two modes would therefore behave
identically, so there is no mode setting. They would only differ with real
publish dates (next section) or if older versions could be installed.

### External publish date

Resolve a date from `release_url` or per-integration knowledge, and store it as
a nullable `published_at` on `updateable_versions`, with `first_seen_at` as the
fallback. More accurate and matches Renovate semantics, but:

- `release_url` is optional and unstructured, and each of core, OS, Supervisor
  and HACS entities needs its own handling.
- It adds an outbound network dependency and failure modes, and coverage would
  be uneven, so the UI would need to show which clock was used.

Candidate sources, all untested against a real HA instance:

1. A `release_url` of the form `github.com/<owner>/<repo>/releases/tag/<tag>`,
   via `GET /repos/<owner>/<repo>/releases/tags/<tag>` (`published_at`).
   Unauthenticated limit is 60 requests/hour per IP, enough for one lookup per
   new version; cache and back off on 403/429.
2. For add-ons with a repo or changelog link, derive `<owner>/<repo>` and try
   the tag as `v<version>` then `<version>`, accepting exact matches only.
3. Docker Hub tag `last_updated` for add-on images hosted there; unavailable on
   GHCR or Quay.
4. Otherwise NULL. Core and OS release URLs point at pages with no verified way
   to extract a date, so they would stay on first-seen unless hard-coded to
   their GitHub releases.

Deferred: if added later, it is a nullable column plus a best-effort resolver
that runs after a new version row is inserted, never blocking the check loop.
Adding a `delay_mode` setting would only make sense then.

### Minor holdback ("wait for the .1")

Don't take `X.Y.0`; wait until `X.Y.1` or later exists, detected from the
version string (patch > 0, or the third component for CalVer such as
`2026.12.2`). Matches how many users already behave, but relies on versioning
conventions. Deferred.

### Per-bump-size delays (Dependabot style)

Different waits for major, minor and patch, by diffing installed and latest
versions. Needs version parsing with a fallback for unparseable versions, and
three settings instead of one. Deferred.

### N-1 policy (stay one release behind)

Rejected: HA exposes only the latest version, and Supervisor-backed update
entities generally can only install the latest, so we could remember the
previous version but could not install it.

## Open questions

- Default soak (`1d` proposed) and the fixed choice set.
- Do held updates count in the `available_updates` sensor?
- Is a pre-release filter wanted in v1, given Supervisor channels already
  filter for most entities?

## Implementation notes (automatic installation)

- `updatemanager.Manager.Run` polls every minute, evaluates each pending
  update with `autoinstall.Evaluate` and installs the eligible ones inside the
  maintenance window, then restarts Home Assistant. A failed install is retried
  after 15 minutes; transient errors are logged and never stop the loop.
- Gate order: `hold` wins, then `min_age` (per-entity override, else the
  default, `none` meaning no wait). A version that the scheduler has not seen
  yet waits; an unparseable `min_age` falls back to the 1d default so it can
  never cause an early install.
- Migration `0004` adds `update_configs.min_age`/`hold` and
  `updateable_versions`. The first sightings write ever stamps everything it
  sees with the Unix epoch, so updates pending before the upgrade are not held.
- The `sensor.updatemanager_available_updates` count includes waiting and held
  updates (what Home Assistant reports as available); `GET /api/updateables`
  exposes `autoInstall` and `eligibleAt` to tell them apart. This settles the
  open question above in favour of "count all", since it needs no new sensor.
- Update configs may now omit `refresh_cadence` to keep the default cadence.
- The maintenance window is still the hard-coded 17:00 to 19:00 in `main.go`;
  making it configurable is a follow-up.
