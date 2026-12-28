# SatIntel

[![CI](https://github.com/GulfOfAmerica/SatIntel/actions/workflows/ci.yml/badge.svg)](https://github.com/GulfOfAmerica/SatIntel/actions/workflows/ci.yml)

```
 .       .                   .       .      .     .      .                      .              .
    .           .            .     ________
                  .               /////////                .         .      .       .       .          .
        .   ________   .  .      /////////     .    .
           |.____.  /\         /////////    .                      .               .               .
  .       //      \/  |\     /////////
         //          \ |  \ /////////         _______ _______ _______ _____ __   _ _______ _______       .
        ||           | |  ///////// .     .   |______ |_____|    |      |   | \  |    |    |______ |
   .    ||           | |//  /////             ______| |     |    |    __|__ |  \_|    |    |______ |_____  .
        \\         / //     \/   .
          \\.___./ //\      ,_\     .     .                                                            .
  .       .    \ //////\   /    \                 .    .      Satellite OSINT CLI Tool          .            .
          .    ///////// \|      |    .
       .      ///////// .  \ __ /          .               Made by Angelina Tsuboi (G4LXY)              .
 .           /////////                              .               .                   .
   .   .    /////////     .     .                           .                   .                   .     .
           --------   .                  ..             .               .                .
    .        .         .                       .                                 .                .
```

#### SatIntel is a OSINT tool for satellite reconnaissance made with Golang. The tool can extract satellite telemetry, receive orbital predictions, and parse TLEs.

### Features
- Satellite Catalog Retrieval from NORAD ID or Selection Menu
- Display Satellite Telemetry
- Visual and Radio Orbital Predictions
- Parse Two Line Elements (TLE)

### Preview
<img src="https://github.com/ANG13T/SatIntel/blob/main/assets/image.png" alt="SatIntel Image" width="600"/>

### Usage
Make an account at [**Space Track**](https://space-track.org) save username and password.

Create an account at [**N2YO**](https://n2yo.com) and save API key.

The CLI will prompt for both Space Track and N2YO credentials if none are present in your environmental variables. To export your credentials enter the following commands:
```bash
$ export SPACE_TRACK_USERNAME="YOUR_USER_NAME"
$ export SPACE_TRACK_PASSWORD="YOUR_PASSWORD"
$ export N2YO_API_KEY="YOUR_API_KEY"
```

To build from source, you will need Go installed.

```bash
go build ./...
go run .
```

### Scriptable CLI Flags
In addition to the interactive menu, SatIntel supports non-interactive flags for scripting and offline TLE inspection:

```bash
# Parse a local 2-line or 3-line TLE file (no Space-Track/N2YO credentials required)
go run . -tle txt/test/example_tle.txt

# Export a parsed TLE record as structured JSON
go run . -tle txt/test/example_tle.txt -json

# Fetch the latest TLE for a NORAD ID from Space-Track with a custom HTTP timeout
go run . -norad 25544 -timeout 20s -json

# Show approximate derived orbital parameters (period, altitudes, regime, epoch)
go run . -tle txt/test/example_tle.txt -derived

# Verify TLE line checksums (exit code 3 if a checksum does not match)
go run . -tle txt/test/example_tle.txt -verify -json

# Print version info (text or JSON)
go run . -version
go run . -version -json
```

| Flag | Default | Description |
|---|---|---|
| `-tle <file>` | *(empty)* | Parse a local 2-line or 3-line TLE file offline |
| `-norad <id>` | *(empty)* | Fetch the latest TLE for a NORAD catalog ID from Space-Track |
| `-json` | `false` | Emit structured JSON output for non-interactive commands |
| `-timeout <duration>` | `15s` | Configure HTTP request timeout (e.g. `10s`, `30s`) |
| `-version` | `false` | Print SatIntel version and exit |
| `-derived` | `false` | With `-tle`/`-norad`, also show approximate derived orbital parameters (period, semi-major axis, perigee/apogee altitude, orbit regime, epoch in UTC) |
| `-verify` | `false` | With `-tle`/`-norad`, check both TLE line checksums; exits with code `3` if either does not match |

When `-derived` or `-verify` is combined with `-json`, the output is an object with a `tle` field plus `derived` and/or `checksums`. Plain `-json` keeps the original flat TLE object.

TLE files may contain blank lines and Windows (CRLF) line endings.

### Exit codes

| Code | Meaning |
|---|---|
| `0` | Success |
| `1` | Runtime error (file unreadable, parse failure, missing credentials, request failure) |
| `2` | Usage error (bad or conflicting flags) |
| `3` | `-verify` found a TLE checksum mismatch |

### Development & Testing
```bash
go vet ./...
go test -race -v ./...
```

### APIs Used
- [Space Track](https://space-track.org): Retrieve Satellite Catalog and TLE Information
- [N2YO](https://n2yo.com/api): Retrieve Passes Predictions

### Satellite OSINT Explained
To get a general overview of the underlying concepts of this tool, [read this article](https://medium.com/@angelinatsuboi/satellite-osint-space-based-intelligence-in-cybersecurity-e87f9dca4d81).

### Upcoming Features
+ [ ] Map Layout of Satellite Positioning
+ [ ] Including the [SGP4 Algorithm](joshuaferrara/go-satellite) for Position Prediction

