package osint

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	issLine1 = "1 25544U 98067A   04236.56031392  .00020137  00000-0  16538-3 0  9993"
	issLine2 = "2 25544  51.6335 344.7760 0007976 126.2523 325.9359 15.70406856328906"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestParseTLEValid(t *testing.T) {
	tle, err := ParseTLE("ISS (ZARYA)", issLine1, issLine2)
	if err != nil {
		t.Fatalf("ParseTLE returned unexpected error: %v", err)
	}
	if tle.CommonName != "ISS (ZARYA)" {
		t.Errorf("CommonName = %q, want %q", tle.CommonName, "ISS (ZARYA)")
	}
	if tle.SatelliteCatalogNumber != 25544 {
		t.Errorf("SatelliteCatalogNumber = %d, want 25544", tle.SatelliteCatalogNumber)
	}
	if tle.ElsetClassificiation != "U" {
		t.Errorf("ElsetClassificiation = %q, want U", tle.ElsetClassificiation)
	}
	if tle.InternationalDesignator != "98067A" {
		t.Errorf("InternationalDesignator = %q, want 98067A", tle.InternationalDesignator)
	}
	if !almostEqual(tle.OrbitInclination, 51.6335, 1e-6) {
		t.Errorf("OrbitInclination = %f, want 51.6335", tle.OrbitInclination)
	}
	if !almostEqual(tle.Eccentrcity, 0.0007976, 1e-9) {
		t.Errorf("Eccentrcity = %f, want 0.0007976", tle.Eccentrcity)
	}
	if !almostEqual(tle.MeanMotion, 15.70406856, 1e-8) {
		t.Errorf("MeanMotion = %f, want 15.70406856", tle.MeanMotion)
	}
	if tle.RevolutionNumber != 32890 {
		t.Errorf("RevolutionNumber = %d, want 32890", tle.RevolutionNumber)
	}
	if tle.ChecksumOne != 3 || tle.ChecksumTwo != 6 {
		t.Errorf("Checksums = (%d, %d), want (3, 6)", tle.ChecksumOne, tle.ChecksumTwo)
	}
}

func TestParseTLEMalformedDoesNotPanic(t *testing.T) {
	cases := []struct {
		name  string
		line1 string
		line2 string
	}{
		{"empty", "", ""},
		{"too_few_fields", "1 25544U", "2 25544"},
		{"short_mean_motion", issLine1, "2 25544 51.6 344.7 0007976 126.2 325.9 15.70"},
		{"bad_numbers", "1 XXXXXU 98067A 04236.56 .0002 00000-0 16538-3 0 9993", issLine2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseTLE("BAD", tc.line1, tc.line2); err == nil {
				t.Errorf("expected error for malformed TLE %q, got nil", tc.name)
			}
			// ConstructTLE must also never panic on malformed input.
			got := ConstructTLE("BAD", tc.line1, tc.line2)
			if got.CommonName != "BAD" {
				t.Errorf("ConstructTLE CommonName = %q, want BAD", got.CommonName)
			}
		})
	}
}

