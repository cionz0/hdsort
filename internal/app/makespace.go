package app

import (
	"path/filepath"
	"sort"
	"time"

	"github.com/cionz0/hdsort/internal/domain"
)

const (
	// ReferenceOpened is a recorded last-opened time.
	ReferenceOpened = "Opened"
	// ReferenceModified is the modification time.
	ReferenceModified = "Modified"
	// ReferenceCreated is a birth time.
	ReferenceCreated = "Created"
	// ReferenceUnknown means none of the three times is present.
	ReferenceUnknown = "Unknown"

	// OrderDefault lists the older reference instant first, then the larger size.
	OrderDefault = "Default"
	// OrderCleanup lists the older reference instant first, then the cleaned path.
	OrderCleanup = "Cleanup"
	// OrderSpace lists the larger size first.
	OrderSpace = "Space"
)

// SpaceFile is one Make space row.
// Kind is Opened, Modified, Created, or Unknown.
// Instant is the reference time. It is zero when Kind is Unknown.
type SpaceFile struct {
	File    domain.FileRef
	Kind    string
	Instant time.Time
}

// SpaceList is how many files to show, which filters apply, and which order to use.
// K is the maximum number of rows. MinSize and MinAge start at zero, and zero removes nothing.
// Order is Default, Cleanup, or Space. Any other value is Default.
// Now is the clock the age filter compares against.
type SpaceList struct {
	K       int
	MinSize int64
	MinAge  time.Duration
	Order   string
	Now     time.Time
}

// MakeSpace lists readable files under folder for the owner to mark.
// A file of size 0, a file inside a kept originals folder, and a member of an
// exact or similar group are left out. Nothing in the result is a delete decision.
func MakeSpace(folder string, files []domain.FileRef, exact []domain.ExactGroup, similar []domain.SimilarGroup, originals []string, list SpaceList) []SpaceFile {
	if list.K < 1 {
		return nil
	}
	folder = filepath.Clean(folder)
	grouped := map[string]struct{}{}
	for _, group := range exact {
		for _, member := range group.Members() {
			grouped[filepath.Clean(member.Path)] = struct{}{}
		}
	}
	for _, group := range similar {
		for _, member := range group.Members() {
			grouped[filepath.Clean(member.Path)] = struct{}{}
		}
	}
	cutoff := list.Now.Add(-list.MinAge)
	var dated, undated []SpaceFile
	for _, file := range files {
		if !file.Readable || file.Size == 0 || file.Size < list.MinSize {
			continue
		}
		path := filepath.Clean(file.Path)
		if path == folder || !domain.PathInside(folder, path) {
			continue
		}
		if _, ok := grouped[path]; ok {
			continue
		}
		if insideAny(originals, path) {
			continue
		}
		kind, instant, ok := referenceInstant(file)
		row := SpaceFile{File: file, Kind: kind, Instant: instant}
		if !ok {
			undated = append(undated, row)
			continue
		}
		if instant.After(cutoff) {
			continue
		}
		dated = append(dated, row)
	}
	sortSpace(dated, list.Order)
	if len(dated) >= list.K {
		return dated[:list.K]
	}
	sort.Slice(undated, func(i, j int) bool {
		return largerThenPath(undated[i], undated[j])
	})
	room := list.K - len(dated)
	if room > len(undated) {
		room = len(undated)
	}
	return append(dated, undated[:room]...)
}

// MarkSpaceFile records a delete decision for path. The file stays on disk until Apply.
func MarkSpaceFile(session domain.Session, path string) (domain.Session, error) {
	return domain.RecordDecision(session, path, domain.ChoiceDelete)
}

// UnmarkSpaceFile removes the decision for path. A second Delete on a marked row calls this.
func UnmarkSpaceFile(session domain.Session, path string) (domain.Session, error) {
	return domain.ClearDecision(session, path)
}

func referenceInstant(file domain.FileRef) (string, time.Time, bool) {
	if !file.Opened.IsZero() {
		return ReferenceOpened, file.Opened, true
	}
	if !file.ModTime.IsZero() {
		return ReferenceModified, file.ModTime, true
	}
	if !file.Created.IsZero() {
		return ReferenceCreated, file.Created, true
	}
	return ReferenceUnknown, time.Time{}, false
}

func sortSpace(rows []SpaceFile, order string) {
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		switch order {
		case OrderCleanup:
			if !a.Instant.Equal(b.Instant) {
				return a.Instant.Before(b.Instant)
			}
			return cleanedPath(a) < cleanedPath(b)
		case OrderSpace:
			return largerThenPath(a, b)
		default:
			if !a.Instant.Equal(b.Instant) {
				return a.Instant.Before(b.Instant)
			}
			if a.File.Size != b.File.Size {
				return a.File.Size > b.File.Size
			}
			return cleanedPath(a) < cleanedPath(b)
		}
	})
}

func largerThenPath(a, b SpaceFile) bool {
	if a.File.Size != b.File.Size {
		return a.File.Size > b.File.Size
	}
	return cleanedPath(a) < cleanedPath(b)
}

func cleanedPath(row SpaceFile) string {
	return filepath.Clean(row.File.Path)
}
