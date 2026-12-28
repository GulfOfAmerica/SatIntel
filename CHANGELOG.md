# Changelog

All notable changes to SatIntel are documented here.

## [Unreleased]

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
