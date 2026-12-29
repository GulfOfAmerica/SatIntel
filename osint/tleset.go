package osint

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// utf8BOM is the byte-order mark some editors prepend to UTF-8 text files.
const utf8BOM = "\ufeff"

// normalizeTLEName removes an optional 3LE "0 " prefix from a TLE name line.
func normalizeTLEName(name string) string {
	name = strings.TrimSpace(strings.TrimPrefix(name, utf8BOM))
	if strings.HasPrefix(name, "0 ") {
		name = strings.TrimSpace(name[2:])
	}
	return name
}

func isTLEDataLine(line string, n byte) bool {
	line = strings.TrimLeft(line, " ")
	return len(line) >= 2 && line[0] == n && line[1] == ' '
}

// ParseTLESet parses one or more TLE records from r. Records may be in
// 2-line form or 3-line form (with a name line, optionally prefixed by "0 ").
// Blank lines, CRLF endings, and a leading UTF-8 BOM are tolerated.
func ParseTLESet(r io.Reader) ([]TLE, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var lines []string
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if len(lines) == 0 {
			line = strings.TrimPrefix(line, utf8BOM)
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(lines) < 2 {
		return nil, errors.New("invalid TLE file: expected 2 or 3 lines")
	}

	var out []TLE
	for i := 0; i < len(lines); {
		var name, l1, l2 string
		switch {
		case isTLEDataLine(lines[i], '1'):
			if i+1 >= len(lines) || !isTLEDataLine(lines[i+1], '2') {
				return nil, fmt.Errorf("invalid TLE file: line 1 at input line %d is not followed by a line 2", i+1)
			}
			name, l1, l2 = "UNSPECIFIED", lines[i], lines[i+1]
			i += 2
		case i+2 < len(lines) && isTLEDataLine(lines[i+1], '1') && isTLEDataLine(lines[i+2], '2'):
			name, l1, l2 = normalizeTLEName(lines[i]), lines[i+1], lines[i+2]
			i += 3
		default:
			if len(lines) <= 3 && len(out) == 0 {
				// Preserve the original single-record error messages.
				if len(lines) == 3 {
					_, err := ParseTLE(lines[0], lines[1], lines[2])
					return nil, err
				}
				_, err := ParseTLE("UNSPECIFIED", lines[0], lines[1])
				return nil, err
			}
			return nil, fmt.Errorf("invalid TLE file: cannot find a TLE record starting at input line %d", i+1)
		}
		tle, err := ParseTLE(name, l1, l2)
		if err != nil {
			if len(out) == 0 && len(lines) <= 3 {
				return nil, err
			}
			return nil, fmt.Errorf("record %d: %w", len(out)+1, err)
		}
		out = append(out, tle)
	}
	return out, nil
}

// ParseTLESetFile parses one or more TLE records from a file.
func ParseTLESetFile(path string) ([]TLE, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseTLESet(f)
}
