package osint

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTLELineChecksumMatchesKnownISS(t *testing.T) {
	if got := TLELineChecksum(issLine1); got != 3 {
		t.Errorf("line 1 checksum = %d, want 3", got)
	}
	if got := TLELineChecksum(issLine2); got != 6 {
		t.Errorf("line 2 checksum = %d, want 6", got)
	}
	ok1, ok2 := VerifyTLEChecksums(issLine1+"\r", issLine2)
	if !ok1 || !ok2 {
		t.Errorf("expected both checksums valid (CRLF tolerated), got %v %v", ok1, ok2)
	}
}

func TestVerifyTLEChecksumsDetectsCorruption(t *testing.T) {
	bad := issLine1[:68] + "4"
	ok1, ok2 := VerifyTLEChecksums(bad, issLine2)
	if ok1 || !ok2 {
		t.Errorf("expected line 1 mismatch, got %v %v", ok1, ok2)
	}
	if a, b := VerifyTLEChecksums("1 25544", issLine2); a || !b {
		t.Errorf("short line should be invalid, got %v %v", a, b)
	}
	if a, _ := VerifyTLEChecksums(issLine1[:68]+"x", issLine2); a {
		t.Error("non-digit checksum character should be invalid")
	}
}

func TestTLEChecksumsValidMethod(t *testing.T) {
	tle, err := ParseTLE("ISS", issLine1, issLine2)
	if err != nil {
		t.Fatal(err)
	}
	if a, b := tle.ChecksumsValid(); !a || !b {
		t.Errorf("parsed TLE checksums = %v %v, want true true", a, b)
	}
	if a, b := (TLE{}).ChecksumsValid(); a || b {
		t.Error("zero TLE should not report valid checksums")
	}
}

func TestDeriveOrbitISS(t *testing.T) {
	tle, err := ParseTLE("ISS", issLine1, issLine2)
	if err != nil {
		t.Fatal(err)
	}
	d, err := DeriveOrbit(tle)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(d.PeriodMinutes-91.70) > 0.05 {
		t.Errorf("period = %.3f, want ~91.70", d.PeriodMinutes)
	}
	if d.PerigeeAltitudeKm < 340 || d.PerigeeAltitudeKm > 365 || d.ApogeeAltitudeKm < d.PerigeeAltitudeKm {
		t.Errorf("unexpected altitudes: perigee %.2f apogee %.2f", d.PerigeeAltitudeKm, d.ApogeeAltitudeKm)
	}
	if d.OrbitRegime != "LEO" {
		t.Errorf("regime = %s, want LEO", d.OrbitRegime)
	}
	if d.EpochUTC != "2004-08-23T13:26:51Z" {
		t.Errorf("epoch = %s, want 2004-08-23T13:26:51Z", d.EpochUTC)
	}
}

func TestDeriveOrbitRejectsInvalidValues(t *testing.T) {
	if _, err := DeriveOrbit(TLE{MeanMotion: 0}); err == nil {
		t.Error("expected error for zero mean motion")
	}
	if _, err := DeriveOrbit(TLE{MeanMotion: 15, Eccentrcity: 1.2}); err == nil {
		t.Error("expected error for eccentricity >= 1")
	}
}

func TestDeriveOrbitGEOClassification(t *testing.T) {
	d, err := DeriveOrbit(TLE{MeanMotion: 1.0027, Eccentrcity: 0.0002})
	if err != nil {
		t.Fatal(err)
	}
	if d.OrbitRegime != "GEO" {
		t.Errorf("regime = %s, want GEO", d.OrbitRegime)
	}
}

func TestEpochToTime(t *testing.T) {
	cases := map[float64]string{
		4236.56031392: "2004-08-23T13:26:51Z",
		98001.0:       "1998-01-01T00:00:00Z",
		0:             "",
		24000.5:       "",
	}
	for in, want := range cases {
		if got := EpochToTime(in); got != want {
			t.Errorf("EpochToTime(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestParseTLEFileToleratesBlankLinesAndCRLF(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "iss.tle")
	content := "\r\nISS (ZARYA)\r\n\r\n" + issLine1 + "\r\n" + issLine2 + "\r\n\r\n"
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	tle, err := ParseTLEFile(p)
	if err != nil {
		t.Fatalf("ParseTLEFile: %v", err)
	}
	if tle.CommonName != "ISS (ZARYA)" || tle.SatelliteCatalogNumber != 25544 {
		t.Errorf("unexpected TLE: %+v", tle)
	}
	if a, b := tle.ChecksumsValid(); !a || !b {
		t.Errorf("checksums after CRLF parse = %v %v", a, b)
	}

	tooMany := filepath.Join(dir, "many.tle")
	_ = os.WriteFile(tooMany, []byte(strings.Repeat("x\n", 4)), 0o600)
	if _, err := ParseTLEFile(tooMany); err == nil {
		t.Error("expected error for 4 non-blank lines")
	}
}