func TestParseTLEFile(t *testing.T) {
	// Parse the repo's bundled example TLE.
	tle, err := ParseTLEFile(filepath.Join("..", "txt", "test", "example_tle.txt"))
	if err != nil {
		t.Fatalf("ParseTLEFile(example_tle.txt) error: %v", err)
	}
	if tle.CommonName != "UNSPECIFIED" || tle.SatelliteCatalogNumber != 25544 {
		t.Fatalf("unexpected TLE from example_tle.txt: %+v", tle)
	}

	// 3-line TLE file with satellite name.
	tmp := t.TempDir()
	threeLine := filepath.Join(tmp, "iss.tle")
	if err := os.WriteFile(threeLine, []byte("ISS (ZARYA)\n"+issLine1+"\n"+issLine2+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tle3, err := ParseTLEFile(threeLine)
	if err != nil {
		t.Fatalf("ParseTLEFile(3-line) error: %v", err)
	}
	if tle3.CommonName != "ISS (ZARYA)" || tle3.SatelliteCatalogNumber != 25544 {
		t.Errorf("unexpected 3-line TLE: %+v", tle3)
	}

	// Invalid line count.
	badFile := filepath.Join(tmp, "bad.tle")
	if err := os.WriteFile(badFile, []byte("only one line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseTLEFile(badFile); err == nil {
		t.Error("expected error for 1-line TLE file")
	}

	// Missing file.
	if _, err := ParseTLEFile(filepath.Join(tmp, "does-not-exist.tle")); err == nil {
		t.Error("expected error for nonexistent TLE file")
	}
}

func TestExtractNorad(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"ISS (25544)", "25544"},
		{"NOAA 19 (33591)", "33591"},
		{"NO PARENS", ""},
		{"REVERSED )123(", ""},
		{"EMPTY ()", ""},
	}
	for _, tc := range cases {
		if got := extractNorad(tc.in); got != tc.want {
			t.Errorf("extractNorad(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestGenRowStringLongInputDoesNotPanic(t *testing.T) {
	short := GenRowString("Name", "ISS")
	if !strings.HasPrefix(short, "║ Name: ISS") || !strings.HasSuffix(short, " ║") {
		t.Errorf("unexpected GenRowString output: %q", short)
	}
	long := GenRowString("Right Ascension of Ascending Node (degrees)", strings.Repeat("9", 40))
	if !strings.HasPrefix(long, "║ Right Ascension") || !strings.HasSuffix(long, " ║") {
		t.Errorf("unexpected long GenRowString output: %q", long)
	}
}

func TestDefaultHTTPClientHasTimeout(t *testing.T) {
	if defaultHTTPClient == nil || defaultHTTPClient.Timeout <= 0 {
		t.Fatalf("defaultHTTPClient must have a positive Timeout, got %+v", defaultHTTPClient)
	}
}

func TestSplitNonEmptyLines(t *testing.T) {
	lines := splitNonEmptyLines("  " + issLine1 + " \r\n\r\n" + issLine2 + "\n  ")
	if len(lines) != 2 || lines[0] != issLine1 || lines[1] != issLine2 {
		t.Fatalf("splitNonEmptyLines returned %q", lines)
	}
}

func TestResponseJSONUnmarshal(t *testing.T) {
	payload := []byte(`{"info":{"satname":"ISS","satid":25544,"transactionscount":1},"positions":[{"satlatitude":10.5,"satlongitude":-20.25,"sataltitude":420.1,"azimuth":180,"elevation":45,"ra":12.34,"dec":-5.67,"timestamp":1700000000,"eclipsed":false}]}`)
	var resp Response
	if err := json.Unmarshal(payload, &resp); err != nil {
		t.Fatalf("unmarshal Response failed: %v", err)
	}
	if resp.SatelliteInfo.Satid != 25544 || len(resp.Positions) != 1 || !almostEqual(resp.Positions[0].Ra, 12.34, 1e-6) {
		t.Fatalf("unexpected decoded Response: %+v", resp)
	}
}

func TestFormatTLEJSONAndTimeout(t *testing.T) {
	tle, err := ParseTLE("ISS (ZARYA)", issLine1, issLine2)
	if err != nil {
		t.Fatalf("ParseTLE failed: %v", err)
	}
	data, err := FormatTLEJSON(tle)
	if err != nil {
		t.Fatalf("FormatTLEJSON failed: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("invalid JSON from FormatTLEJSON: %v", err)
	}
	if decoded["common_name"] != "ISS (ZARYA)" {
		t.Fatalf("unexpected common_name: %v", decoded["common_name"])
	}
	if int(decoded["satellite_catalog_number"].(float64)) != 25544 {
		t.Fatalf("unexpected satellite_catalog_number: %v", decoded["satellite_catalog_number"])
	}

	orig := GetHTTPTimeout()
	defer SetHTTPTimeout(orig)
	if err := SetHTTPTimeout(0); err == nil {
		t.Fatal("expected error for zero timeout")
	}
	if err := SetHTTPTimeout(30 * time.Second); err != nil {
		t.Fatalf("SetHTTPTimeout(30s) failed: %v", err)
	}
	if got := GetHTTPTimeout(); got != 30*time.Second {
		t.Fatalf("GetHTTPTimeout() = %v, want 30s", got)
	}
}

func TestFetchNORADTLEValidation(t *testing.T) {
	if _, err := FetchNORADTLE("", ""); err == nil {
		t.Fatal("expected error for empty NORAD ID")
	}
	if _, err := FetchNORADTLE("not-a-number", ""); err == nil {
		t.Fatal("expected error for non-numeric NORAD ID")
	}
}
