# Changelog

All notable changes to SatIntel are documented here.

## [Unreleased]

## [1.4.0] - 2026-12-28

### Added
- `-tle` now accepts files containing several TLE records (mixed 2-line and 3-line records). Text output prints one block per satellite; `-json` returns an array. Single-record output is unchanged.
- `-tle -` reads TLE data from standard input.
- `-no-color` flag, and support for the `NO_COLOR` environment variable, to disable ANSI colors in text output.
- `osint.ParseTLESet` and `osint.ParseTLESetFile` for parsing multi-record TLE data, with unit tests.
- CI now tests Go 1.22 and the current stable Go release, and checks formatting with `gofmt`.

### Fixed
- TLE files that start with a UTF-8 byte-order mark (BOM) were misread: a 2-line file was treated as a 3-line file and `-verify` reported a checksum mismatch. The BOM is now ignored.
- The interactive TLE parser's plain-string mode printed an empty TLE box when the entered lines were invalid; it now reports the parse error.

### Behavior changes
- `-tle` on a file with more than 3 non-blank lines previously failed with "expected 2 or 3 lines"; it now parses all records in the file.
- In 3-line records, a leading `0 ` on the name line (the 3LE convention) is stripped, so `0 ISS (ZARYA)` is reported as `ISS (ZARYA)`.

## [1.3.0] - 2026-12-28

### Added
- `-derived` flag: shows approximate derived orbital parameters (period, semi-major axis, perigee/apogee/mean altitude, orbit regime, epoch as UTC) computed from mean motion and eccentricity; available in text and JSON output.
- `-verify` flag: validates the modulo-10 checksum of both TLE lines and exits with code 3 on a mismatch.
- `osint.TLELineChecksum`, `osint.VerifyTLEChecksums`, `osint.DeriveOrbit`, and `osint.EpochToTime` helpers, with unit tests.
- `CHANGELOG.md`.

### Changed
- `ParseTLEFile` now ignores blank lines and tolerates CRLF line endings.
- `-version` now reports `1.3.0`, matching the v1.3.0 release tag.

## [1.2.0]

- Scriptable `-tle`, `-norad`, `-json`, `-timeout`, and `-version` flags.
