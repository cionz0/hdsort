package app

import (
	"image"
	"path/filepath"
	"sort"
	"strings"

	_ "image/gif"  // register GIF for image.Decode
	_ "image/jpeg" // register JPEG for image.Decode
	_ "image/png"  // register PNG for image.Decode

	"github.com/cionz0/hdsort/internal/domain"
)

// UndecodableImages lists readable JPEG, PNG, and GIF files under folder that
// image.Decode rejects. The extension match ignores case. A file that decodes
// is absent. A file inside a kept originals folder is absent. The result is
// ordered by cleaned path.
func UndecodableImages(folder string, files []domain.FileRef, originals []string, source FileReader) ([]domain.FileRef, error) {
	folder = filepath.Clean(folder)
	var picked []domain.FileRef
	for _, file := range files {
		if !file.Readable || !imageExtension(file.Path) {
			continue
		}
		path := filepath.Clean(file.Path)
		if path == folder || !domain.PathInside(folder, path) {
			continue
		}
		if insideAny(originals, path) {
			continue
		}
		rejected, err := decodeRejected(source, path)
		if err != nil {
			return nil, err
		}
		if !rejected {
			continue
		}
		picked = append(picked, file)
	}
	sort.Slice(picked, func(i, j int) bool {
		return filepath.Clean(picked[i].Path) < filepath.Clean(picked[j].Path)
	})
	return picked, nil
}

// UndecodableUnder narrows a scan-wide undecodable list to folder.
// A file inside a kept originals folder is omitted.
func UndecodableUnder(folder string, broken []domain.FileRef, originals []string) []domain.FileRef {
	folder = filepath.Clean(folder)
	var picked []domain.FileRef
	for _, file := range broken {
		path := filepath.Clean(file.Path)
		if path == folder || !domain.PathInside(folder, path) {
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

func imageExtension(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png", ".gif":
		return true
	default:
		return false
	}
}

func decodeRejected(source FileReader, path string) (bool, error) {
	f, err := source.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	if _, _, err := image.Decode(f); err != nil {
		return true, nil
	}
	return false, nil
}
