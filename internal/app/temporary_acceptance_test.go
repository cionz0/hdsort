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

func TestAcceptance_TemporaryNamesAreSuggested(t *testing.T) {
	root := t.TempDir()
	notes := filepath.Join(root, "notes~")
	swp := filepath.Join(root, ".notes.swp")
	draft := filepath.Join(root, "draft.tmp")
	lock := filepath.Join(root, "~$lock.docx")
	swo := filepath.Join(root, "copy.SWO")
	nested := filepath.Join(root, "sub", "cache.temp")
	keep := filepath.Join(root, "keep.txt")
	dist := filepath.Join(root, "dist", "file.txt")
	kept := filepath.Join(root, "originals", "notes~")
	writeFile(t, notes, []byte("n"))
	writeFile(t, swp, []byte("s"))
	writeFile(t, draft, []byte("d"))
	writeFile(t, lock, []byte("l"))
	writeFile(t, swo, []byte("o"))
	writeFile(t, nested, []byte("c"))
	writeFile(t, keep, []byte("k"))
	writeFile(t, dist, []byte("f"))
	writeFile(t, kept, []byte("kept"))
	result := scan(t, root, "", nil)
	got := app.TemporaryFiles(root, result.Files, []string{filepath.Join(root, "originals")})
	want := []string{swp, swo, draft, notes, nested, lock}
	if !sameNames(filePaths(got), want) {
		t.Fatalf("temporary files = %v", filePaths(got))
	}
}

func TestAcceptance_TemporaryMarkWaitsForApply(t *testing.T) {
	root, trashDir := scanAndTrash(t)
	notes := filepath.Join(root, "notes~")
	writeFile(t, notes, []byte("draft"))
	result := scan(t, root, "", nil)
	var file domain.FileRef
	for _, item := range result.Files {
		if item.Path == notes {
			file = item
		}
	}
	if file.Path == "" || file.ContentID == "" {
		t.Fatalf("scanned notes~ = %+v", file)
	}
	listed := app.TemporaryFiles(root, result.Files, nil)
	if len(listed) != 1 || listed[0].Path != notes {
		t.Fatalf("temporary files = %v", filePaths(listed))
	}
	session, err := app.MarkSpaceFile(result.Session, notes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(notes); err != nil {
		t.Fatal(err)
	}
	store := openStore(t)
	port := trash.NewFreedesktop(trashDir)
	disk := filesystem.NewOpener()
	cleared, err := app.UnmarkSpaceFile(session, notes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Apply(cleared, result.Files, store, port, disk); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(notes); err != nil {
		t.Fatalf("cleared file: %v", err)
	}
	session, err = app.MarkSpaceFile(domain.NewSession(root), notes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Apply(session, []domain.FileRef{file}, store, port, disk); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(notes); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("notes~ = %v", err)
	}
}
