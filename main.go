/*
Copyright © 2023 Angelina Tsuboi angelinatsuboi@proton.me
*/

package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/TwiN/go-color"

	"github.com/ANG13T/SatIntel/cli"
	"github.com/ANG13T/SatIntel/osint"
)

const appVersion = "1.4.0"

func setEnvironmentalVariable(envKey string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("%s: ", envKey)
	input, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println("Error reading input:", err)
		os.Exit(1)
	}
	input = strings.TrimRight(input, "\r\n")

	if err := os.Setenv(envKey, input); err != nil {
		fmt.Printf("Error setting environment variable %s: %v\n", envKey, err)
		os.Exit(1)
	}

	return input
}

func checkEnvironmentalVariable(envKey string) {
	_, found := os.LookupEnv(envKey)
	if !found {
		setEnvironmentalVariable(envKey)
	}
}

type outputOptions struct {
	asJSON  bool
	derived bool
	verify  bool
}

func checksumStatus(ok bool) string {
	if ok {
		return "OK"
	}
	return "MISMATCH"
}

func writeTLEOutput(w io.Writer, tle osint.TLE, opts outputOptions) error {
	var derived *osint.DerivedOrbit
	if opts.derived {
		d, err := osint.DeriveOrbit(tle)
		if err != nil {
			return fmt.Errorf("cannot derive orbital parameters: %w", err)
		}
		derived = &d
	}
	ok1, ok2 := tle.ChecksumsValid()

	if opts.asJSON {
		if derived == nil && !opts.verify {
			data, err := osint.FormatTLEJSON(tle)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(w, string(data))
			return err
		}
		doc := map[string]any{"tle": tle}
		if derived != nil {
			doc["derived"] = derived
		}
		if opts.verify {
			doc["checksums"] = map[string]bool{"line_one_ok": ok1, "line_two_ok": ok2}
		}
		data, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(w, string(data))
		return err
	}

	osint.WriteTLE(w, tle)
	if derived != nil {
		fmt.Fprintln(w, "Derived orbital parameters (approximate):")
		fmt.Fprintf(w, "  Epoch (UTC):            %s\n", derived.EpochUTC)
		fmt.Fprintf(w, "  Orbital period:         %.2f minutes\n", derived.PeriodMinutes)
		fmt.Fprintf(w, "  Semi-major axis:        %.2f km\n", derived.SemiMajorAxisKm)
		fmt.Fprintf(w, "  Perigee altitude:       %.2f km\n", derived.PerigeeAltitudeKm)
		fmt.Fprintf(w, "  Apogee altitude:        %.2f km\n", derived.ApogeeAltitudeKm)
		fmt.Fprintf(w, "  Mean altitude:          %.2f km\n", derived.MeanAltitudeKm)
		fmt.Fprintf(w, "  Orbit regime:           %s\n", derived.OrbitRegime)
	}
	if opts.verify {
		fmt.Fprintf(w, "Checksum line 1: %s\n", checksumStatus(ok1))
		fmt.Fprintf(w, "Checksum line 2: %s\n", checksumStatus(ok2))
	}
	return nil
}

// writeTLESetOutput writes one or more TLE records. A single record keeps the
// original output format; several records are printed one after another in
// text mode and as a JSON array in -json mode.
func writeTLESetOutput(w io.Writer, tles []osint.TLE, opts outputOptions) error {
	if len(tles) == 1 {
		return writeTLEOutput(w, tles[0], opts)
	}
	if !opts.asJSON {
		for _, tle := range tles {
			if err := writeTLEOutput(w, tle, opts); err != nil {
				return err
			}
		}
		return nil
	}
	docs := make([]any, 0, len(tles))
	for _, tle := range tles {
		if !opts.derived && !opts.verify {
			docs = append(docs, tle)
			continue
		}
		doc := map[string]any{"tle": tle}
		if opts.derived {
			d, err := osint.DeriveOrbit(tle)
			if err != nil {
				return fmt.Errorf("cannot derive orbital parameters: %w", err)
			}
			doc["derived"] = d
		}
		if opts.verify {
			ok1, ok2 := tle.ChecksumsValid()
			doc["checksums"] = map[string]bool{"line_one_ok": ok1, "line_two_ok": ok2}
		}
		docs = append(docs, doc)
	}
	data, err := json.MarshalIndent(docs, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(data))
	return err
}

// checksumSetExitCode returns 3 when -verify is set and any record has a bad checksum.
func checksumSetExitCode(tles []osint.TLE, opts outputOptions, stderr io.Writer) int {
	if !opts.verify {
		return 0
	}
	failed := 0
	for _, tle := range tles {
		if ok1, ok2 := tle.ChecksumsValid(); !ok1 || !ok2 {
			failed++
		}
	}
	if failed == 0 {
		return 0
	}
	if len(tles) == 1 {
		fmt.Fprintln(stderr, "error: TLE checksum verification failed")
	} else {
		fmt.Fprintf(stderr, "error: TLE checksum verification failed for %d of %d records\n", failed, len(tles))
	}
	return 3
}

