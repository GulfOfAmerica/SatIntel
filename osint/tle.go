package osint

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/TwiN/go-color"
)

type TLE struct {
	CommonName                 string
	SatelliteCatalogNumber     int
	ElsetClassificiation       string
	InternationalDesignator    string
	ElementSetEpoch            float64
	FirstDerivativeMeanMotion  float64
	SecondDerivativeMeanMotion string
	BDragTerm                  string
	ElementSetType             int
	ElementNumber              int
	ChecksumOne                int
	OrbitInclination           float64
	RightAscension             float64
	Eccentrcity                float64
	Perigee                    float64
	MeanAnamoly                float64
	MeanMotion                 float64
	RevolutionNumber           int
	ChecksumTwo                int
}

// ParseTLE parses a Two-Line Element set with bounds and format validation.
func ParseTLE(name string, lineOne string, lineTwo string) (TLE, error) {
	tle := TLE{CommonName: strings.TrimSpace(name)}
	firstArr := strings.Fields(lineOne)
	secondArr := strings.Fields(lineTwo)
	if len(firstArr) < 9 || len(secondArr) < 8 {
		return TLE{}, errors.New("malformed TLE: insufficient fields")
	}
	if len(firstArr[1]) < 2 || len(firstArr[8]) < 2 || len(secondArr[7]) < 17 {
		return TLE{}, errors.New("malformed TLE: field too short")
	}

	var err error
	if tle.SatelliteCatalogNumber, err = strconv.Atoi(firstArr[1][:len(firstArr[1])-1]); err != nil {
		return TLE{}, fmt.Errorf("invalid catalog number on line 1: %w", err)
	}
	tle.ElsetClassificiation = string(firstArr[1][len(firstArr[1])-1])
	tle.InternationalDesignator = firstArr[2]
	if tle.ElementSetEpoch, err = strconv.ParseFloat(firstArr[3], 64); err != nil {
		return TLE{}, fmt.Errorf("invalid epoch: %w", err)
	}
	if tle.FirstDerivativeMeanMotion, err = strconv.ParseFloat(firstArr[4], 64); err != nil {
		return TLE{}, fmt.Errorf("invalid first derivative: %w", err)
	}
	tle.SecondDerivativeMeanMotion = firstArr[5]
	tle.BDragTerm = firstArr[6]
	if tle.ElementSetType, err = strconv.Atoi(firstArr[7]); err != nil {
		return TLE{}, fmt.Errorf("invalid element set type: %w", err)
	}
	if tle.ElementNumber, err = strconv.Atoi(firstArr[8][:len(firstArr[8])-1]); err != nil {
		return TLE{}, fmt.Errorf("invalid element number: %w", err)
	}
	if tle.ChecksumOne, err = strconv.Atoi(string(firstArr[8][len(firstArr[8])-1])); err != nil {
		return TLE{}, fmt.Errorf("invalid line 1 checksum: %w", err)
	}
	if tle.SatelliteCatalogNumber, err = strconv.Atoi(secondArr[1]); err != nil {
		return TLE{}, fmt.Errorf("invalid catalog number on line 2: %w", err)
	}
	if tle.OrbitInclination, err = strconv.ParseFloat(secondArr[2], 64); err != nil {
		return TLE{}, fmt.Errorf("invalid inclination: %w", err)
	}
	if tle.RightAscension, err = strconv.ParseFloat(secondArr[3], 64); err != nil {
		return TLE{}, fmt.Errorf("invalid right ascension: %w", err)
	}
	if tle.Eccentrcity, err = strconv.ParseFloat("0."+secondArr[4], 64); err != nil {
		return TLE{}, fmt.Errorf("invalid eccentricity: %w", err)
	}
	if tle.Perigee, err = strconv.ParseFloat(secondArr[5], 64); err != nil {
		return TLE{}, fmt.Errorf("invalid argument of perigee: %w", err)
	}
	if tle.MeanAnamoly, err = strconv.ParseFloat(secondArr[6], 64); err != nil {
		return TLE{}, fmt.Errorf("invalid mean anomaly: %w", err)
	}
	if tle.MeanMotion, err = strconv.ParseFloat(secondArr[7][:11], 64); err != nil {
		return TLE{}, fmt.Errorf("invalid mean motion: %w", err)
	}
	if tle.RevolutionNumber, err = strconv.Atoi(secondArr[7][11:16]); err != nil {
		return TLE{}, fmt.Errorf("invalid revolution number: %w", err)
	}
	if tle.ChecksumTwo, err = strconv.Atoi(string(secondArr[7][len(secondArr[7])-1])); err != nil {
		return TLE{}, fmt.Errorf("invalid line 2 checksum: %w", err)
	}
	return tle, nil
}

