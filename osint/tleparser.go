package osint

import (
	"bufio"
	"errors"
	"fmt"
	"github.com/TwiN/go-color"
	"github.com/iskaa02/qalam/gradient"
	"os"
	"strings"
)

func TLEParser() {
	options, _ := os.ReadFile("txt/tle_parser.txt")
	opt, _ := gradient.NewGradient("#1179ef", "cyan")
	opt.Print("\n" + string(options))
	var selection int = Option(0, 3)

	if selection == 1 {
		TLETextFile()
	} else if selection == 2 {
		TLEPlainString()
	}

	return
}

// ParseTLEFile reads a 2-line or 3-line TLE text file and parses it into a TLE struct.
func ParseTLEFile(path string) (TLE, error) {
	file, err := os.Open(path)
	if err != nil {
		return TLE{}, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var txtlines []string
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			continue // tolerate blank lines and trailing newlines
		}
		txtlines = append(txtlines, line)
	}
	if err := scanner.Err(); err != nil {
		return TLE{}, err
	}
	if len(txtlines) < 2 || len(txtlines) > 3 {
		return TLE{}, errors.New("invalid TLE file: expected 2 or 3 lines")
	}
	if len(txtlines) == 3 {
		return ParseTLE(txtlines[0], txtlines[1], txtlines[2])
	}
	return ParseTLE("UNSPECIFIED", txtlines[0], txtlines[1])
}

func TLETextFile() {
	fmt.Print("\n ENTER TEXT FILE PATH > ")
	var path string
	fmt.Scanln(&path)

	output, err := ParseTLEFile(path)
	if err != nil {
		fmt.Println(color.Ize(color.Red, "  [!] INVALID TLE TEXT FILE: "+err.Error()))
		return
	}
	PrintTLE(output)
}

func TLEPlainString() {
	scanner := bufio.NewScanner(os.Stdin)
	var lineOne string
	var lineTwo string
	var lineThree string
	fmt.Print("\n ENTER LINE ONE (leave blank for unspecified name)  >  ")
	scanner.Scan()
	lineOne = scanner.Text()

	fmt.Print("\n ENTER LINE TWO  >  ")
	scanner.Scan()
	lineTwo = scanner.Text()

	fmt.Print("\n ENTER LINE THREE  >  ")
	scanner.Scan()
	lineThree = scanner.Text()

	if lineOne == "" {
		lineOne = "UNSPECIFIED"
	}

	output := TLE{}

	output = ConstructTLE(lineOne, lineTwo, lineThree)

	PrintTLE(output)
}
