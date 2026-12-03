package app_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cionz0/hdsort/internal/app"
)

func TestAcceptance_AboutMenuReturnsBeforeRedraw(t *testing.T) {
	app.RequestAbout(nil)
	release := make(chan struct{})
	ran := make(chan struct{})
	returned := make(chan struct{})
	go func() {
		defer close(returned)
		app.RequestAbout(func() {
			<-release
			close(ran)
		})
	}()
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("RequestAbout did not return while redraw was blocked")
	}
	select {
	case <-ran:
		t.Fatal("redraw finished before the channel was released")
	default:
	}
	close(release)
	select {
	case <-ran:
	case <-time.After(time.Second):
		t.Fatal("redraw did not run after release")
	}
}

func TestAcceptance_AboutShowsVersionAndCopyright(t *testing.T) {
	built := time.Date(2026, 12, 1, 22, 11, 0, 0, time.UTC)
	now := built.Add(24 * time.Hour)
	lines := app.AboutLines("v1.2.3", "arm64", built.Format(time.RFC3339), now)
	text := strings.Join(lines, "\n")
	wantDate := built.In(now.Location()).Format("Jan 2, 2006, 3:04 PM") + " (1 day ago)"
	want := []string{
		"hdsort",
		"v1.2.3 (arm64)",
		wantDate,
		"Copyright 2026 cionzo (https://github.com/cionz0/hdsort)",
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Fatalf("lines = %q", lines)
	}
	if strings.Contains(text, "Universal") || strings.Contains(text, "All rights reserved") {
		t.Fatalf("lines = %q", text)
	}
}

func TestAcceptance_AboutOmitsUnknownBuildTime(t *testing.T) {
	lines := app.AboutLines("v0.0.0", "amd64", "", time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC))
	if len(lines) != 3 || lines[0] != "hdsort" || lines[1] != "v0.0.0 (amd64)" || lines[2] != "Copyright 2026 cionzo (https://github.com/cionz0/hdsort)" {
		t.Fatalf("lines = %#v", lines)
	}
}

func TestAcceptance_AboutCopyText(t *testing.T) {
	built := time.Date(2026, 12, 1, 22, 11, 0, 0, time.UTC)
	now := built.Add(24 * time.Hour)
	dated := app.AboutCopyText("v1.2.3", "arm64", built.Format(time.RFC3339), now)
	if dated != strings.Join(app.AboutLines("v1.2.3", "arm64", built.Format(time.RFC3339), now), "\n") {
		t.Fatalf("copy = %q", dated)
	}
	undated := app.AboutCopyText("v0.0.0", "amd64", "", now)
	if strings.Contains(undated, "\n\n") || strings.Count(undated, "\n") != 2 {
		t.Fatalf("undated copy = %q", undated)
	}
}

func TestAcceptance_UpdateCheckSaysNothingNewToday(t *testing.T) {
	cases := []struct {
		name    string
		tag     string
		current string
	}{
		{name: "same", tag: "v1.2.3", current: "v1.2.3"},
		{name: "older", tag: "v1.2.2", current: "v1.2.3"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, `{"tag_name":"`+tc.tag+`","html_url":"https://example.test/`+tc.tag+`"}`)
			}))
			t.Cleanup(server.Close)
			browser := &recordingBrowser{}
			got := app.CheckLatestRelease(tc.current, server.URL, server.Client())
			if got.Notice != app.NothingNewToday || got.Offer != (app.ReleaseOffer{}) || len(browser.urls) != 0 {
				t.Fatalf("check = %+v opened %v", got, browser.urls)
			}
		})
	}
}

func TestAcceptance_UpdateCheckIsQuietWhenCurrent(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		current string
	}{
		{name: "missing", status: http.StatusNotFound, body: `{}`, current: "v1.2.3"},
		{name: "not a version", status: http.StatusOK, body: `{"tag_name":"nightly","html_url":"https://example.test/n"}`, current: "v1.2.3"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			}))
			t.Cleanup(server.Close)
			browser := &recordingBrowser{}
			got := app.CheckLatestRelease(tc.current, server.URL, server.Client())
			if got.Notice != "" || got.Offer != (app.ReleaseOffer{}) || len(browser.urls) != 0 {
				t.Fatalf("check = %+v opened %v", got, browser.urls)
			}
		})
	}
}

func TestAcceptance_UpdateCheckOffersNewerRelease(t *testing.T) {
	const page = "https://github.com/cionz0/hdsort/releases/tag/v1.2.10"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"tag_name":"v1.2.10","html_url":"`+page+`"}`)
	}))
	t.Cleanup(server.Close)
	got := app.CheckLatestRelease("v1.2.9", server.URL, server.Client())
	if got.Notice != "" || got.Offer.Version != "v1.2.10" || got.Offer.Page != page {
		t.Fatalf("check = %+v", got)
	}
	browser := &recordingBrowser{}
	if err := app.OpenRelease(browser, got.Offer.Page); err != nil {
		t.Fatal(err)
	}
	if len(browser.urls) != 1 || browser.urls[0] != page {
		t.Fatalf("opened %v", browser.urls)
	}
}

type recordingBrowser struct {
	urls []string
}

func (b *recordingBrowser) Open(url string) error {
	b.urls = append(b.urls, url)
	return nil
}
