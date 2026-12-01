package app_test

import (
	"os"
	"testing"

	"github.com/cionz0/hdsort/internal/adapters/filesystem"
	"github.com/cionz0/hdsort/internal/adapters/hash"
	"github.com/cionz0/hdsort/internal/adapters/similar"
	"github.com/cionz0/hdsort/internal/adapters/trash"
	"github.com/cionz0/hdsort/internal/app"
	"github.com/cionz0/hdsort/internal/domain"
)

func TestAcceptance_ScanAfterApplyDropsTrashedCopies(t *testing.T) {
	root, trashDir := scanAndTrash(t)
	keeper, duplicate, files := duplicatePair(t, root)
	session := recommend(t, root, files, keeper, duplicate)
	store := openStore(t)

	got, err := app.Apply(session, files, store, trash.NewFreedesktop(trashDir), filesystem.NewOpener())
	if err != nil {
		t.Fatal(err)
	}
	if got.Status() != domain.StatusApplied {
		t.Fatalf("status = %s", got.Status())
	}
	if _, err := os.Stat(keeper); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(duplicate); !os.IsNotExist(err) {
		t.Fatalf("duplicate still present: %v", err)
	}

	result, err := app.Scan(root, "", filesystem.NewWalker(nil), filesystem.NewOpener(), hash.New(), similar.New(), true, nil)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	var board app.FolderBoard
	board.UseReview(app.Review(result.Session, entries))
	if board.Contains(duplicate) != 0 {
		t.Fatalf("review still lists %s", duplicate)
	}
}

func TestAcceptance_FailedApplyDoesNotReplaceTheReview(t *testing.T) {
	root := t.TempDir()
	keeper, duplicate, files := duplicatePair(t, root)
	session := recommend(t, root, files, keeper, duplicate)
	before := reviewPaths(app.Review(session, nil))

	got, err := app.Apply(session, files, openStore(t), &failTrash{}, filesystem.NewOpener())
	if err == nil {
		t.Fatal("Apply succeeded")
	}
	if got.Status() != domain.StatusOpen {
		t.Fatalf("status = %s", got.Status())
	}
	if _, err := os.Stat(duplicate); err != nil {
		t.Fatal(err)
	}
	after := reviewPaths(app.Review(got, nil))
	if len(after) != len(before) {
		t.Fatalf("rows = %d, want %d", len(after), len(before))
	}
	for i := range before {
		if after[i] != before[i] {
			t.Fatalf("row %d = %q, want %q", i, after[i], before[i])
		}
	}
}

func reviewPaths(model app.ReviewModel) []string {
	var paths []string
	for _, group := range model.Exact {
		for _, member := range group.Members {
			paths = append(paths, member.Path)
		}
	}
	for _, group := range model.Similar {
		for _, member := range group.Members {
			paths = append(paths, member.Path)
		}
	}
	return paths
}
