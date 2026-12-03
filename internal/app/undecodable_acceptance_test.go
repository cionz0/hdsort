package app_test

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/cionz0/hdsort/internal/adapters/filesystem"
	"github.com/cionz0/hdsort/internal/adapters/trash"
	"github.com/cionz0/hdsort/internal/app"
	"github.com/cionz0/hdsort/internal/domain"
)

func TestAcceptance_UndecodableImageIsReported(t *testing.T) {
	root := t.TempDir()
	broken := filepath.Join(root, "broken.jpg")
	photo := filepath.Join(root, "Photo.JPEG")
	gif := filepath.Join(root, "sub", "bad.gif")
	ok := filepath.Join(root, "ok.png")
	keep := filepath.Join(root, "keep.txt")
	kept := filepath.Join(root, "originals", "broken.jpg")
	writeFile(t, broken, []byte("not a jpeg"))
	writeFile(t, photo, []byte("not a jpeg"))
	writeFile(t, gif, []byte("not a gif"))
	writePNG(t, ok, image.NewNRGBA(image.Rect(0, 0, 1, 1)))
	writeFile(t, keep, []byte("keep"))
	writeFile(t, kept, []byte("not a jpeg"))
	result := scan(t, root, "", nil)
	got, err := app.UndecodableImages(root, result.Files, []string{filepath.Join(root, "originals")}, filesystem.NewOpener())
	if err != nil {
		t.Fatal(err)
	}
	want := []string{photo, broken, gif}
	if !sameNames(filePaths(got), want) {
		t.Fatalf("undecodable images = %v", filePaths(got))
	}
}

func TestAcceptance_BrokenImageMarkWaitsForApply(t *testing.T) {
	root, trashDir := scanAndTrash(t)
	broken := filepath.Join(root, "broken.jpg")
	writeFile(t, broken, []byte("not a jpeg"))
	result := scan(t, root, "", nil)
	var file domain.FileRef
	for _, item := range result.Files {
		if item.Path == broken {
			file = item
		}
	}
	if file.Path == "" || file.ContentID == "" {
		t.Fatalf("scanned broken.jpg = %+v", file)
	}
	listed, err := app.UndecodableImages(root, result.Files, nil, filesystem.NewOpener())
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].Path != broken {
		t.Fatalf("undecodable images = %v", filePaths(listed))
	}
	session, err := app.MarkSpaceFile(result.Session, broken)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(broken); err != nil {
		t.Fatal(err)
	}
	store := openStore(t)
	port := trash.NewFreedesktop(trashDir)
	disk := filesystem.NewOpener()
	cleared, err := app.UnmarkSpaceFile(session, broken)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Apply(cleared, result.Files, store, port, disk); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(broken); err != nil {
		t.Fatalf("cleared file: %v", err)
	}
	session, err = app.MarkSpaceFile(domain.NewSession(root), broken)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Apply(session, []domain.FileRef{file}, store, port, disk); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(broken); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("broken.jpg = %v", err)
	}
}