// checksumExitCode returns 3 when -verify is set and a checksum does not match.
func checksumExitCode(tle osint.TLE, opts outputOptions, stderr io.Writer) int {
	if !opts.verify {
		return 0
	}
	ok1, ok2 := tle.ChecksumsValid()
	if !ok1 || !ok2 {
		fmt.Fprintln(stderr, "error: TLE checksum verification failed")
		return 3
	}
	return 0
}

func run(args []string, stdout, stderr io.Writer, runInteractive func()) int {
	return runWithStdin(args, os.Stdin, stdout, stderr, runInteractive)
}

func runWithStdin(args []string, stdin io.Reader, stdout, stderr io.Writer, runInteractive func()) int {
	fs := flag.NewFlagSet("SatIntel", flag.ContinueOnError)
	fs.SetOutput(stderr)

	tlePath := fs.String("tle", "", "Parse a local TLE file (2-line or 3-line records, one or more satellites; use - for stdin)")
	noradID := fs.String("norad", "", "Fetch the latest TLE for a NORAD catalog ID from Space-Track")
	jsonOut := fs.Bool("json", false, "Emit structured JSON output for non-interactive commands")
	timeout := fs.Duration("timeout", 15*time.Second, "HTTP request timeout (e.g. 10s, 30s)")
	showVersion := fs.Bool("version", false, "Print SatIntel version and exit")
	derived := fs.Bool("derived", false, "Also show approximate derived orbital parameters (period, altitudes, regime)")
	verify := fs.Bool("verify", false, "Check TLE line checksums; exit with code 3 if either checksum does not match")
	noColor := fs.Bool("no-color", false, "Disable ANSI colors in text output (also disabled when NO_COLOR is set)")

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	if *noColor || os.Getenv("NO_COLOR") != "" {
		color.Toggle(false)
		defer color.Toggle(true)
	}

	if *showVersion {
		if *jsonOut {
			fmt.Fprintf(stdout, "{\"name\":\"SatIntel\",\"version\":%q}\n", appVersion)
		} else {
			fmt.Fprintf(stdout, "SatIntel v%s\n", appVersion)
		}
		return 0
	}

	if err := osint.SetHTTPTimeout(*timeout); err != nil {
		fmt.Fprintf(stderr, "error: invalid -timeout: %v\n", err)
		return 2
	}

	if (*derived || *verify) && *tlePath == "" && *noradID == "" {
		fmt.Fprintln(stderr, "error: -derived and -verify require -tle or -norad")
		return 2
	}
	opts := outputOptions{asJSON: *jsonOut, derived: *derived, verify: *verify}

	if *tlePath != "" && *noradID != "" {
		fmt.Fprintln(stderr, "error: -tle and -norad cannot be used together")
		return 2
	}

	if *tlePath != "" {
		var tles []osint.TLE
		var err error
		if *tlePath == "-" {
			tles, err = osint.ParseTLESet(stdin)
			if err != nil {
				fmt.Fprintf(stderr, "error: failed to parse TLE from stdin: %v\n", err)
				return 1
			}
		} else {
			tles, err = osint.ParseTLESetFile(*tlePath)
			if err != nil {
				fmt.Fprintf(stderr, "error: failed to parse TLE file %q: %v\n", *tlePath, err)
				return 1
			}
		}
		if err := writeTLESetOutput(stdout, tles, opts); err != nil {
			fmt.Fprintf(stderr, "error: failed to format TLE output: %v\n", err)
			return 1
		}
		return checksumSetExitCode(tles, opts, stderr)
	}

	if *noradID != "" {
		if os.Getenv("SPACE_TRACK_USERNAME") == "" || os.Getenv("SPACE_TRACK_PASSWORD") == "" {
			fmt.Fprintln(stderr, "error: SPACE_TRACK_USERNAME and SPACE_TRACK_PASSWORD must be set for -norad")
			return 1
		}
		tle, err := osint.FetchNORADTLE(*noradID, "")
		if err != nil {
			fmt.Fprintf(stderr, "error: failed to fetch NORAD %s: %v\n", *noradID, err)
			return 1
		}
		if err := writeTLEOutput(stdout, tle, opts); err != nil {
			fmt.Fprintf(stderr, "error: failed to format TLE output: %v\n", err)
			return 1
		}
		return checksumExitCode(tle, opts, stderr)
	}

	if *jsonOut {
		fmt.Fprintln(stderr, "error: -json requires a non-interactive flag such as -tle, -norad, or -version")
		return 2
	}

	runInteractive()
	return 0
}

func main() {
	code := run(os.Args[1:], os.Stdout, os.Stderr, func() {
		checkEnvironmentalVariable("SPACE_TRACK_USERNAME")
		checkEnvironmentalVariable("SPACE_TRACK_PASSWORD")
		checkEnvironmentalVariable("N2YO_API_KEY")
		cli.SatIntel()
	})
	if code != 0 {
		os.Exit(code)
	}
}
