package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ANG13T/SatIntel/osint"
)

func TestRunVersionTextAndJSON(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"-version"}, &out, &errBuf, func() {
		t.Fatal("interactive callback should not run for -version")
	})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %s)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "SatIntel v"+appVersion) {
		t.Fatalf("unexpected version output: %q", out.String())
	}

	out.Reset()
	errBuf.Reset()
	code = run([]string{"-version", "-json"}, &out, &errBuf, func() {
		t.Fatal("interactive callback should not run for -version -json")
	})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	var payload map[string]string
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("invalid JSON from -version -json: %v (%q)", err, out.String())
	}
	if payload["name"] != "SatIntel" || payload["version"] != appVersion {
		t.Fatalf("unexpected JSON version payload: %+v", payload)
	}
}

func TestRunTLEFlagJSONAndText(t *testing.T) {
	dir := t.TempDir()
	tleFile := filepath.Join(dir, "iss.tle")
	content := strings.Join([]string{
		"ISS (ZARYA)",
		"1 25544U 98067A   04236.56031392  .00020137  00000-0  16538-3 0  9993",
		"2 25544  51.6335 344.7760 0007976 126.2523 325.9359 15.70406856328906",
	}, "\n") + "\n"
	if err := os.WriteFile(tleFile, []byte(content), 0o600); err != nil {
		t.Fatalf("write TLE fixture: %v", err)
	}

	// JSON mode
	var out, errBuf bytes.Buffer
	code := run([]string{"-tle", tleFile, "-json"}, &out, &errBuf, func() {
		t.Fatal("interactive callback should not run for -tle")
	})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %s)", code, errBuf.String())
	}
	var parsed osint.TLE
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("failed to unmarshal TLE JSON: %v\noutput: %s", err, out.String())
	}
	if parsed.CommonName != "ISS (ZARYA)" || parsed.SatelliteCatalogNumber != 25544 {
		t.Fatalf("unexpected TLE JSON: %+v", parsed)
	}
	if parsed.OrbitInclination < 51.63 || parsed.OrbitInclination > 51.64 {
		t.Fatalf("unexpected inclination: %f", parsed.OrbitInclination)
	}

	// Human-readable mode
	out.Reset()
	errBuf.Reset()
	code = run([]string{"-tle", tleFile}, &out, &errBuf, func() {
		t.Fatal("interactive callback should not run for -tle")
	})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if !strings.Contains(out.String(), "ISS (ZARYA)") || !strings.Contains(out.String(), "25544") {
		t.Fatalf("expected formatted TLE output, got: %q", out.String())
	}
}

func TestRunTLEFlagMissingFileReturnsErrorCode(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"-tle", "/nonexistent/satintel.tle", "-json"}, &out, &errBuf, func() {
		t.Fatal("interactive callback should not run")
	})
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "failed to parse TLE file") {
		t.Fatalf("expected error message on stderr, got: %q", errBuf.String())
	}
}

func TestRunTimeoutFlagValidationAndApplication(t *testing.T) {
	defer osint.SetHTTPTimeout(15 * time.Second)

	var out, errBuf bytes.Buffer
	code := run([]string{"-timeout", "0s", "-tle", "txt/test/example_tle.txt"}, &out, &errBuf, func() {})
	if code != 2 {
		t.Fatalf("expected exit code 2 for zero timeout, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	code = run([]string{"-timeout", "-5s", "-tle", "txt/test/example_tle.txt"}, &out, &errBuf, func() {})
	if code != 2 {
		t.Fatalf("expected exit code 2 for negative timeout, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	code = run([]string{"-timeout", "25s", "-tle", "txt/test/example_tle.txt", "-json"}, &out, &errBuf, func() {})
	if code != 0 {
		t.Fatalf("expected exit code 0 for valid timeout, got %d (stderr: %s)", code, errBuf.String())
	}
	if got := osint.GetHTTPTimeout(); got != 25*time.Second {
		t.Fatalf("expected HTTP timeout 25s, got %v", got)
	}
}

func TestRunFlagConflictsAndErrors(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"-tle", "a.tle", "-norad", "25544"}, &out, &errBuf, func() {}); code != 2 {
		t.Fatalf("expected exit code 2 for mutually exclusive flags, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"-json"}, &out, &errBuf, func() {}); code != 2 {
		t.Fatalf("expected exit code 2 for -json without command, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"-unknown-flag"}, &out, &errBuf, func() {}); code != 2 {
		t.Fatalf("expected exit code 2 for unknown flag, got %d", code)
	}

	t.Setenv("SPACE_TRACK_USERNAME", "")
	t.Setenv("SPACE_TRACK_PASSWORD", "")
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"-norad", "25544"}, &out, &errBuf, func() {}); code != 1 {
		t.Fatalf("expected exit code 1 when Space-Track env vars are missing, got %d", code)
	}
}

func TestRunInteractiveFallbackWhenNoFlags(t *testing.T) {
	called := false
	var out, errBuf bytes.Buffer
	code := run(nil, &out, &errBuf, func() { called = true })
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if !called {
		t.Fatal("expected interactive callback to run when no non-interactive flags are passed")
	}
}
