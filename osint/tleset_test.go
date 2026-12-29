package osint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const issName = "ISS (ZARYA)"

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "in.tle")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseTLESetMultipleRecords(t *testing.T) {
	input := issName + "\n" + issLine1 + "\n" + issLine2 + "\n\n" +
		issLine1 + "\r\n" + issLine2 + "\r\n" +
		"0 " + issName + "\n" + issLine1 + "\n" + issLine2 + "\n"
	tles, err := ParseTLESet(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tles) != 3 {
		t.Fatalf("got %d records, want 3", len(tles))
	}
	if tles[0].CommonName != issName || tles[2].CommonName != issName {
		t.Errorf("names = %q, %q; want %q", tles[0].CommonName, tles[2].CommonName, issName)
	}
	if tles[1].CommonName != "UNSPECIFIED" {
		t.Errorf("2-line record name = %q, want UNSPECIFIED", tles[1].CommonName)
	}
	for i, tle := range tles {
		if ok1, ok2 := tle.ChecksumsValid(); !ok1 || !ok2 {
			t.Errorf("record %d checksums = %v %v, want true true", i, ok1, ok2)
		}
	}
}

func TestParseTLESetStripsUTF8BOM(t *testing.T) {
	p := writeTemp(t, utf8BOM+issLine1+"\n"+issLine2+"\n")
	tle, err := ParseTLEFile(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tle.CommonName != "UNSPECIFIED" || tle.SatelliteCatalogNumber != 25544 {
		t.Errorf("unexpected parse: %+v", tle)
	}
	if ok1, ok2 := tle.ChecksumsValid(); !ok1 || !ok2 {
		t.Errorf("BOM should not break checksums, got %v %v", ok1, ok2)
	}

	p = writeTemp(t, utf8BOM+issName+"\n"+issLine1+"\n"+issLine2+"\n")
	tle, err = ParseTLEFile(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tle.CommonName != issName {
		t.Errorf("name = %q, want %q", tle.CommonName, issName)
	}
}

func TestParseTLESetErrors(t *testing.T) {
	cases := map[string]string{
		"empty":            "",
		"single_line":      issLine1 + "\n",
		"dangling_line1":   issLine1 + "\n" + issLine2 + "\n" + issLine1 + "\n",
		"bad_record_later": issLine1 + "\n" + issLine2 + "\n" + "garbage\n" + issLine2 + "\n",
		"bad_numbers":      issLine1 + "\n" + issLine2 + "\n1 XXXXXU 98067A 04236.56 .0002 00000-0 16538-3 0 9993\n" + issLine2 + "\n",
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseTLESet(strings.NewReader(in)); err == nil {
				t.Errorf("expected error for %s", name)
			}
		})
	}
	if _, err := ParseTLESetFile(filepath.Join(t.TempDir(), "missing.tle")); err == nil {
		t.Error("expected error for missing file")
	}
}

func TestParseTLEFileSingleRecordErrorsUnchanged(t *testing.T) {
	_, err := ParseTLEFile(writeTemp(t, ""))
	if err == nil || err.Error() != "invalid TLE file: expected 2 or 3 lines" {
		t.Errorf("empty file error = %v", err)
	}
}

func TestNormalizeTLEName(t *testing.T) {
	if got := normalizeTLEName("0 ISS (ZARYA)  "); got != "ISS (ZARYA)" {
		t.Errorf("got %q", got)
	}
	if got := normalizeTLEName("0ABC"); got != "0ABC" {
		t.Errorf("names not starting with '0 ' must be kept, got %q", got)
	}
}
