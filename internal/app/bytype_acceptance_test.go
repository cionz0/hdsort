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

func TestAcceptance_ByTypeProposesImagesFolder(t *testing.T) {
	root := t.TempDir()
	photo := filepath.Join(root, "trip", "photo.JPG")
	already := filepath.Join(root, "Images", "already.png")
	notes := filepath.Join(root, "trip", "notes.xyz")
	writeFile(t, photo, []byte("photo"))
	writeFile(t, already, []byte("png"))
	writeFile(t, notes, []byte("notes"))
	result := scan(t, root, "", nil)
	moves, err := app.ArrangeByType(root, root, result.Files, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(moves) != 1 {
		t.Fatalf("moves = %+v", moves)
	}
	got := moves[0]
	want := filepath.Join(root, "Images", "photo.JPG")
	if got.From != photo || got.Destination != want || got.Confirmed {
		t.Fatalf("move = %+v", got)
	}
}

func TestAcceptance_ByTypeSkipsOriginalsAndCollisions(t *testing.T) {
	root := t.TempDir()
	originals := filepath.Join(root, "originals")
	first := filepath.Join(root, "a", "photo.jpg")
	second := filepath.Join(root, "b", "photo.jpg")
	clip := filepath.Join(root, "c", "clip.png")
	kept := filepath.Join(originals, "keep.jpg")
	writeFile(t, first, []byte("a"))
	writeFile(t, second, []byte("b"))
	writeFile(t, clip, []byte("c"))
	writeFile(t, filepath.Join(root, "Images", "clip.png"), []byte("there"))
	writeFile(t, kept, []byte("kept"))
	result := scan(t, root, "", nil)
	moves, err := app.ArrangeByType(root, root, result.Files, []string{originals})
	if err != nil {
		t.Fatal(err)
	}
	if len(moves) != 1 || moves[0].From != first || moves[0].Destination != filepath.Join(root, "Images", "photo.jpg") {
		t.Fatalf("moves = %+v", moves)
	}
}

func byTypeUnconfirmedMove(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	photo := filepath.Join(root, "trip", "photo.JPG")
	song := filepath.Join(root, "trip", "song.mp3")
	writeFile(t, photo, []byte("photo"))
	writeFile(t, song, []byte("song"))
	result := scan(t, root, "", nil)
	moves, err := app.ArrangeByType(root, filepath.Join(root, "trip"), result.Files, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(moves) != 2 {
		t.Fatalf("moves = %+v", moves)
	}
	session := result.Session
	session.Moves = moves
	store := openStore(t)
	disk := filesystem.NewOpener()
	if _, err := app.Apply(session, result.Files, store, trash.NewFreedesktop(t.TempDir()), disk); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(photo); err != nil {
		t.Fatalf("unconfirmed photo: %v", err)
	}
	next := domain.NewSession(root)
	next.Moves = moves
	next, err = domain.ConfirmMove(next, photo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Apply(next, result.Files, store, trash.NewFreedesktop(t.TempDir()), disk); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(photo); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("photo stayed (%v)", err)
	}
	if _, err := os.Stat(filepath.Join(root, "Images", "photo.JPG")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(song); err != nil {
		t.Fatalf("unconfirmed song: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "Videos", "song.mp3")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unconfirmed song was moved (%v)", err)
	}
}
