# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-12-30

### Changed

- Audit reports configured security values that cannot be verified in an
  `unknowns` JSON array or table output, and exits with code 1 instead of
  treating them as false. Unknowns are distinct from confirmed drift
  (**behavior change**: an audit with `drift_count` 0 can now exit with code 1;
  read `drift_count` and `unknowns` from `--format json` to tell them apart).
- Snapshots omit unknown security values instead of recording them as false
  (**behavior change**: an omitted field is not evidence that the feature is
  disabled, and audit does not check fields missing from the manifest).

### Known limitations

- `dependabot_alerts` still treats a 404 from the `vulnerability-alerts`
  endpoint as disabled rather than unknown. GitHub returns 404 both when alerts
  are disabled and when the credentials cannot read the setting, so a disabled
  result for this field may need confirming separately.

## [0.1.3] - 2026-05-21

### Added

- `common_files` manifest section: `sync` copies the listed files and
  directories from the template repository, and `audit` reports missing or
  changed files as drift.
- Unit tests for the extension packages and a CI workflow that runs them.

## [0.1.2] - 2026-05-17

### Added

- `create` now accepts `OWNER/REPO` as the positional argument in addition to
  plain `REPO`; the authenticated user is used as owner when only a repo name
  is given (backward-compatible).

### Changed

- Enhanced `--help` output for all 9 commands (`create`, `list`, `search`,
  `audit`, `sync`, `fetch`, `snapshot`, `explain`, and root): every command
  now has a richer `Long` description and an `Examples` block, inspired by the
  `gh repo create` style.
- `create` now derives the `private` value sent to the GitHub API from
  `settings.visibility` in the manifest (`private` or `internal` → `true`,
  anything else → `false`) instead of a flag.

### Removed

- `--private` flag from `create` (**breaking change** — scripts using
  `--private` will receive an "unknown flag" error; set
  `settings.visibility: private` in the manifest instead).

## [0.1.1] - 2026-05-17

### Added

- Two new security manifest fields: `private_vulnerability_reporting` (toggles
  private vulnerability reporting via the GitHub API) and `dependency_graph`
  (toggles the dependency graph; always enabled for public repos).

### Changed

- `sync` and `audit` now treat `description` and `topics` as **seed-only**
  fields: they are applied once at repo creation and left untouched once the
  repo owner has customised them.
- Updated root command help text to better explain the tool's purpose and its
  three core workflows (`create`, `audit`, `sync`).

### Fixed

- Removed the placeholder `value` field from secrets in manifest output
  (`snapshot`). Secret values cannot be read from the GitHub API; the field
  was misleading and is now omitted.

## [0.1.0] - 2026-05-17

### Added

- All 9 commands: `create`, `snapshot`, `audit`, `sync`, `list`, `search`,
  `fetch`, `explain`, and `completion`.
- Full manifest schema: `settings`, `topics`, `environments`, `variables`,
  `secrets`, `actions`, and `security`.
- `--format table|json` for `list`, `search`, and `audit`.
- `--include-archived` for `list` and `search`.
- Strict YAML parsing and enum validation.

[Unreleased]: https://github.com/rpothin/gh-template/compare/v0.2.0...HEAD
[0.1.0]: https://github.com/rpothin/gh-template/releases/tag/v0.1.0
[0.1.1]: https://github.com/rpothin/gh-template/releases/tag/v0.1.1
[0.1.2]: https://github.com/rpothin/gh-template/compare/v0.1.1...v0.1.2
[0.1.3]: https://github.com/rpothin/gh-template/compare/v0.1.2...v0.1.3
[0.2.0]: https://github.com/rpothin/gh-template/compare/v0.1.3...v0.2.0
