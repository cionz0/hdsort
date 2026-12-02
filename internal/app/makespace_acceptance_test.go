package app_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cionz0/hdsort/internal/adapters/filesystem"
	"github.com/cionz0/hdsort/internal/adapters/trash"
	"github.com/cionz0/hdsort/internal/app"
	"github.com/cionz0/hdsort/internal/domain"
)

func TestAcceptance_ReferenceDatePrefersOpenedThenModifiedThenCreated(t *testing.T) {
	root := t.TempDir()
	opened := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	modified := time.Date(2024, 6, 7, 8, 9, 10, 0, time.UTC)
	created := time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC)
	files := []domain.FileRef{
		{Path: filepath.Join(root, "opened.bin"), Size: 10, Readable: true, Opened: opened, ModTime: modified, Created: created},
		{Path: filepath.Join(root, "modified.bin"), Size: 10, Readable: true, ModTime: modified, Created: created},
		{Path: filepath.Join(root, "created.bin"), Size: 10, Readable: true, Created: created},
		{Path: filepath.Join(root, "undated.bin"), Size: 10, Readable: true},
	}
	got := app.MakeSpace(root, files, nil, nil, nil, app.SpaceList{K: 20, Now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	byName := map[string]app.SpaceFile{}
	for _, row := range got {
		byName[filepath.Base(row.File.Path)] = row
	}
	if row := byName["opened.bin"]; row.Kind != app.ReferenceOpened || !row.Instant.Equal(opened) {
		t.Fatalf("opened = %s %s", row.Kind, row.Instant)
	}
	if row := byName["modified.bin"]; row.Kind != app.ReferenceModified || !row.Instant.Equal(modified) {
		t.Fatalf("modified = %s %s", row.Kind, row.Instant)
	}
	if row := byName["created.bin"]; row.Kind != app.ReferenceCreated || !row.Instant.Equal(created) {
		t.Fatalf("created = %s %s", row.Kind, row.Instant)
	}
	if row := byName["undated.bin"]; row.Kind != app.ReferenceUnknown || !row.Instant.IsZero() {
		t.Fatalf("undated = %s %s", row.Kind, row.Instant)
	}
}

func TestAcceptance_MakeSpaceDefaultOrdersOldestThenLargest(t *testing.T) {
	root := t.TempDir()
	old := time.Date(2009, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	files := []domain.FileRef{
		{Path: filepath.Join(root, "new-large.bin"), Size: 1000, Readable: true, ModTime: newer},
		{Path: filepath.Join(root, "old-small.bin"), Size: 1, Readable: true, ModTime: old},
		{Path: filepath.Join(root, "same-small.bin"), Size: 2, Readable: true, ModTime: old},
		{Path: filepath.Join(root, "same-large.bin"), Size: 9, Readable: true, ModTime: old},
	}
	got := app.MakeSpace(root, files, nil, nil, nil, app.SpaceList{K: 20, Order: app.OrderDefault, Now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	want := []string{"same-large.bin", "same-small.bin", "old-small.bin", "new-large.bin"}
	if names := spaceNames(got); !sameNames(names, want) {
		t.Fatalf("order = %v, want %v", names, want)
	}
}

func TestAcceptance_MakeSpaceCleanupBreaksTiesByPath(t *testing.T) {
	root := t.TempDir()
	when := time.Date(2015, 5, 5, 0, 0, 0, 0, time.UTC)
	files := []domain.FileRef{
		{Path: filepath.Join(root, "b.bin"), Size: 50, Readable: true, ModTime: when},
		{Path: filepath.Join(root, "a.bin"), Size: 1, Readable: true, ModTime: when},
	}
	got := app.MakeSpace(root, files, nil, nil, nil, app.SpaceList{K: 20, Order: app.OrderCleanup, Now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	want := []string{"a.bin", "b.bin"}
	if names := spaceNames(got); !sameNames(names, want) {
		t.Fatalf("order = %v, want %v", names, want)
	}
}

func TestAcceptance_MakeSpaceSpaceOrdersBySize(t *testing.T) {
	root := t.TempDir()
	old := time.Date(2009, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	files := []domain.FileRef{
		{Path: filepath.Join(root, "old-small.bin"), Size: 1, Readable: true, ModTime: old},
		{Path: filepath.Join(root, "new-large.bin"), Size: 1000, Readable: true, ModTime: newer},
	}
	got := app.MakeSpace(root, files, nil, nil, nil, app.SpaceList{K: 20, Order: app.OrderSpace, Now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	want := []string{"new-large.bin", "old-small.bin"}
	if names := spaceNames(got); !sameNames(names, want) {
		t.Fatalf("order = %v, want %v", names, want)
	}
}

func TestAcceptance_MakeSpaceAgeFilterKeepsUndatedFiles(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	files := []domain.FileRef{
		{Path: filepath.Join(root, "small.bin"), Size: 5, Readable: true, ModTime: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Path: filepath.Join(root, "recent.bin"), Size: 40, Readable: true, ModTime: now.Add(-time.Hour)},
		{Path: filepath.Join(root, "old.bin"), Size: 30, Readable: true, ModTime: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Path: filepath.Join(root, "undated.bin"), Size: 50, Readable: true},
	}
	got := app.MakeSpace(root, files, nil, nil, nil, app.SpaceList{
		K:       20,
		MinSize: 10,
		MinAge:  24 * time.Hour,
		Now:     now,
	})
	names := spaceNames(got)
	want := []string{"old.bin", "undated.bin"}
	if !sameNames(names, want) {
		t.Fatalf("listed = %v, want %v", names, want)
	}
}

func TestAcceptance_MakeSpaceFillsToKFromUndated(t *testing.T) {
	root := t.TempDir()
	old := time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	files := []domain.FileRef{
		{Path: filepath.Join(root, "dated.bin"), Size: 3, Readable: true, ModTime: old},
		{Path: filepath.Join(root, "plain.bin"), Size: 4, Readable: true},
		{Path: filepath.Join(root, "bigger.bin"), Size: 8, Readable: true},
	}
	got := app.MakeSpace(root, files, nil, nil, nil, app.SpaceList{K: 2, Now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	if names := spaceNames(got); !sameNames(names, []string{"dated.bin", "bigger.bin"}) {
		t.Fatalf("filled = %v", names)
	}
	dated := []domain.FileRef{
		{Path: filepath.Join(root, "older.bin"), Size: 1, Readable: true, ModTime: old},
		{Path: filepath.Join(root, "later.bin"), Size: 9, Readable: true, ModTime: newer},
	}
	got = app.MakeSpace(root, dated, nil, nil, nil, app.SpaceList{K: 1, Now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	if names := spaceNames(got); !sameNames(names, []string{"older.bin"}) {
		t.Fatalf("capped = %v", names)
	}
}

func TestAcceptance_MakeSpaceMarkWaitsForApply(t *testing.T) {
	root, trashDir := scanAndTrash(t)
	marked := filepath.Join(root, "marked.bin")
	sibling := filepath.Join(root, "sibling.bin")
	writeFile(t, marked, []byte("marked"))
	writeFile(t, sibling, []byte("sibling"))
	files := []domain.FileRef{
		{Path: marked, Size: 6, Readable: true, ContentID: "marked-id", ModTime: time.Date(2011, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Path: sibling, Size: 7, Readable: true, ContentID: "sibling-id", ModTime: time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC)},
	}
	session, err := app.MarkSpaceFile(domain.NewSession(root), marked)
	if err != nil {
		t.Fatal(err)
	}
	if len(session.Decisions) != 1 || session.Decisions[0].Choice != domain.ChoiceDelete || session.Decisions[0].Path != marked {
		t.Fatalf("decision = %+v", session.Decisions)
	}
	if _, err := os.Stat(marked); err != nil {
		t.Fatal(err)
	}
	store := openStore(t)
	port := trash.NewFreedesktop(trashDir)
	disk := filesystem.NewOpener()
	report, err := app.DryRun(session, files, store, port, disk)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Trash) != 1 || report.Trash[0] != marked {
		t.Fatalf("dry run trash = %v", report.Trash)
	}
	if _, err := os.Stat(marked); err != nil {
		t.Fatal(err)
	}

	cleared, err := app.UnmarkSpaceFile(session, marked)
	if err != nil {
		t.Fatal(err)
	}
	if len(cleared.Decisions) != 0 {
		t.Fatalf("decisions after clear = %+v", cleared.Decisions)
	}
	if _, err := app.Apply(cleared, files, store, port, disk); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marked); err != nil {
		t.Fatalf("cleared file: %v", err)
	}

	session, err = app.MarkSpaceFile(domain.NewSession(root), marked)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Apply(session, files, store, port, disk); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marked); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("marked file = %v", err)
	}
	if _, err := os.Stat(sibling); err != nil {
		t.Fatal(err)
	}
	entries, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.ContentID == "marked-id" || entry.Path == marked {
			t.Fatalf("library kept the removed file: %+v", entry)
		}
	}
}

func TestAcceptance_AccessTimeIsNotLastOpened(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	writeFile(t, path, []byte("hello"))
	past := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(path, past, past); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(path); err != nil {
		t.Fatal(err)
	}
	entries, err := filesystem.NewWalker(nil).Walk(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("walked = %d", len(entries))
	}
	if !entries[0].Opened.IsZero() {
		t.Fatalf("opened = %s", entries[0].Opened)
	}
	if entries[0].ModTime.IsZero() {
		t.Fatal("modification time is absent")
	}
}

func spaceNames(rows []app.SpaceFile) []string {
	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = filepath.Base(row.File.Path)
	}
	return names
}

func sameNames(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
