package app_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cionz0/hdsort/internal/adapters/filesystem"
	"github.com/cionz0/hdsort/internal/adapters/trash"
	"github.com/cionz0/hdsort/internal/app"
	"github.com/cionz0/hdsort/internal/domain"
)

func TestAcceptance_ShownDeleteIsADecisionOnApply(t *testing.T) {
	root, trashDir := scanAndTrash(t)
	keeper, first, second, files := suggestedTrio(t, root)
	session := suggest(t, root, files, keeper, first, second)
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
	for _, path := range []string{first, second} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("%s still present: %v", path, err)
		}
	}
}

func TestAcceptance_ShownKeepStaysOutOfTrash(t *testing.T) {
	root, trashDir := scanAndTrash(t)
	keeper, first, second, files := suggestedTrio(t, root)
	session := suggest(t, root, files, keeper, first, second)

	got, err := app.Apply(session, files, openStore(t), trash.NewFreedesktop(trashDir), filesystem.NewOpener())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(keeper); err != nil {
		t.Fatalf("keeper trashed: %v", err)
	}
	if decisionFor(got, keeper) != domain.ChoiceKeep {
		t.Fatalf("keeper choice = %q", decisionFor(got, keeper))
	}
}

func TestAcceptance_ClearRadiosStayUndecided(t *testing.T) {
	root, trashDir := scanAndTrash(t)
	first := filepath.Join(root, "a.jpg")
	second := filepath.Join(root, "b.jpg")
	writeFile(t, first, []byte("photo"))
	writeFile(t, second, []byte("photo"))
	files := []domain.FileRef{refOf(t, first), refOf(t, second)}
	group, err := domain.NewExactGroup(files)
	if err != nil {
		t.Fatal(err)
	}
	session := domain.NewSession(root)
	session.Exact = []domain.ExactGroup{group}

	got, err := app.Apply(session, files, openStore(t), trash.NewFreedesktop(trashDir), filesystem.NewOpener())
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Decisions) != 0 {
		t.Fatalf("decisions = %+v", got.Decisions)
	}
	for _, path := range []string{first, second} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAcceptance_RecordedChoiceBeatsTheShownSuggestion(t *testing.T) {
	root, trashDir := scanAndTrash(t)
	keeper, first, second, files := suggestedTrio(t, root)
	session := suggest(t, root, files, keeper, first, second)
	session = decide(t, session, first, domain.ChoiceKeep)

	got, err := app.Apply(session, files, openStore(t), trash.NewFreedesktop(trashDir), filesystem.NewOpener())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(first); err != nil {
		t.Fatalf("recorded keep was trashed: %v", err)
	}
	if _, err := os.Stat(second); !os.IsNotExist(err) {
		t.Fatalf("other suggested delete still present: %v", err)
	}
	if decisionFor(got, first) != domain.ChoiceKeep {
		t.Fatalf("choice = %q", decisionFor(got, first))
	}
}

func suggestedTrio(t *testing.T, root string) (keeper, first, second string, files []domain.FileRef) {
	t.Helper()
	keeper = filepath.Join(root, "a.jpg")
	first = filepath.Join(root, "a (1).jpg")
	second = filepath.Join(root, "a (2).jpg")
	body := []byte("photo")
	writeFile(t, keeper, body)
	writeFile(t, first, body)
	writeFile(t, second, body)
	files = []domain.FileRef{refOf(t, keeper), refOf(t, first), refOf(t, second)}
	return keeper, first, second, files
}

func suggest(t *testing.T, root string, files []domain.FileRef, keeper, first, second string) domain.Session {
	t.Helper()
	group, err := domain.NewExactGroup(files)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := domain.NewRecommendation(keeper, []string{first, second}, domain.ReasonPlainName)
	if err != nil {
		t.Fatal(err)
	}
	group, err = group.WithRecommendation(rec)
	if err != nil {
		t.Fatal(err)
	}
	session := domain.NewSession(root)
	session.Exact = []domain.ExactGroup{group}
	return session
}
