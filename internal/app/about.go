package app

import (
	"strconv"
	"strings"
	"time"
)

const copyrightLine = "Copyright 2026 cionzo (https://github.com/cionz0/hdsort)"

// AboutLines is the About panel, one line each.
// version is the Semantic Version string. An empty version is v0.0.0.
// arch is this binary’s architecture, such as arm64.
// built is an RFC3339 timestamp. Empty or unparseable means the date line is absent.
// now is the clock the relative day is compared against, in its location.
func AboutLines(version, arch, built string, now time.Time) []string {
	if version == "" {
		version = "v0.0.0"
	}
	lines := []string{"hdsort", version + " (" + arch + ")"}
	if when, err := time.Parse(time.RFC3339, built); err == nil {
		local := when.In(now.Location())
		lines = append(lines, local.Format("Jan 2, 2006, 3:04 PM")+" ("+relativeDay(local, now.In(now.Location()))+")")
	}
	lines = append(lines, copyrightLine)
	return lines
}

// AboutCopyText is AboutLines joined by newlines, with no blank date line.
func AboutCopyText(version, arch, built string, now time.Time) string {
	return strings.Join(AboutLines(version, arch, built, now), "\n")
}

// RequestAbout starts redraw on a new goroutine and returns without calling it.
// A nil redraw returns immediately. The macOS menu action uses this so the
// AppKit thread does not redraw the window itself.
func RequestAbout(redraw func()) {
	if redraw == nil {
		return
	}
	go redraw()
}

func relativeDay(built, now time.Time) string {
	days := calendarDays(now) - calendarDays(built)
	if days <= 0 {
		return "today"
	}
	if days == 1 {
		return "1 day ago"
	}
	return strconv.Itoa(days) + " days ago"
}

func calendarDays(t time.Time) int {
	y, m, d := t.Date()
	return int(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400)
}
