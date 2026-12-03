package app

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/cionz0/hdsort/internal/domain"
)

// TemporaryFiles lists readable files under folder whose base name is an editor leftover.
// The match ignores case. A file inside a kept originals folder is omitted.
// A matching file can still belong to an exact or similar group.
// The result is ordered by cleaned path.
func TemporaryFiles(folder string, files []domain.FileRef, originals []string) []domain.FileRef {
	folder = filepath.Clean(folder)
	var picked []domain.FileRef
	for _, file := range files {
		if !file.Readable {
			continue
		}
		path := filepath.Clean(file.Path)
		if path == folder || !domain.PathInside(folder, path) {
			continue
		}
		if !temporaryName(filepath.Base(path)) {
			continue
		}
		if insideAny(originals, path) {
			continue
		}
		picked = append(picked, file)
	}
	sort.Slice(picked, func(i, j int) bool {
		return filepath.Clean(picked[i].Path) < filepath.Clean(picked[j].Path)
	})
	return picked
}

func temporaryName(name string) bool {
	name = strings.ToLower(name)
	switch {
	case strings.HasSuffix(name, "~"):
		return true
	case strings.HasSuffix(name, ".tmp"), strings.HasSuffix(name, ".temp"):
		return true
	case strings.HasSuffix(name, ".swp"), strings.HasSuffix(name, ".swo"):
		return true
	case strings.HasPrefix(name, "~$"):
		return true
	default:
		return false
	}
}
