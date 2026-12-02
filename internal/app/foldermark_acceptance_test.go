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

func TestAcceptance_FolderMarkWaitsForApply(t *testing.T) {
	root, trashDir := scanAndTrash(t)
	folder := filepath.Join(root, "a")
	kept := filepath.Join(folder, "keep.txt")
	sibling := filepath.Join(root, "c", "other.txt")
	writeFile(t, kept, []byte("keep"))
	writeFile(t, sibling, []byte("other"))
	files := []domain.FileRef{{
		Path: kept, Size: 4, Readable: true, ContentID: "keep-id",
	}}
	session, err := app.MarkFolder(domain.NewSession(root), folder, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(session.Decisions) != 1 || session.Decisions[0].Choice != domain.ChoiceDelete || session.Decisions[0].Path != folder {
		t.Fatalf("decision = %+v", session.Decisions)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Fatal(err)
	}
	store := openStore(t)
	port := trash.NewFreedesktop(trashDir)
	disk := filesystem.NewOpener()
	report, err := app.DryRun(session, files, store, port, disk)
	if err != nil {
		t.Fatal(err)
	}
	if !trashLists(report.Trash, folder) {
		t.Fatalf("dry run trash = %v", report.Trash)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Fatal(err)
	}

	cleared, err := app.UnmarkFolder(session, folder)
	if err != nil {
		t.Fatal(err)
	}
	if len(cleared.Decisions) != 0 {
		t.Fatalf("decisions after clear = %+v", cleared.Decisions)
	}
	if _, err := app.Apply(cleared, files, store, port, disk); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(folder); err != nil {
		t.Fatalf("cleared folder: %v", err)
	}

	session, err = app.MarkFolder(domain.NewSession(root), folder, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Apply(session, files, store, port, disk); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(kept); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("kept file = %v", err)
	}
	if _, err := os.Stat(sibling); err != nil {
		t.Fatal(err)
	}
	entries, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.ContentID == "keep-id" || entry.Path == kept {
			t.Fatalf("library kept a file inside the folder: %+v", entry)
		}
	}
}

func TestAcceptance_FolderMarkRefusesOriginals(t *testing.T) {
	root := t.TempDir()
	originals := filepath.Join(root, "originals")
	nested := filepath.Join(originals, "nested")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(originals, "keep.txt"), []byte("keep"))
	session, err := app.KeepForThisScan(domain.NewSession(root), originals)
	if err != nil {
		t.Fatal(err)
	}
	for _, folder := range []string{originals, root, nested} {
		next, err := app.MarkFolder(session, folder, nil)
		if !errors.Is(err, app.ErrOriginalsFolder) {
			t.Fatalf("MarkFolder(%s) error = %v", folder, err)
		}
		if len(next.Decisions) != 0 {
			t.Fatalf("MarkFolder(%s) recorded %+v", folder, next.Decisions)
		}
	}
	if _, err := os.Stat(filepath.Join(originals, "keep.txt")); err != nil {
		t.Fatal(err)
	}
}

func trashLists(paths []string, want string) bool {
	want = filepath.Clean(want)
	for _, path := range paths {
		if filepath.Clean(path) == want {
			return true
		}
	}
	return false
}
