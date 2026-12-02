package app_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/cionz0/hdsort/internal/adapters/trash"
	"github.com/cionz0/hdsort/internal/app"
	"github.com/cionz0/hdsort/internal/domain"
)

func TestAcceptance_LargestFilesAreTheTwentyBiggest(t *testing.T) {
	root := t.TempDir()
	var smallest string
	for n := 1; n <= 21; n++ {
		path := filepath.Join(root, fmt.Sprintf("f%02d.bin", n))
		writeFile(t, path, make([]byte, n))
		if n == 1 {
			smallest = path
		}
	}
	result := scan(t, root, "", nil)
	got := app.LargestFiles(root, result.Files, result.Session.Exact, result.Session.Similar, nil)
	if len(got) != 20 {
		t.Fatalf("listed = %d, want 20", len(got))
	}
	if got[0].Size != 21 {
		t.Fatalf("first size = %d, want 21", got[0].Size)
	}
	for i := 1; i < len(got); i++ {
		if got[i].Size > got[i-1].Size {
			t.Fatalf("sizes not descending at %d", i)
		}
	}
	for _, file := range got {
		if file.Path == smallest {
			t.Fatal("the 1-byte file is listed")
		}
	}
}

func TestAcceptance_LargestFilesSkipGroupedAndOriginals(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.jpg"), []byte("same"))
	writeFile(t, filepath.Join(root, "b.jpg"), []byte("same"))
	writeFile(t, filepath.Join(root, "empty.txt"), nil)
	writeFile(t, filepath.Join(root, "originals", "big.bin"), make([]byte, 200))
	unique := filepath.Join(root, "unique.bin")
	writeFile(t, unique, make([]byte, 100))
	result := scan(t, root, "", nil)
	session, err := app.KeepForThisScan(result.Session, filepath.Join(root, "originals"))
	if err != nil {
		t.Fatal(err)
	}
	got := app.LargestFiles(root, result.Files, result.Session.Exact, result.Session.Similar, session.Originals)
	if len(got) != 1 || got[0].Path != unique {
		t.Fatalf("listed = %v, want %s", filePaths(got), unique)
	}
}

func TestAcceptance_TrashLargestFileRemovesIt(t *testing.T) {
	root, trashDir := scanAndTrash(t)
	path := filepath.Join(root, "large.bin")
	writeFile(t, path, make([]byte, 40))
	store := openStore(t)
	before, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	result := scan(t, root, "", nil)
	got := app.LargestFiles(root, result.Files, result.Session.Exact, result.Session.Similar, nil)
	if len(got) != 1 || got[0].Path != path {
		t.Fatalf("listed = %v, want %s", filePaths(got), path)
	}
	if err := app.TrashFile(got[0].Path, trash.NewFreedesktop(trashDir)); err != nil {
		t.Fatal(err)
	}
	after, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) {
		t.Fatalf("library entries = %d, want %d", len(after), len(before))
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("stat = %v, want gone", err)
	}
	again := scan(t, root, "", nil)
	for _, file := range app.LargestFiles(root, again.Files, again.Session.Exact, again.Session.Similar, nil) {
		if file.Path == path {
			t.Fatal("trashed file is still listed")
		}
	}
}

func filePaths(files []domain.FileRef) []string {
	paths := make([]string, len(files))
	for i, file := range files {
		paths[i] = file.Path
	}
	return paths
}
