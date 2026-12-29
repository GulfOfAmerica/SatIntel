package osint

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// earthMuKm3S2 is the Earth's standard gravitational parameter (km^3/s^2).
const earthMuKm3S2 = 398600.4418

// earthRadiusKm is the Earth's equatorial radius (km).
const earthRadiusKm = 6378.137

// TLELineChecksum computes the standard TLE modulo-10 checksum for a line:
// digits add their value, '-' adds 1, and every other character adds 0.
// The final checksum character itself is excluded from the sum.
func TLELineChecksum(line string) int {
	line = strings.TrimPrefix(line, utf8BOM)
	line = strings.TrimRight(line, "\r\n")
	if len(line) > 68 {
		line = line[:68]
	}
	sum := 0
	for _, c := range line {
		switch {
		case c >= '0' && c <= '9':
			sum += int(c - '0')
		case c == '-':
			sum++
		}
	}
	return sum % 10
}

// VerifyTLEChecksums reports whether the checksum digit at column 69 of each
// TLE line matches the computed checksum. Lines shorter than 69 characters
// are reported as invalid.
func VerifyTLEChecksums(lineOne, lineTwo string) (bool, bool) {
	check := func(line string) bool {
		line = strings.TrimPrefix(line, utf8BOM)
		line = strings.TrimRight(line, "\r\n")
		if len(line) < 69 {
			return false
		}
		last := line[68]
		if last < '0' || last > '9' {
			return false
		}
		return int(last-'0') == TLELineChecksum(line)
	}
	return check(lineOne), check(lineTwo)
}

// DerivedOrbit holds approximate orbital parameters computed from a TLE's
// mean motion and eccentricity using Kepler's third law.
type DerivedOrbit struct {
	PeriodMinutes     float64 `json:"period_minutes"`
	SemiMajorAxisKm   float64 `json:"semi_major_axis_km"`
	PerigeeAltitudeKm float64 `json:"perigee_altitude_km"`
	ApogeeAltitudeKm  float64 `json:"apogee_altitude_km"`
	MeanAltitudeKm    float64 `json:"mean_altitude_km"`
	OrbitRegime       string  `json:"orbit_regime"`
	EpochUTC          string  `json:"epoch_utc,omitempty"`
}

// DeriveOrbit computes approximate orbital parameters for a parsed TLE.
func DeriveOrbit(tle TLE) (DerivedOrbit, error) {
	if tle.MeanMotion <= 0 || math.IsNaN(tle.MeanMotion) || math.IsInf(tle.MeanMotion, 0) {
		return DerivedOrbit{}, fmt.Errorf("mean motion must be positive, got %v", tle.MeanMotion)
	}
	if tle.Eccentrcity < 0 || tle.Eccentrcity >= 1 {
		return DerivedOrbit{}, fmt.Errorf("eccentricity must be in [0, 1) for a closed orbit, got %v", tle.Eccentrcity)
	}
	periodMin := 1440.0 / tle.MeanMotion
	periodSec := periodMin * 60.0
	n := 2 * math.Pi / periodSec
	a := math.Cbrt(earthMuKm3S2 / (n * n))
	e := tle.Eccentrcity
	perigee := a*(1-e) - earthRadiusKm
	apogee := a*(1+e) - earthRadiusKm
	mean := a - earthRadiusKm

	regime := "MEO"
	switch {
	case mean < 2000:
		regime = "LEO"
	case periodMin > 1400 && periodMin < 1480 && e < 0.05:
		regime = "GEO"
	case e >= 0.25:
		regime = "HEO"
	case mean > 35786+2000:
		regime = "HEO"
	}

	return DerivedOrbit{
		PeriodMinutes:     periodMin,
		SemiMajorAxisKm:   a,
		PerigeeAltitudeKm: perigee,
		ApogeeAltitudeKm:  apogee,
		MeanAltitudeKm:    mean,
		OrbitRegime:       regime,
		EpochUTC:          EpochToTime(tle.ElementSetEpoch),
	}, nil
}

// TLEReport is the JSON document emitted by -tle/-norad with -derived.
type TLEReport struct {
	TLE
	Derived *DerivedOrbit `json:"derived,omitempty"`
}

// EpochToTime converts a TLE epoch (YYDDD.DDDDDDDD) to an RFC 3339 UTC
// timestamp. Two-digit years below 57 are treated as 2000+, matching the
// TLE convention. It returns an empty string if the epoch is out of range.
func EpochToTime(epoch float64) string {
	yy := int(epoch / 1000)
	day := epoch - float64(yy)*1000
	if epoch <= 0 || day < 1 || day >= 367 {
		return ""
	}
	year := 1900 + yy
	if yy < 57 {
		year = 2000 + yy
	}
	start := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	t := start.Add(time.Duration((day - 1) * float64(24*time.Hour)))
	return t.UTC().Format(time.RFC3339)
}