func ConstructTLE(one string, two string, three string) TLE {
	tle, err := ParseTLE(one, two, three)
	if err != nil {
		return TLE{CommonName: one}
	}
	return tle
}

func PrintTLE(tle TLE) {
	fmt.Println(color.Ize(color.Purple, "\n╔═════════════════════════════════════════════════════════════╗"))
	fmt.Println(color.Ize(color.Purple, GenRowString("Name", tle.CommonName)))
	fmt.Println(color.Ize(color.Purple, GenRowString("Satellite Catalog Number", fmt.Sprintf("%d", tle.SatelliteCatalogNumber))))
	fmt.Println(color.Ize(color.Purple, GenRowString("Elset Classification", tle.ElsetClassificiation)))
	fmt.Println(color.Ize(color.Purple, GenRowString("International Designator", tle.InternationalDesignator)))
	fmt.Println(color.Ize(color.Purple, GenRowString("Element Set Epoch (UTC)", fmt.Sprintf("%f", tle.ElementSetEpoch))))
	fmt.Println(color.Ize(color.Purple, GenRowString("1st Derivative of the Mean Motion", fmt.Sprintf("%f", tle.FirstDerivativeMeanMotion))))
	fmt.Println(color.Ize(color.Purple, GenRowString("2nd Derivative of the Mean Motion", tle.SecondDerivativeMeanMotion)))
	fmt.Println(color.Ize(color.Purple, GenRowString("B* Drag Term", tle.BDragTerm)))
	fmt.Println(color.Ize(color.Purple, GenRowString("Element Set Type", fmt.Sprintf("%d", tle.ElementSetType))))
	fmt.Println(color.Ize(color.Purple, GenRowString("Element Number", fmt.Sprintf("%d", tle.ElementNumber))))
	fmt.Println(color.Ize(color.Purple, GenRowString("Checksum Line One", fmt.Sprintf("%d", tle.ChecksumOne))))
	fmt.Println(color.Ize(color.Purple, GenRowString("Orbit Inclination (degrees)", fmt.Sprintf("%f", tle.OrbitInclination))))
	fmt.Println(color.Ize(color.Purple, GenRowString("Right Ascension of Ascending Node (degrees)", fmt.Sprintf("%f", tle.RightAscension))))
	fmt.Println(color.Ize(color.Purple, GenRowString("Eccentricity", fmt.Sprintf("%f", tle.Eccentrcity))))
	fmt.Println(color.Ize(color.Purple, GenRowString("Argument of Perigee (degrees)", fmt.Sprintf("%f", tle.Perigee))))
	fmt.Println(color.Ize(color.Purple, GenRowString("Mean Anomaly (degrees)", fmt.Sprintf("%f", tle.MeanAnamoly))))
	fmt.Println(color.Ize(color.Purple, GenRowString("Mean Motion (revolutions/day)", fmt.Sprintf("%f", tle.MeanMotion))))
	fmt.Println(color.Ize(color.Purple, GenRowString("Revolution Number at Epoch", fmt.Sprintf("%d", tle.RevolutionNumber))))
	fmt.Println(color.Ize(color.Purple, GenRowString("Checksum Line Two", fmt.Sprintf("%d", tle.ChecksumTwo))))

	fmt.Println(color.Ize(color.Purple, "╚═════════════════════════════════════════════════════════════╝ \n\n"))
}
