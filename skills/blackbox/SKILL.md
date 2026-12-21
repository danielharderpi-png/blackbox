---
name: blackbox
description: >-
  Deterministic flight recorder for AI coding sessions using the local `blackbox`
  (or `bbox`) CLI. Use to initialize `.blackbox.yml`, arm a pre-session snapshot,
  audit changes and verify your own summary against reality (`blackbox verify`),
  or revert individual files to the armed baseline.
---

# Blackbox Flight Recorder

`blackbox` (alias `bbox`) snapshots a repository before an AI coding session and
audits what actually changed afterwards, including exact line counts, policy
violations, and claim-vs-reality checks against your summary.

## Prerequisites

`blackbox` (or `bbox`) must be installed on `PATH`.

## Core Workflow

### 1. Initialize policy (first time in a repo)

```sh
blackbox init
```

Creates a default `.blackbox.yml` and adds `.blackbox/` to `.gitignore`.

### 2. Arm a snapshot before making edits

```sh
blackbox arm
```

Hashes every tracked file, stores compressed baselines in `.blackbox/`, and
snapshots `.blackbox.yml` to `.blackbox/policy.snapshot.yml` for tamper
protection.

### 3. Verify your work after edits

```sh
blackbox verify --summary "I updated app.js and refactored database.js."
blackbox verify --summary-file summary.md
```

Prints an audit receipt with:
- **Verified claims**: files your summary mentioned that actually changed
- **Phantom claims**: files your summary mentioned that did not change
- **Unreported mutations**: files that changed but were omitted from your summary
- **Identifiers**: backticked symbol names (e.g. `` `cmdArm` ``) checked against changed lines
- **Policy alerts**:
  - `[NO-FLY]`: a path matching `no_fly_zones` was added, modified, or deleted
  - `[SENSITIVE]`: an added line matched `sensitive_patterns`
  - `[POLICY TAMPER]`: `.blackbox.yml` was modified or deleted after `arm`

Exit codes: `0` ok, `1` policy violations, `2` error.

### 4. Revert a single file

```sh
blackbox revert <path>
```

Restores a modified file to its armed baseline, or deletes a file created after
`arm`. Refuses binaries over 5 MB whose baseline was not stored.
