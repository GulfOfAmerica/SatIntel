package osint

import (
	"bufio"
	"fmt"
	"github.com/TwiN/go-color"
	"github.com/iskaa02/qalam/gradient"
	"os"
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
// When the file holds several records, the first record is returned.
func ParseTLEFile(path string) (TLE, error) {
	tles, err := ParseTLESetFile(path)
	if err != nil {
		return TLE{}, err
	}
	return tles[0], nil
}

func TLETextFile() {
	fmt.Print("\n ENTER TEXT FILE PATH > ")
	var path string
	fmt.Scanln(&path)

	outputs, err := ParseTLESetFile(path)
	if err != nil {
		fmt.Println(color.Ize(color.Red, "  [!] INVALID TLE TEXT FILE: "+err.Error()))
		return
	}
	for _, output := range outputs {
		PrintTLE(output)
	}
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

	output, err := ParseTLE(lineOne, lineTwo, lineThree)
	if err != nil {
		fmt.Println(color.Ize(color.Red, "  [!] INVALID TLE: "+err.Error()))
		return
	}
	PrintTLE(output)
}
