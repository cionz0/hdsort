package app

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cionz0/hdsort/internal/domain"
)

// ArrangeByType proposes a move for each readable file under folder whose
// extension matches a type directory (ADR-0018). The destination directory
// is directly under the scan root, and the file name is the source base name.
// Nothing is confirmed. A file already in that directory, a file inside a
// kept originals folder, and a file whose destination is already proposed
// or already on disk are omitted. DefaultLayout is not used here.
func ArrangeByType(root, folder string, files []domain.FileRef, originals []string) ([]domain.LayoutMove, error) {
	root = filepath.Clean(root)
	folder = filepath.Clean(folder)
	ordered := append([]domain.FileRef(nil), files...)
	sort.Slice(ordered, func(i, j int) bool {
		return filepath.Clean(ordered[i].Path) < filepath.Clean(ordered[j].Path)
	})
	taken := map[string]struct{}{}
	var moves []domain.LayoutMove
	for _, file := range ordered {
		if !file.Readable {
			continue
		}
		path := filepath.Clean(file.Path)
		if path == folder || !domain.PathInside(folder, path) {
			continue
		}
		dir, ok := typeDirectory(path)
		if !ok {
			continue
		}
		if insideAny(originals, path) {
			continue
		}
		destination := filepath.Join(root, dir, filepath.Base(path))
		if filepath.Dir(path) == filepath.Join(root, dir) || path == destination {
			continue
		}
		key := filepath.Clean(destination)
		if _, ok := taken[key]; ok {
			continue
		}
		if _, err := os.Stat(destination); err == nil {
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		move, err := domain.NewLayoutMove(root, path, destination)
		if err != nil {
			return nil, err
		}
		taken[key] = struct{}{}
		moves = append(moves, move)
	}
	return moves, nil
}

func typeDirectory(path string) (string, bool) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png", ".gif", ".heic", ".heif", ".webp", ".tif", ".tiff":
		return "Images", true
	case ".mp4", ".mov", ".m4v", ".avi", ".mkv":
		return "Videos", true
	case ".mp3", ".m4a", ".aac", ".flac", ".wav", ".aiff":
		return "Audio", true
	case ".pdf", ".txt", ".md", ".rtf":
		return "Documents", true
	case ".zip", ".tar", ".gz", ".tgz", ".7z", ".rar":
		return "Archives", true
	default:
		return "", false
	}
}
