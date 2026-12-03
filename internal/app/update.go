package app

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// LatestReleaseURL is the latest non-prerelease of this repository (ADR-0019).
const LatestReleaseURL = "https://api.github.com/repos/cionz0/hdsort/releases/latest"

// NothingNewToday is the About sentence when the latest release is not newer.
const NothingNewToday = "Nothing new today."

// ReleaseOffer is a newer release the owner may open.
// Version is the tag. Page is that release’s html_url.
type ReleaseOffer struct {
	Version string
	Page    string
}

// UpdateCheck is one latest-release result.
// A newer release sets Offer and leaves Notice empty.
// An equal or older comparable tag sets Notice to NothingNewToday and leaves Offer empty.
// A failed request, a tag of another shape, or a newer tag with no page leaves both empty.
type UpdateCheck struct {
	Offer  ReleaseOffer
	Notice string
}

// CheckLatestRelease reads one latest-release document.
func CheckLatestRelease(current, endpoint string, client *http.Client) UpdateCheck {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return UpdateCheck{}
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "hdsort")
	resp, err := client.Do(req)
	if err != nil {
		return UpdateCheck{}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, resp.Body)
		return UpdateCheck{}
	}
	var body struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return UpdateCheck{}
	}
	if _, ok := parseVersion(body.TagName); !ok {
		return UpdateCheck{}
	}
	if _, ok := parseVersion(current); !ok {
		return UpdateCheck{}
	}
	if newerVersion(body.TagName, current) {
		if body.HTMLURL == "" {
			return UpdateCheck{}
		}
		return UpdateCheck{Offer: ReleaseOffer{Version: body.TagName, Page: body.HTMLURL}}
	}
	return UpdateCheck{Notice: NothingNewToday}
}

// OpenRelease asks the browser port to open one release page.
func OpenRelease(browser interface{ Open(string) error }, url string) error {
	if browser == nil {
		return errors.New("no browser")
	}
	if url == "" {
		return errors.New("no release page")
	}
	return browser.Open(url)
}

func newerVersion(latest, current string) bool {
	next, ok := parseVersion(latest)
	if !ok {
		return false
	}
	have, ok := parseVersion(current)
	if !ok {
		return false
	}
	for i := 0; i < 3; i++ {
		if next[i] != have[i] {
			return next[i] > have[i]
		}
	}
	return false
}

func parseVersion(s string) ([3]int, bool) {
	if !strings.HasPrefix(s, "v") {
		return [3]int{}, false
	}
	parts := strings.Split(s[1:], ".")
	if len(parts) != 3 {
		return [3]int{}, false
	}
	var n [3]int
	for i, part := range parts {
		if part == "" || (len(part) > 1 && part[0] == '0') {
			return [3]int{}, false
		}
		for _, r := range part {
			if r < '0' || r > '9' {
				return [3]int{}, false
			}
		}
		v, err := strconv.Atoi(part)
		if err != nil {
			return [3]int{}, false
		}
		n[i] = v
	}
	return n, true
}
