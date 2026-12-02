package app_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cionz0/hdsort/internal/adapters/filesystem"
	"github.com/cionz0/hdsort/internal/adapters/trash"
	"github.com/cionz0/hdsort/internal/app"
	"github.com/cionz0/hdsort/internal/domain"
)

func TestAcceptance_OriginalsFolderIsNotTrashed(t *testing.T) {
	root, trashDir := scanAndTrash(t)
	inside, outside := originalsPair(t, root)
	result := scan(t, root, "", nil)
	session, err := app.KeepForThisScan(result.Session, filepath.Join(root, "originals"))
	if err != nil {
		t.Fatal(err)
	}
	session = rankOriginals(t, session, result.Files, openStore(t))
	rec := mustOriginalsRecommendation(t, session)
	if len(rec.Trash) != 1 || rec.Trash[0] != outside {
		t.Fatalf("trash = %v, want %s", rec.Trash, outside)
	}
	if rec.Keeper != inside {
		t.Fatalf("keeper = %s, want %s", rec.Keeper, inside)
	}
	store := openStore(t)
	if _, err := app.Apply(session, result.Files, store, trash.NewFreedesktop(trashDir), filesystem.NewOpener()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(outside); !os.IsNotExist(err) {
		t.Fatalf("outside copy stat = %v, want gone", err)
	}
	if _, err := os.Stat(inside); err != nil {
		t.Fatalf("inside copy: %v", err)
	}
}

func TestAcceptance_RememberedOriginalsSurviveANewScan(t *testing.T) {
	root, _ := scanAndTrash(t)
	inside, outside := originalsPair(t, root)
	store := openStore(t)
	if err := store.RememberOriginal(filepath.Join(root, "originals")); err != nil {
		t.Fatal(err)
	}
	first := scan(t, root, "", nil)
	_ = first
	second := scan(t, root, "", nil)
	session := rankOriginals(t, second.Session, second.Files, store)
	rec := mustOriginalsRecommendation(t, session)
	if len(rec.Trash) != 1 || rec.Trash[0] != outside {
		t.Fatalf("trash = %v, want %s", rec.Trash, outside)
	}
	if rec.Keeper != inside {
		t.Fatalf("keeper = %s, want %s", rec.Keeper, inside)
	}
}

func TestAcceptance_ScanOnlyOriginalsReset(t *testing.T) {
	root, _ := scanAndTrash(t)
	originalsPair(t, root)
	store := openStore(t)
	first := scan(t, root, "", nil)
	marked, err := app.KeepForThisScan(first.Session, filepath.Join(root, "originals"))
	if err != nil {
		t.Fatal(err)
	}
	if len(marked.Originals) != 1 {
		t.Fatalf("scan mark = %v", marked.Originals)
	}
	second := scan(t, root, "", nil)
	if len(second.Session.Originals) != 0 {
		t.Fatalf("new scan kept %v", second.Session.Originals)
	}
	plain, err := app.Match(second.Files, store)
	if err != nil {
		t.Fatal(err)
	}
	got := rankOriginals(t, second.Session, second.Files, store)
	if trashOf(t, got) != trashOfGroups(t, plain) {
		t.Fatalf("after a new scan trash = %v, want the unmarked %v", trashOf(t, got), trashOfGroups(t, plain))
	}
}

func TestAcceptance_TrashFolderRefusesOriginals(t *testing.T) {
	root, trashDir := scanAndTrash(t)
	originals := filepath.Join(root, "originals")
	nested := filepath.Join(originals, "nested")
	writeFile(t, filepath.Join(nested, "keep.txt"), []byte("keep"))
	session, err := app.KeepForThisScan(domain.NewSession(root), originals)
	if err != nil {
		t.Fatal(err)
	}
	mover := trash.NewFreedesktop(trashDir)
	for _, folder := range []string{originals, root, nested} {
		if _, err := app.TrashFolder(session, folder, mover); err == nil {
			t.Fatalf("TrashFolder(%s) succeeded", folder)
		}
	}
	if _, err := os.Stat(filepath.Join(nested, "keep.txt")); err != nil {
		t.Fatalf("tree was moved: %v", err)
	}
}

func originalsPair(t *testing.T, root string) (inside, outside string) {
	t.Helper()
	inside = filepath.Join(root, "originals", "keep.jpg")
	outside = filepath.Join(root, "copy.jpg")
	writeFile(t, inside, []byte("photo"))
	writeFile(t, outside, []byte("photo"))
	older := time.Now().Add(-time.Hour)
	if err := os.Chtimes(outside, older, older); err != nil {
		t.Fatal(err)
	}
	return inside, outside
}

func rankOriginals(t *testing.T, session domain.Session, files []domain.FileRef, store interface {
	app.LibraryRepository
}) domain.Session {
	t.Helper()
	groups, err := app.Match(files, store)
	if err != nil {
		t.Fatal(err)
	}
	remembered, err := store.Originals()
	if err != nil {
		t.Fatal(err)
	}
	groups, err = app.ProtectOriginals(groups, append(remembered, session.Originals...))
	if err != nil {
		t.Fatal(err)
	}
	session.Exact = groups
	return session
}

func mustOriginalsRecommendation(t *testing.T, session domain.Session) domain.Recommendation {
	t.Helper()
	if len(session.Exact) != 1 {
		t.Fatalf("groups = %d, want 1", len(session.Exact))
	}
	rec, ok := session.Exact[0].Recommendation()
	if !ok {
		t.Fatal("no delete suggestion")
	}
	return rec
}

func trashOf(t *testing.T, session domain.Session) string {
	t.Helper()
	rec := mustOriginalsRecommendation(t, session)
	if len(rec.Trash) != 1 {
		t.Fatalf("trash = %v", rec.Trash)
	}
	return rec.Trash[0]
}

func trashOfGroups(t *testing.T, groups []domain.ExactGroup) string {
	t.Helper()
	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	rec, ok := groups[0].Recommendation()
	if !ok {
		t.Fatal("unmarked scan has no recommendation")
	}
	if len(rec.Trash) != 1 {
		t.Fatalf("unmarked trash = %v", rec.Trash)
	}
	return rec.Trash[0]
}
