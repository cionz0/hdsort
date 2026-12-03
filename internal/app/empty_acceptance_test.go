package app_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/cionz0/hdsort/internal/adapters/filesystem"
	"github.com/cionz0/hdsort/internal/adapters/trash"
	"github.com/cionz0/hdsort/internal/app"
	"github.com/cionz0/hdsort/internal/domain"
)

func TestAcceptance_EmptyFilesAreSuggested(t *testing.T) {
	root := t.TempDir()
	empty := filepath.Join(root, "empty.txt")
	note := filepath.Join(root, "note.txt")
	writeFile(t, empty, nil)
	writeFile(t, note, []byte("note"))
	result := scan(t, root, "", nil)
	got := app.EmptyFiles(root, result.Files)
	if len(got) != 1 || got[0].Path != empty {
		t.Fatalf("empty files = %v", filePaths(got))
	}
}

func TestAcceptance_EmptyDirectoryIsSuggested(t *testing.T) {
	root := t.TempDir()
	vacant := filepath.Join(root, "vacant")
	parentVacant := filepath.Join(root, "parent", "vacant")
	holds := filepath.Join(root, "holds")
	linked := filepath.Join(root, "linked")
	if err := os.MkdirAll(vacant, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(parentVacant, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(holds, "a.txt"), []byte("a"))
	if err := os.MkdirAll(linked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("missing", filepath.Join(linked, "gone")); err != nil {
		t.Fatal(err)
	}
	got, err := filesystem.NewWalker(nil).EmptyDirectories(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if !sameNames(baseNames(got), []string{"vacant", "vacant"}) {
		t.Fatalf("empty directories = %v", got)
	}
	for _, dir := range got {
		base := filepath.Base(dir)
		parent := filepath.Base(filepath.Dir(dir))
		if base == "parent" || base == "holds" || base == "linked" || parent == "holds" || parent == "linked" {
			t.Fatalf("listed %s", dir)
		}
	}
	if !hasDir(got, vacant) || !hasDir(got, parentVacant) {
		t.Fatalf("empty directories = %v", got)
	}
}

func TestAcceptance_EmptyFileMarkWaitsForApply(t *testing.T) {
	root, trashDir := scanAndTrash(t)
	empty := filepath.Join(root, "empty.txt")
	writeFile(t, empty, nil)
	result := scan(t, root, "", nil)
	var file domain.FileRef
	for _, item := range result.Files {
		if item.Path == empty {
			file = item
		}
	}
	if file.Path == "" || file.ContentID == "" || file.Size != 0 {
		t.Fatalf("scanned empty file = %+v", file)
	}
	session, err := app.MarkSpaceFile(result.Session, empty)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(empty); err != nil {
		t.Fatal(err)
	}
	store := openStore(t)
	port := trash.NewFreedesktop(trashDir)
	disk := filesystem.NewOpener()
	cleared, err := app.UnmarkSpaceFile(session, empty)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Apply(cleared, result.Files, store, port, disk); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(empty); err != nil {
		t.Fatalf("cleared file: %v", err)
	}
	session, err = app.MarkSpaceFile(domain.NewSession(root), empty)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Apply(session, []domain.FileRef{file}, store, port, disk); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(empty); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("empty file = %v", err)
	}
}

func baseNames(paths []string) []string {
	names := make([]string, len(paths))
	for i, path := range paths {
		names[i] = filepath.Base(path)
	}
	return names
}

func hasDir(paths []string, want string) bool {
	want = filepath.Clean(want)
	for _, path := range paths {
		if filepath.Clean(path) == want {
			return true
		}
	}
	return false
}
