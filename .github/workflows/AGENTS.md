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

- `pr.yml` and `push.yml` start with a `detect-changes` job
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

- `trunk` is the PR base. `main` is the release branch (default branch, protected,
  bot-only writes).
- `promote.yml` merges `trunk` into `main` (merge commit) on every push to `trunk`
  (`.github/scripts/promote.sh`). It must push with the app token, or `push.yml`
  won't run.
- `push.yml` (on `main`) does all versioning, tagging, image publishing and
  releases. `main` owns `smart-switches/config.yml`'s `version:` and
  `smart-switches/CHANGELOG.md`; never edit them in PRs.
- `bot-change` on push is true only for the bot's own `[bot] ...` commits, so
  promotions are still released.
