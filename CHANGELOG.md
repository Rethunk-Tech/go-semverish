# Changelog

Notable changes to `go-semverish`. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.2] - 2026-12-15

### Changed

- Dependency and CI updates; no change to the exported API.

## [0.3.1] - 2026-11-21

### Fixed

- `Parse` refuses a version whose `String` would exceed `MaxLen` and not re-parse.

## [0.3.0] - 2026-11-07

### Added

- `MaxLen`, the longest version `Parse` reads.

### Fixed

- `Parse` refuses a version over 256 bytes and no longer splits on every dot.

## [0.2.0] - 2026-10-30

### Added

- `Equal` reports two version strings as the same version when both parse and compare equal, and otherwise only when they are identical.

## [0.1.0] - 2026-10-29

### Added

- `Compare`, `Parse` and `Version.Compare` order SMAPI-style versions: two to four numbers, `.` and `-` prerelease separators, `unofficial` lowest.
- `Version.String` writes a parsed version back as `M.m.p[.platform][-pre][+build]`.
- `CompareDotNet` orders versions the way .NET's `System.Version` does.

[Unreleased]: https://github.com/Rethunk-Tech/go-semverish/compare/v0.3.1...HEAD
[0.3.1]: https://github.com/Rethunk-Tech/go-semverish/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/Rethunk-Tech/go-semverish/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/Rethunk-Tech/go-semverish/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/Rethunk-Tech/go-semverish/releases/tag/v0.1.0
