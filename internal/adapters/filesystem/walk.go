package filesystem

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/cionz0/hdsort/internal/app"
)

// Probe reports the platform dataless flag for one file.
// A temporary file cannot raise that flag, so tests pass a probe.
// A nil probe uses the OS check. The probe is not a way to skip hashing
// in production.
type Probe interface {
	Dataless(path string, info fs.FileInfo) bool
}

type osProbe struct{}

// Walker walks a directory tree. It does not follow symlinks.
type Walker struct {
	probe Probe
}

// NewWalker returns a walker. A nil probe uses the OS dataless flag.
func NewWalker(probe Probe) *Walker {
	if probe == nil {
		probe = osProbe{}
	}
	return &Walker{probe: probe}
}

// Walk returns regular files under root, plus symlinks marked as symlinks.
// Directories named .git or node_modules are skipped, and so is dataDir
// when it is non-empty. System metadata files and directories are omitted
// and are not reported as skipped. Symlinks are not followed. Each one is
// returned with its destination so the scan can show it as a symlink.
func (w *Walker) Walk(root, dataDir string) ([]app.FileEntry, error) {
	root = filepath.Clean(root)
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("scan root is not a directory: %s", root)
	}
	if dataDir != "" {
		dataDir = filepath.Clean(dataDir)
	}

	var entries []app.FileEntry
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		path = filepath.Clean(path)
		if path != root && d.Type()&fs.ModeSymlink != 0 {
			if inside(dataDir, path) {
				return nil
			}
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			entries = append(entries, app.FileEntry{
				Path:         path,
				Availability: symlinkAvailability(path, target),
				Target:       target,
			})
			return nil
		}
		if d.IsDir() {
			if path != root && (skipDirName(d.Name()) || inside(dataDir, path)) {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if inside(dataDir, path) || skipMetadataFile(d.Name()) {
			return nil
		}
		fileInfo, err := d.Info()
		if err != nil {
			return err
		}
		availability := app.AvailabilityReadable
		if w.probe.Dataless(path, fileInfo) {
			availability = app.AvailabilityDataless
		}
		// Opened stays zero. A non-zero access time is not a record that the file was opened.
		entries = append(entries, app.FileEntry{
			Path:         path,
			Size:         fileInfo.Size(),
			ModTime:      fileInfo.ModTime(),
			Created:      birthTime(path, fileInfo),
			Availability: availability,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}

// EmptyDirectories lists directories under root that have no child directory
// and for which Walk would return nothing inside. The root itself is not listed.
// A skipped symlink counts as something returned. A metadata file the walk omits does not.
func (w *Walker) EmptyDirectories(root, dataDir string) ([]string, error) {
	root = filepath.Clean(root)
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("scan root is not a directory: %s", root)
	}
	if dataDir != "" {
		dataDir = filepath.Clean(dataDir)
	}
	seen := map[string]*dirState{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		path = filepath.Clean(path)
		if path != root && d.Type()&fs.ModeSymlink != 0 {
			if !inside(dataDir, path) {
				markReturned(seen, root, path)
			}
			return nil
		}
		if d.IsDir() {
			if path != root && (skipDirName(d.Name()) || inside(dataDir, path)) {
				noteChild(seen, root, path)
				return fs.SkipDir
			}
			if path != root {
				if seen[path] == nil {
					seen[path] = &dirState{}
				}
				noteChild(seen, root, path)
			}
			return nil
		}
		if !d.Type().IsRegular() || inside(dataDir, path) || skipMetadataFile(d.Name()) {
			return nil
		}
		markReturned(seen, root, path)
		return nil
	})
	if err != nil {
		return nil, err
	}
	var empty []string
	for path, state := range seen {
		if state.child || state.hit {
			continue
		}
		empty = append(empty, path)
	}
	sort.Strings(empty)
	return empty, nil
}

type dirState struct {
	child bool
	hit   bool
}

func noteChild(seen map[string]*dirState, root, path string) {
	parent := filepath.Dir(path)
	if parent == root || parent == path {
		return
	}
	state := seen[parent]
	if state == nil {
		state = &dirState{}
		seen[parent] = state
	}
	state.child = true
}

func markReturned(seen map[string]*dirState, root, path string) {
	dir := filepath.Dir(path)
	for dir != root && inside(root, dir) {
		state := seen[dir]
		if state == nil {
			state = &dirState{}
			seen[dir] = state
		}
		state.hit = true
		next := filepath.Dir(dir)
		if next == dir {
			break
		}
		dir = next
	}
}

func symlinkAvailability(path, target string) app.Availability {
	dest := target
	if !filepath.IsAbs(dest) {
		dest = filepath.Join(filepath.Dir(path), dest)
	}
	_, err := os.Stat(dest)
	if errors.Is(err, os.ErrNotExist) {
		return app.AvailabilityBrokenSymlink
	}
	return app.AvailabilitySymlink
}

func skipDirName(name string) bool {
	if name == ".git" || name == "node_modules" {
		return true
	}
	switch strings.ToLower(name) {
	case "__macosx", ".spotlight-v100", ".fseventsd", ".trashes", ".trash",
		".temporaryitems", ".documentrevisions-v100", ".apdisk",
		"$recycle.bin", "system volume information":
		return true
	}
	rest, ok := strings.CutPrefix(strings.ToLower(name), ".trash-")
	if !ok || rest == "" {
		return false
	}
	for _, r := range rest {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func skipMetadataFile(name string) bool {
	switch strings.ToLower(name) {
	case ".ds_store", ".localized", ".com.apple.timemachine.donotpresent",
		"thumbs.db", "ehthumbs.db", "ehthumbs_vista.db", "desktop.ini", ".directory":
		return true
	}
	if strings.EqualFold(name, "Icon\r") {
		return true
	}
	return strings.HasPrefix(strings.ToLower(name), "._")
}

func inside(dir, path string) bool {
	if dir == "" {
		return false
	}
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// Opener opens files for the hasher.
type Opener struct{}

// NewOpener returns the OS file opener.
func NewOpener() Opener { return Opener{} }

// Open opens path for reading.
func (Opener) Open(path string) (io.ReadSeekCloser, error) {
	return os.Open(path)
}

// Rename moves from to to, creating the destination directory when it is missing.
func (Opener) Rename(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.Rename(from, to)
}

// Stat reports size and modification time for a survivor about to be indexed.
func (Opener) Stat(path string) (int64, time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, time.Time{}, err
	}
	return info.Size(), info.ModTime(), nil
}

// Facts reports size and modification time. A missing path or a path that
// is not a regular file is Exists false and not an error.
func (Opener) Facts(path string) (app.FileFacts, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return app.FileFacts{}, nil
		}
		return app.FileFacts{}, err
	}
	if !info.Mode().IsRegular() {
		return app.FileFacts{}, nil
	}
	return app.FileFacts{
		Exists:  true,
		Size:    info.Size(),
		ModTime: info.ModTime(),
	}, nil
}

var (
	_ app.Walker        = (*Walker)(nil)
	_ app.FileReader    = Opener{}
	_ app.ReconcileDisk = Opener{}
	_ app.Relocator     = Opener{}
)
