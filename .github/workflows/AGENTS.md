# Workflow Agent Guide

Conventions for the GitHub Actions workflows in this directory.

## Style

- **Steps:** write each step as a `-` on its own line, with the keys indented
  beneath it. Give every step a `name`, except a step that uses an action whose name
  already says what it does (for example `actions/checkout` or `actions/setup-go`),
  where a bare `uses:` is fine. `run` steps and actions with non-obvious effects
  always get a `name`.

  ```yaml
  steps:
    -
      uses: actions/checkout@v5
    -
      name: Test
      run: make test-server
  ```

- Set `defaults.run.shell: bash` at the top of every workflow.
- Leave a blank line after `jobs:`.
- Pin actions to a major version tag (`actions/checkout@v5`), not `@main`.
- Set `permissions` explicitly, as narrow as the workflow needs (`contents: read`
  unless it must write). Reusable workflows can't gain permissions their caller
  doesn't grant.
- Quote `if:` expressions as `${{ ... }}`.

## Gating on changed paths

- `pr.yml` starts with a `detect-changes` job
  (`detect-changes.yml`, built on `dorny/paths-filter`). Gate downstream jobs with
  `if: ${{ needs.detect-changes.outputs.<filter> == 'true' }}`.
- When a reusable workflow is added, add its own file to the matching filter in
  `detect-changes.yml`, so editing the workflow runs it.
- `detect-changes` also reports `bot-change` (the actor is a `[bot]`). Use it to
  avoid loops, for example skipping rebuilds on a bot's own commit.

## Reusable workflow contract

- Declare secrets under `workflow_call.secrets` and pass them from the caller with
  `secrets: inherit`.
- Expose results through `workflow_call.outputs`, backed by job `outputs`.
- A workflow that may change files reports it with a `pushed-changes` output
  (`'true'` / `'false'`).

## Branches

- `main` is the PR base (default branch). `release` is the release branch
  (protected, bot-only writes).
- `promote.yml` runs on every push to `main` and does all promotion and release
  work. A promotion that touches `update-manager/` or `.github/workflows/` is a
  release: it computes the version, builds and pushes images, then lands a single
  merge commit on `release` that also carries the version bump (subject
  `[bot] vX.Y.Z`), then tags the promoted `main` commit (tags live on `main`, and versions are counted from `main`,
  not on the bump commit) and releases it. Any other promotion is a plain
  merge commit. `release` owns `update-manager/config.yml`'s `version:` and
  `update-manager/CHANGELOG.md`; never edit them in PRs.
- `next-version.yml` and `version-update.yml` take `merge-sha` (the commit being
  promoted); versions are counted from that `main` commit.
- Pushes to `release` run no workflow. The bump is part of the promotion commit, so
  there's nothing left to do after it.
