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

func TestRunDerivedTextAndJSON(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"-tle", "txt/test/example_tle.txt", "-derived"}, &out, &errBuf, func() { t.Fatal("interactive") }); code != 0 {
		t.Fatalf("exit %d: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "Orbital period:") || !strings.Contains(out.String(), "LEO") {
		t.Fatalf("missing derived output: %q", out.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"-tle", "txt/test/example_tle.txt", "-derived", "-json"}, &out, &errBuf, func() {}); code != 0 {
		t.Fatalf("exit %d: %s", code, errBuf.String())
	}
	var doc struct {
		TLE     osint.TLE           `json:"tle"`
		Derived *osint.DerivedOrbit `json:"derived"`
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out.String())
	}
	if doc.TLE.SatelliteCatalogNumber != 25544 || doc.Derived == nil || doc.Derived.OrbitRegime != "LEO" {
		t.Fatalf("unexpected derived JSON: %s", out.String())
	}
}

func TestRunVerifyChecksums(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"-tle", "txt/test/example_tle.txt", "-verify", "-json"}, &out, &errBuf, func() {}); code != 0 {
		t.Fatalf("expected 0 for valid checksums, got %d: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "\"line_one_ok\": true") {
		t.Fatalf("expected checksum report, got %s", out.String())
	}

	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.tle")
	lines, err := os.ReadFile("txt/test/example_tle.txt")
	if err != nil {
		t.Fatal(err)
	}
	corrupt := strings.Replace(string(lines), "9993", "9994", 1)
	if err := os.WriteFile(bad, []byte(corrupt), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"-tle", bad, "-verify"}, &out, &errBuf, func() {}); code != 3 {
		t.Fatalf("expected exit 3 for bad checksum, got %d", code)
	}
	if !strings.Contains(out.String(), "MISMATCH") || !strings.Contains(errBuf.String(), "checksum verification failed") {
		t.Fatalf("expected mismatch report, stdout=%q stderr=%q", out.String(), errBuf.String())
	}

	// Without -verify a bad checksum is still parsed and exits 0.
	out.Reset()
	if code := run([]string{"-tle", bad}, &out, &errBuf, func() {}); code != 0 {
		t.Fatalf("expected exit 0 without -verify, got %d", code)
	}
}

func TestRunDerivedOrVerifyWithoutSourceIsUsageError(t *testing.T) {
	for _, flagName := range []string{"-derived", "-verify"} {
		var out, errBuf bytes.Buffer
		if code := run([]string{flagName}, &out, &errBuf, func() { t.Fatal("interactive") }); code != 2 {
			t.Fatalf("expected exit 2 for %s alone, got %d", flagName, code)
		}
	}
}

func TestPlainJSONOutputUnchanged(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"-tle", "txt/test/example_tle.txt", "-json"}, &out, &errBuf, func() {}); code != 0 {
		t.Fatalf("exit %d", code)
	}
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if _, wrapped := m["tle"]; wrapped || m["satellite_catalog_number"] == nil {
		t.Fatalf("plain -json should stay a flat TLE object: %s", out.String())
	}
}

func TestRunTLEStdinAndMultipleRecords(t *testing.T) {
	rec3 := "ISS (ZARYA)\n" + "1 25544U 98067A   04236.56031392  .00020137  00000-0  16538-3 0  9993\n" + "2 25544  51.6335 344.7760 0007976 126.2523 325.9359 15.70406856328906\n"

	// Single record from stdin keeps the flat JSON object.
	var out, errBuf bytes.Buffer
	code := runWithStdin([]string{"-tle", "-", "-json"}, strings.NewReader(rec3), &out, &errBuf, func() {
		t.Fatal("interactive callback should not run")
	})
	if code != 0 {
		t.Fatalf("stdin: exit %d, stderr %s", code, errBuf.String())
	}
	var single map[string]any
	if err := json.Unmarshal(out.Bytes(), &single); err != nil || single["common_name"] != "ISS (ZARYA)" {
		t.Fatalf("unexpected single stdin JSON: %v %q", err, out.String())
	}

	// Multiple records from stdin produce a JSON array.
	out.Reset()
	code = runWithStdin([]string{"-tle", "-", "-json", "-derived", "-verify"}, strings.NewReader(rec3+rec3), &out, &errBuf, func() {})
	if code != 0 {
		t.Fatalf("multi: exit %d, stderr %s", code, errBuf.String())
	}
	var multi []map[string]any
	if err := json.Unmarshal(out.Bytes(), &multi); err != nil || len(multi) != 2 {
		t.Fatalf("expected JSON array of 2, got %v %q", err, out.String())
	}
	if _, ok := multi[0]["derived"]; !ok {
		t.Errorf("expected derived field in multi JSON: %q", out.String())
	}
	if _, ok := multi[0]["checksums"]; !ok {
		t.Errorf("expected checksums field in multi JSON: %q", out.String())
	}

	// Text mode prints every record.
	out.Reset()
	code = runWithStdin([]string{"-tle", "-", "-no-color"}, strings.NewReader(rec3+rec3+rec3), &out, &errBuf, func() {})
	if code != 0 || strings.Count(out.String(), "Satellite Catalog Number") != 3 {
		t.Fatalf("expected 3 text records, exit %d, output %q", code, out.String())
	}
	if strings.Contains(out.String(), "\x1b[") {
		t.Errorf("-no-color output still contains ANSI escapes")
	}

	// A bad checksum in any record of a multi-record input exits 3.
	bad := strings.Replace(rec3, "0  9993", "0  9994", 1)
	out.Reset()
	errBuf.Reset()
	code = runWithStdin([]string{"-tle", "-", "-verify", "-json"}, strings.NewReader(rec3+bad), &out, &errBuf, func() {})
	if code != 3 || !strings.Contains(errBuf.String(), "1 of 2 records") {
		t.Fatalf("expected exit 3 with summary, got %d %q", code, errBuf.String())
	}

	// Invalid stdin reports a stdin-specific error.
	out.Reset()
	errBuf.Reset()
	code = runWithStdin([]string{"-tle", "-"}, strings.NewReader("nope\n"), &out, &errBuf, func() {})
	if code != 1 || !strings.Contains(errBuf.String(), "failed to parse TLE from stdin") {
		t.Fatalf("expected stdin parse error, got %d %q", code, errBuf.String())
	}
}

func TestRunNoColorEnv(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	var out, errBuf bytes.Buffer
	code := run([]string{"-tle", "txt/test/example_tle.txt"}, &out, &errBuf, func() {})
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if strings.Contains(out.String(), "\x1b[") {
		t.Errorf("NO_COLOR output still contains ANSI escapes")
	}
}
