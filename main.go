/*
Copyright © 2023 Angelina Tsuboi angelinatsuboi@proton.me
*/

package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/ANG13T/SatIntel/cli"
	"github.com/ANG13T/SatIntel/osint"
)

const appVersion = "1.1.0"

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

func writeTLEOutput(w io.Writer, tle osint.TLE, asJSON bool) error {
	if asJSON {
		data, err := osint.FormatTLEJSON(tle)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(w, string(data))
		return err
	}
	osint.WriteTLE(w, tle)
	return nil
}

func run(args []string, stdout, stderr io.Writer, runInteractive func()) int {
	fs := flag.NewFlagSet("SatIntel", flag.ContinueOnError)
	fs.SetOutput(stderr)

	tlePath := fs.String("tle", "", "Parse a local 2-line or 3-line TLE file without requiring network access")
	noradID := fs.String("norad", "", "Fetch the latest TLE for a NORAD catalog ID from Space-Track")
	jsonOut := fs.Bool("json", false, "Emit structured JSON output for non-interactive commands")
	timeout := fs.Duration("timeout", 15*time.Second, "HTTP request timeout (e.g. 10s, 30s)")
	showVersion := fs.Bool("version", false, "Print SatIntel version and exit")

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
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

	if *tlePath != "" && *noradID != "" {
		fmt.Fprintln(stderr, "error: -tle and -norad cannot be used together")
		return 2
	}

	if *tlePath != "" {
		tle, err := osint.ParseTLEFile(*tlePath)
		if err != nil {
			fmt.Fprintf(stderr, "error: failed to parse TLE file %q: %v\n", *tlePath, err)
			return 1
		}
		if err := writeTLEOutput(stdout, tle, *jsonOut); err != nil {
			fmt.Fprintf(stderr, "error: failed to format TLE output: %v\n", err)
			return 1
		}
		return 0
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
		if err := writeTLEOutput(stdout, tle, *jsonOut); err != nil {
			fmt.Fprintf(stderr, "error: failed to format TLE output: %v\n", err)
			return 1
		}
		return 0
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
