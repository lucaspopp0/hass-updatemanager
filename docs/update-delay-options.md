# Update delay ("how close to the cutting edge")

Status: research only, nothing implemented

## Problem

Users want to avoid buggy releases by waiting to see whether a release gets
follow-up fixes, and to choose how long to wait. The add-on currently treats
`update.*` state `on` as "install now" (`updatemanager/manager.go`), so any new
release is eligible as soon as Home Assistant sees it.

## What Home Assistant gives us

Update entity attributes
([docs](https://contributors.home-assistant.io/core/entities/update/)):
`installed_version`, `latest_version`, `title`, `release_summary` (max 255
chars), `release_url`, `auto_update`, `in_progress`, `skipped_version`.

Key facts:

- **There is no release date.** Nothing tells us when `latest_version` was
  published. We only see the version string.
- **Only the newest version is exposed.** We never see the list of versions, so
  we cannot ask "what was the previous release" or "was 2026.12.2 followed by
  2026.12.3".
- Skipping is owned by HA (`skipped_version`); an add-on cannot set it.
- `release_url` often points at a GitHub release, which does carry a date, but
  the URL format varies per integration.
- The add-on's HA state is also affected by Supervisor channels
  (stable/beta/dev), which are a Supervisor-wide setting, not per entity.

Consequence: any delay mechanism must either (a) record when *we* first saw a
version, or (b) fetch a release date from an external source.

## How comparable tools do it

| Tool | Mechanism | Notes |
|------|-----------|-------|
| [Renovate `minimumReleaseAge`](https://docs.renovatebot.com/key-concepts/minimum-release-age/) | Wait N time after each version's publish date, per version. Held updates show as pending. | Needs a registry-supplied timestamp; if missing, the update is held by default. Security updates bypass. |
| [Dependabot `cooldown`](https://docs.github.com/en/code-security/dependabot/working-with-dependabot/dependabot-options-reference) | `default-days`, plus separate days for semver major/minor/patch, include/exclude lists. | Default 3 days even if unset. Security updates never delayed. Some ecosystems only support `default-days`. |
| pnpm `minimumReleaseAge` | Refuse versions published in the last N minutes. | Default 1 day per a [few](https://github.com/HugoRCD/renovate-config/pull/26) repos' notes. Registry-side date. I could not confirm an npm equivalent. |
| [Watchtower](https://containrrr.dev/watchtower/arguments/) | Monitor-only mode and per-container label overrides, but no age or cooldown option that I found. | Closer to "notify instead of install". |

Takeaways: the established pattern is **a per-version age gate with a global
default, optional per-item override, optional per-bump-size values, and a
security bypass**. All of them rely on an upstream timestamp, which we mostly
lack.

## Options

### A. Minimum age since first seen (soak time)

Record `first_seen_at` per `(entity_id, latest_version)` the first time the
scheduler observes that version. An update is eligible when
`now - first_seen_at >= min_age`.

- Needs one table, e.g. `seen_versions(entity_id, version, first_seen_at)`,
  written by the scheduler from `rearchitecture.md`. Faster check intervals
  give a tighter `first_seen_at`; the error is at most one check interval.
- Caveats: the clock starts when we first notice, not when it was published, so
  a release that is already 5 days old on first install looks brand new. The
  add-on being off or the entity vanishing delays or loses history. Mitigation:
  on first ever run, seed existing latest versions with a backdated timestamp
  (treat as "old enough") so users are not blocked on day one.
- Effort: low. Reliability: medium (conservative error only: it can delay,
  never install early). User complexity: low, one number.

### B. Real publish date from an external source

Resolve a date from `release_url` (GitHub releases API `published_at`) or
per-integration knowledge (Docker Hub tag push time for add-ons).

- More accurate, matches Renovate semantics.
- `release_url` is optional and unstructured; GitHub unauthenticated rate
  limits apply; core, OS, Supervisor and HACS entities each need handling;
  adds outbound network dependency and failure modes.
- Effort: high and ongoing. Reliability: high where it works, patchy overall.
- Best used as an **optional refinement** of option A: use the real date when
  resolvable, otherwise fall back to `first_seen_at`.

### C. Skip releases that were quickly superseded

If a new `latest_version` appears while an older one is still inside its soak
window, the older one is dropped and the clock restarts for the new one. This
falls out of option A for free, since the age is keyed on the current
`latest_version`.

An optional, stricter variant is to **require stability**: eligible only when
`latest_version` has not changed for N time (a "quiet period"). That directly
expresses "wait to see if there are follow-up fixes", and is arguably the right
primary semantic for this feature: the clock resets whenever a newer version
appears, so a fast-follow patch release pushes the install back.

- Effort: trivial on top of A (a `latest_changed_at` per entity rather than per
  version). Reliability: same as A. Complexity: low, but needs one-line help
  text to explain it differs from Renovate-style age.

### D. Version-based filtering (stable-only / pre-release)

Parse `latest_version` and ignore pre-release tags (`b`, `rc`, `dev`,
`-beta`, etc.).

- HA Core betas arrive as `2026.12.0b3`, add-ons use arbitrary strings. Parsing
  is a heuristic; there is no single scheme, so use "looks like pre-release"
  regexes with a manual override.
- Mostly redundant for users on the Supervisor stable channel, which already
  filters, so value is mainly for custom or HACS entities.
- Effort: low. Reliability: medium. Complexity: low (a checkbox, default on).

### E. N-1 policy (stay one release behind)

Install only the previous release rather than the newest.

- **Not feasible** with the data available: HA exposes only the latest version,
  and update entities can generally only install latest. We would have to
  remember the previous version ourselves and could not install it anyway.
- A workable approximation for semver-ish versions is a **minor-version
  holdback**: don't take `X.Y.0`, wait until `X.Y.1` or later exists. This is
  detectable from the version string (patch > 0, or for CalVer such as
  `2026.12.2`, the third component), and matches how many users already behave
  ("wait for the .1"). Effort: low, reliability: medium, because it relies on
  versioning conventions.

### F. Per-bump-size delays (Dependabot style)

Different waits for major, minor, patch, by diffing installed and latest
versions. Useful where patches are safe and majors risky.

- Requires version parsing, so it inherits D's heuristics, and it needs a
  fallback for unparseable versions (use the default wait).
- Effort: medium. Complexity: higher (three numbers). Defer.

### G. Manual approval and pinning

Notify instead of installing (Watchtower monitor-only style), or let the user
"hold" an entity indefinitely. Orthogonal to age; cheap since the manager
already gates installs. Worth having as a per-entity `hold` flag.

## Comparison

| Option | Effort | Reliability | User complexity | Notes |
|--------|--------|-------------|-----------------|-------|
| A. First-seen soak | Low | Medium (never early) | Low | Core of the feature |
| B. External publish date | High | Patchy | Low | Optional refinement |
| C. Quiet period / supersede | Trivial atop A | Medium | Low | Matches the stated goal |
| D. Pre-release filter | Low | Medium | Low | Default on |
| E. Minor holdback ("wait for .1") | Low | Medium | Low | Opt-in |
| F. Per-bump delays | Medium | Medium | Higher | Defer |
| G. Hold / notify only | Low | High | Low | Escape hatch |

## Recommendation

Ship in phases, sharing the existing per-entity-override-with-default pattern
from `rearchitecture.md` (and the same `settings` / per-entity table style):

1. **v1: quiet-period soak (A + C).** Setting `min_age` with a fixed set of
   choices, in the same style as the check intervals: `none, 6h, 1d, 3d, 7d,
   14d`, a global default plus per-entity override. Semantics: an update is
   eligible only when its `latest_version` has been the same for at least
   `min_age` (the clock resets when a newer version appears, which covers
   "skipped because quickly superseded"). Seed existing versions as already
   aged on first run. Show "eligible in 2d 4h" in the table. Proposed default:
   `1d` (my call, mirrors pnpm's default; adjust as desired).
2. **v1 add-ons: pre-release filter (D)**, default on, and a per-entity
   **hold** flag (G).
3. **Later, if wanted:** minor holdback (E), then external publish dates (B)
   for GitHub-backed entities, then per-bump delays (F).

Skip N-1 as stated: it cannot be done reliably here.

### Design notes for v1

- Storage: `updateable_versions(entity_id, latest_version, first_seen_at)` or
  simpler `latest_seen(entity_id, version, since)`, updated by the scheduler on
  every check. Column `min_age` (nullable) on the per-entity table, default in
  `settings`.
- Gate lives in `updatemanager.CheckForUpdates`, so both the maintenance-window
  install and the `sensor.updatemanager_available_updates` count can choose
  whether to include held updates (suggest reporting "available" and "held"
  separately).
- Use a monotonic-safe UTC clock source behind an interface so the scheduler
  tests can use a fake clock, as planned.
- No security bypass is possible today, since HA exposes no severity flag. The
  per-entity override to `none` plus manual install in HA is the escape hatch;
  call this out in the UI help text.
- Interplay with check frequency: the soak resolution is bounded by the check
  interval, so a `1d` interval with a `6h` soak behaves like roughly `1d`.
  Validate or warn in the UI when `min_age < interval`.

## Choosing between the two, and the version store

Decision: store every sighting (not just the latest) and let the mode be a
setting, global with per-entity override. Schema sketch:

```sql
CREATE TABLE updateable_versions (
    entity_id     TEXT NOT NULL,
    version       TEXT NOT NULL,
    first_seen_at TEXT NOT NULL,   -- UTC RFC 3339
    published_at  TEXT,            -- optional, from option B when resolvable
    PRIMARY KEY (entity_id, version)
);
```

Modes (`delay_mode`): `quiet_period` (latest version unchanged for `min_age`)
and `version_age` (the latest version is at least `min_age` old).

Caveat found while specifying this: because HA exposes and installs only the
latest version, the two modes give **identical results** when the clock is
first-seen time. Both reduce to "latest_version first seen at least `min_age`
ago". The earlier claim that they differ when a newer version lands inside the
window was wrong: the newer version has its own fresh clock in either mode.
They diverge only if (a) `version_age` uses a real publish date (option B), so
a version published long ago but first seen today can pass immediately, or (b)
we could install a specific older version, which HA does not offer. So a
user-facing choice is only meaningful as "first seen" vs "publish date", with
publish date falling back to first seen. The history table is still worth
keeping: it enables the publish-date mode, a "recent versions" view in the UI,
and churn-based rules such as "wait longer if N versions shipped in 7 days".

## Populating `published_at`

Always nullable; `first_seen_at` is the fallback. Resolution runs as a
separate, best-effort step after a new `updateable_versions` row is inserted,
never blocking the check loop:

1. **GitHub release URL.** If `release_url` matches
   `github.com/<owner>/<repo>/releases/tag/<tag>`, call
   `GET /repos/<owner>/<repo>/releases/tags/<tag>` and store `published_at`.
   Unauthenticated limit is 60 requests/hour per IP, plenty for one lookup per
   new version; cache results and back off on 403/429. An optional user-supplied
   token raises the limit.
2. **Repo from the entity.** For add-ons whose `release_url` is a changelog or
   repo link, derive `<owner>/<repo>` and try the tag as `v<version>` then
   `<version>`. Heuristic, so accept only exact tag matches.
3. **Docker Hub tag time** for add-on images hosted there (`last_updated` on
   the tag), as Renovate does. Not available on GHCR or Quay.
4. **Otherwise leave NULL.** Home Assistant Core and OS release URLs point at
   blog or release-notes pages whose dates I have not verified a reliable way to
   extract, so they likely stay on first-seen unless special-cased (Core and OS
   both publish GitHub releases, which would be a hard-coded mapping).

Per-entity coverage will be uneven, so the UI should show which clock was used
("published 3d ago" vs "first seen 3d ago"). Treat the sources above as
untested until prototyped against a real HA instance.

## Open questions

- Quiet period vs strict per-version age: see "Choosing between the two"
  below. Short version: they only diverge if we can install an older version.
- Default soak (`1d` proposed) and the fixed choice set.
- Do held updates count in the `available_updates` sensor?
- Is a pre-release filter wanted in v1, given Supervisor channels already
  filter for most entities?
