package osint

import (
	"encoding/json"
	"fmt"
	"github.com/TwiN/go-color"
	"github.com/manifoldco/promptui"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const authURL = "https://www.space-track.org/ajaxauth/login"

var defaultHTTPClient = &http.Client{Timeout: 15 * time.Second}

// SetHTTPTimeout updates the timeout used by SatIntel's HTTP requests.
func SetHTTPTimeout(d time.Duration) error {
	if d <= 0 {
		return fmt.Errorf("timeout must be positive, got %v", d)
	}
	defaultHTTPClient.Timeout = d
	return nil
}

// GetHTTPTimeout returns the current HTTP client timeout.
func GetHTTPTimeout() time.Duration {
	return defaultHTTPClient.Timeout
}

// FetchNORADTLE fetches and parses the latest TLE for a NORAD catalog ID from Space-Track.
func FetchNORADTLE(norad string, name string) (TLE, error) {
	norad = strings.TrimSpace(norad)
	if norad == "" {
		return TLE{}, fmt.Errorf("norad catalog id is required")
	}
	if _, err := strconv.Atoi(norad); err != nil {
		return TLE{}, fmt.Errorf("invalid norad catalog id %q: %w", norad, err)
	}
	vals := url.Values{}
	vals.Add("identity", os.Getenv("SPACE_TRACK_USERNAME"))
	vals.Add("password", os.Getenv("SPACE_TRACK_PASSWORD"))
	vals.Add("query", "https://www.space-track.org/basicspacedata/query/class/gp_history/format/tle/NORAD_CAT_ID/"+norad+"/orderby/EPOCH%20desc/limit/1")

	resp, err := defaultHTTPClient.PostForm(authURL, vals)
	if err != nil {
		return TLE{}, fmt.Errorf("space-track request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return TLE{}, fmt.Errorf("space-track returned HTTP %d", resp.StatusCode)
	}
	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return TLE{}, fmt.Errorf("reading space-track response: %w", err)
	}

	rawLines := splitNonEmptyLines(string(respData))
	if len(rawLines) < 2 {
		return TLE{}, fmt.Errorf("invalid TLE response from space-track")
	}
	if strings.TrimSpace(name) == "" {
		name = "NORAD " + norad
	}
	return ParseTLE(name, rawLines[0], rawLines[1])
}

func extractNorad(str string) string {
	start := strings.Index(str, "(")
	end := strings.Index(str, ")")
	if start == -1 || end == -1 || start >= end {
		return ""
	}
	return str[start+1 : end]
}

func PrintNORADInfo(norad string, name string) {
	vals := url.Values{}
	vals.Add("identity", os.Getenv("SPACE_TRACK_USERNAME"))
	vals.Add("password", os.Getenv("SPACE_TRACK_PASSWORD"))
	vals.Add("query", "https://www.space-track.org/basicspacedata/query/class/gp_history/format/tle/NORAD_CAT_ID/"+norad+"/orderby/EPOCH%20desc/limit/1")

	resp, err := defaultHTTPClient.PostForm(authURL, vals)
	if err != nil {
		fmt.Println(color.Ize(color.Red, "  [!] ERROR: API REQUEST TO SPACE TRACK"))
		return
	}

	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		fmt.Println(color.Ize(color.Red, "  [!] ERROR: API REQUEST TO SPACE TRACK"))
		return
	}
	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(color.Ize(color.Red, "  [!] ERROR: API REQUEST TO SPACE TRACK"))
		return
	}

	rawLines := splitNonEmptyLines(string(respData))
	if len(rawLines) < 2 {
		fmt.Println(color.Ize(color.Red, "  [!] ERROR: INVALID TLE RESPONSE FROM SPACE TRACK"))
		return
	}
	tle, err := ParseTLE(name, rawLines[0], rawLines[1])
	if err != nil {
		fmt.Println(color.Ize(color.Red, "  [!] ERROR: INVALID TLE FORMAT"))
		return
	}
	PrintTLE(tle)
}

func SelectSatellite() string {
	vals := url.Values{}
	vals.Add("identity", os.Getenv("SPACE_TRACK_USERNAME"))
	vals.Add("password", os.Getenv("SPACE_TRACK_PASSWORD"))
	vals.Add("query", "https://www.space-track.org/basicspacedata/query/class/satcat/orderby/SATNAME asc/limit/10/emptyresult/show")

	resp, err := defaultHTTPClient.PostForm(authURL, vals)
	if err != nil {
		fmt.Println(color.Ize(color.Red, "  [!] ERROR: API REQUEST TO SPACE TRACK"))
		return ""
	}

	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		fmt.Println(color.Ize(color.Red, "  [!] ERROR: API REQUEST TO SPACE TRACK"))
		return ""
	}
	respData, err := io.ReadAll(resp.Body)

	if err != nil {
		fmt.Println(color.Ize(color.Red, "  [!] ERROR: API REQUEST TO SPACE TRACK"))
		return ""
	}

	var sats []Satellite
	if err := json.Unmarshal(respData, &sats); err != nil {
		fmt.Println(color.Ize(color.Red, "  [!] ERROR: API REQUEST TO SPACE TRACK"))
		return ""
	}

	var satStrings []string
	for _, sat := range sats {
		satStrings = append(satStrings, sat.SATNAME+" ("+sat.NORAD_CAT_ID+")")
	}
	prompt := promptui.Select{
		Label: "Select a Satellite 🛰",
		Items: satStrings,
	}
	_, result, err := prompt.Run()
	if err != nil {
		fmt.Println(color.Ize(color.Red, "  [!] PROMPT FAILED"))
		return ""
	}
	return result
}

func GenRowString(intro string, input string) string {
	totalCount := 4 + len(intro) + len(input) + 2
	useCount := 63 - totalCount
	if useCount < 0 {
		useCount = 0
	}
	return "║ " + intro + ": " + input + strings.Repeat(" ", useCount) + " ║"
}

func splitNonEmptyLines(raw string) []string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func Option(min int, max int) int {
	fmt.Print("\n ENTER INPUT > ")
	var selection string
	fmt.Scanln(&selection)
	num, err := strconv.Atoi(selection)
	if err != nil {
		fmt.Println(color.Ize(color.Red, "  [!] INVALID INPUT"))
		return Option(min, max)
	} else {
		if num == min {
			fmt.Println(color.Ize(color.Blue, " Escaping Orbit..."))
			os.Exit(1)
			return 0
		} else if num > min && num < max+1 {
			return num
		} else {
			fmt.Println(color.Ize(color.Red, "  [!] INVALID INPUT"))
			return Option(min, max)
		}
	}
}
