package app

import (
	"path/filepath"
	"sort"

	"github.com/cionz0/hdsort/internal/domain"
)

// EmptyFiles lists readable files of size 0 under folder, including nested files.
// The folder itself is not a file. The result is ordered by cleaned path.
func EmptyFiles(folder string, files []domain.FileRef) []domain.FileRef {
	folder = filepath.Clean(folder)
	var picked []domain.FileRef
	for _, file := range files {
		if !file.Readable || file.Size != 0 {
			continue
		}
		path := filepath.Clean(file.Path)
		if path == folder || !domain.PathInside(folder, path) {
			continue
		}
		picked = append(picked, file)
	}
	sort.Slice(picked, func(i, j int) bool {
		return filepath.Clean(picked[i].Path) < filepath.Clean(picked[j].Path)
	})
	return picked
}

// DirectoriesUnder returns cleaned paths from dirs that are strictly inside folder.
func DirectoriesUnder(folder string, dirs []string) []string {
	folder = filepath.Clean(folder)
	var picked []string
	for _, dir := range dirs {
		dir = filepath.Clean(dir)
		if dir == folder || !domain.PathInside(folder, dir) {
			continue
		}
		picked = append(picked, dir)
	}
	sort.Strings(picked)
	return picked
}
