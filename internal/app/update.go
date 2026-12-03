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

// ReleaseOffer is a newer release the owner may open.
// Version is the tag. Page is that release’s html_url.
type ReleaseOffer struct {
	Version string
	Page    string
}

// CheckLatestRelease reads one latest-release document.
// It offers the release only when its tag is a newer vMAJOR.MINOR.PATCH than current.
// An equal or older tag, a tag of another shape, a failed request, or a body without a page returns ok false.
func CheckLatestRelease(current, endpoint string, client *http.Client) (ReleaseOffer, bool) {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return ReleaseOffer{}, false
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "hdsort")
	resp, err := client.Do(req)
	if err != nil {
		return ReleaseOffer{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, resp.Body)
		return ReleaseOffer{}, false
	}
	var body struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return ReleaseOffer{}, false
	}
	if body.HTMLURL == "" || !newerVersion(body.TagName, current) {
		return ReleaseOffer{}, false
	}
	return ReleaseOffer{Version: body.TagName, Page: body.HTMLURL}, true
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
