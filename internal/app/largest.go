package app

import (
	"path/filepath"
	"sort"

	"github.com/cionz0/hdsort/internal/domain"
)

const largestLimit = 20

// LargestFiles returns up to 20 readable files under folder, including nested
// files, largest first. A tie breaks by cleaned path. A file of size 0, a
// file inside a kept originals folder, and a member of an exact or similar
// group are left out.
func LargestFiles(folder string, files []domain.FileRef, exact []domain.ExactGroup, similar []domain.SimilarGroup, originals []string) []domain.FileRef {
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
	var picked []domain.FileRef
	for _, file := range files {
		if !file.Readable || file.Size == 0 {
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
		picked = append(picked, file)
	}
	sort.Slice(picked, func(i, j int) bool {
		if picked[i].Size != picked[j].Size {
			return picked[i].Size > picked[j].Size
		}
		return filepath.Clean(picked[i].Path) < filepath.Clean(picked[j].Path)
	})
	if len(picked) > largestLimit {
		picked = picked[:largestLimit]
	}
	return picked
}

// TrashFile moves one path to Trash. It does not write the library and it is not Apply.
func TrashFile(path string, trash Trasher) error {
	path = filepath.Clean(path)
	if path == "" || path == "." {
		return domain.ErrEmptyPath
	}
	return trash.Trash(path)
}
