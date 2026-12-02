# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [Unreleased]

### Added

- Nothing yet.

### Fixed

- Nothing yet.

## [0.8.0] - 2026-12-02

> New in this cycle: the `iban` sub-module ships as **v0.8.0**. The other
> sub-modules are unchanged since v0.6.0 and are not re-tagged.

### Added

- `iban` sub-module with validated `IBAN` and `BIC` value types: ISO 7064 mod-97
  check digits plus national format check (via `code.pfad.fr/swift`), private-value
  wrappers, electronic `String()` form for JSON and SQL (`sql.Scanner`/`driver.Valuer`),
  and a log-safe `Masked()` form.

### Changed

- CI lint stack raised to v2.15.0 (action `version:` pin, was v2.14.0), with the errorfamily `wrapcheck` exemption added to `.golangci.yml` (`- go-error-family.` import-path sig — the fleet convention; v2.15's signature-based wrapcheck otherwise flags errorfamily constructors as unwrapped externals). Verified green locally with the v2.15.0 binary across the root and the nanoid, locale, money, datapoint, and examples sub-modules.
- Updated `go-branded-id` to v0.7.1.

## [0.7.1] - 2026-11-04

Maintenance release: no new API.

### Changed

- Upgraded Go runtime and module dependencies across all modules; CI toolchains aligned with the Go 1.27 module floor.
- Converged the golangci-lint configuration.

### Fixed

- `types`: simplified time handling and hardened SQL scan/valuer paths.
- `scanutil`: stricter scanning of unsupported source types.
## [0.7.0] - 2026-07-23

> Sub-modules (`nanoid`, `locale`, `money`, `datapoint`, `examples`) ship as **v0.6.0** in this cycle.

### Changed

- Migrated to Go 1.27 `encoding/json/v2` across all packages (requires `GOEXPERIMENT=jsonv2` on Go 1.26.x)
- Centralized JSON marshal/unmarshal through `types.MarshalJSON`/`types.UnmarshalJSON` helpers (`importance`, `tag`, `temporal`, `projectcore`)
- Adopted `slices.Clone` and idiomatic slice construction throughout
- Updated `go-branded-id` to v0.3.2
- Updated all dependency versions across all modules
- Tightened `golangci-lint` configuration and applied gosec G115 compliance fixes

### Added

- `flake.nix` build automation with `build`, `test`, `lint`, and `format` checks (replaces justfile)
- `FEATURES.md` and `TODO_LIST.md`

### Removed

- Deprecated justfile in favor of `flake.nix`
- Generated HTML report assets from repository

## [0.6.0] - 2026-06-12

### Added

- Shared `Address` type (`address/`) with validated postal address fields
- Shared `Contact` type (`contact/`) with name, email, phone, website, address
- `examples/` module with documentation and working programs
- Nix format and build checks

## [0.5.0] - 2026-05-28

### Added

- Modularized monolith into 6 semi-independent sub-modules for dependency isolation
- Generic `ScanEnum[T]` for iota-based enum `sql.Scanner` support (`scanutil/`)
- `docs/DOMAIN_LANGUAGE.md` for ubiquitous language documentation
- `CONTRIBUTING.md`
- `datapoint/` module as standalone sub-module

### Changed

- Upgraded `go-branded-id` v0.1.0 to v0.3.0
- Migrated `golangci-lint` config to v2 format
- Enhanced `bounded.UnmarshalJSON` error messages

### Removed

- `programminglanguage/` package — use [go-enry](https://github.com/go-enry/go-enry) for language detection; plain `[]string` in `projectcore.ProjectCore.Languages`

## [0.4.0] - 2026-05-07

### Changed

- Transitioned to open-source MIT license (fixed from PROPRIETARY)
- Switched release tags from date-based to SemVer format
- Resolved root module dependencies from GitHub (removed local `replace` scaffolding)

### Added

- `POLICY.md` — versioning, breaking changes, deprecation, security, contribution policies
- `SUPPORT.md` — user support guide
- `SECURITY.md` — security policy
- GitHub issue templates and PR template
- Dependabot configuration
- CI security scanning via govulncheck

## [0.3.0] - 2026-05-04

### Added

- `projectcore/` package — composite project metadata type
- `tag/` package — validated string label with `^[A-Za-z0-9-]+$` constraint
- `importance/` package — uint8 0-100 with named classification levels
- `Tags` slice type with `Strings`, `IsEmpty`, `Contains` helpers
- Importance arithmetic, comparison, and helper methods
- Sentinel errors for importance, tag, and projectcore types
- `flake.nix` for reproducible Nix builds
- Ecosystem architecture docs and cross-project planning

## [0.2.0] - 2026-04-30

### Changed

- Extracted `ID[B, V]` into standalone [`go-branded-id`](https://github.com/larsartmann/go-branded-id) library
- Renamed nanoid functions to idiomatic Go names

### Added

- Encoding interface fallbacks for non-primitive ID value types
- Nix flakes migration proposal

## [0.1.0] - 2026-04-05

### Added

- Initial release with core types: enums, types, bounded, actor, temporal, nanoid, locale, money
- `pkg/errors` centralized error definitions
- `validate` Validator interface
- `scanutil` SQL scan helpers
- `version` build metadata
- `testutil` test utilities
