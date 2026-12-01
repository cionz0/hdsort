package app_test

import (
	"path/filepath"
	"testing"

	"github.com/cionz0/hdsort/internal/app"
)

func TestAcceptance_SystemMetadataIsNotHashed(t *testing.T) {
	root := t.TempDir()
	photos := []string{
		filepath.Join(root, "photo.jpg"),
		filepath.Join(root, "copies", "photo.jpg"),
	}
	for _, path := range photos {
		writeFile(t, path, []byte("same-photo"))
	}
	metadata := []string{
		filepath.Join(root, ".DS_Store"),
		filepath.Join(root, "thumbs.db"),
		filepath.Join(root, "desktop.ini"),
		filepath.Join(root, "._photo.jpg"),
	}
	for _, path := range metadata {
		writeFile(t, path, []byte("metadata"))
	}

	result := scan(t, root, "", nil)
	if len(result.Session.Exact) != 1 {
		t.Fatalf("groups = %d, want 1", len(result.Session.Exact))
	}
	got := map[string]bool{}
	for _, member := range result.Session.Exact[0].Members() {
		got[member.Path] = true
	}
	if len(got) != 2 {
		t.Fatalf("members = %d, want 2", len(got))
	}
	for _, path := range photos {
		if !got[path] {
			t.Fatalf("missing photo %s", path)
		}
	}
	for _, path := range metadata {
		if seen(result, path) {
			t.Fatalf("metadata path %s is in the scan", path)
		}
	}
}

func TestAcceptance_SystemMetadataDirectoriesAreNotEntered(t *testing.T) {
	root := t.TempDir()
	absent := []string{
		filepath.Join(root, "__MACOSX", "photo.jpg"),
		filepath.Join(root, ".Trash-1000", "files", "photo.jpg"),
	}
	present := filepath.Join(root, ".Trash-notes", "photo.jpg")
	for _, path := range absent {
		writeFile(t, path, []byte("inside"))
	}
	writeFile(t, present, []byte("keep"))

	result := scan(t, root, "", nil)
	for _, path := range absent {
		if seen(result, path) {
			t.Fatalf("entered %s", path)
		}
	}
	if _, ok := findFile(result.Files, present); !ok {
		t.Fatal(".Trash-notes was not hashed")
	}
}

func TestAcceptance_OtherHiddenFilesAreStillHashed(t *testing.T) {
	root := t.TempDir()
	copies := []string{
		filepath.Join(root, ".env"),
		filepath.Join(root, "sub", ".env"),
	}
	for _, path := range copies {
		writeFile(t, path, []byte("secret"))
	}

	result := scan(t, root, "", nil)
	for _, path := range copies {
		if mustFile(t, result.Files, path).ContentID == "" {
			t.Fatalf("%s has no content ID", path)
		}
	}
	if len(result.Session.Exact) != 1 {
		t.Fatalf("groups = %d, want 1", len(result.Session.Exact))
	}
	got := map[string]bool{}
	for _, member := range result.Session.Exact[0].Members() {
		got[member.Path] = true
	}
	for _, path := range copies {
		if !got[path] {
			t.Fatalf("missing member %s", path)
		}
	}
}

func seen(result app.Result, path string) bool {
	if _, ok := findFile(result.Files, path); ok {
		return true
	}
	for _, group := range result.Session.Exact {
		for _, member := range group.Members() {
			if member.Path == path {
				return true
			}
		}
	}
	for _, group := range result.Session.Similar {
		for _, member := range group.Members() {
			if member.Path == path {
				return true
			}
		}
	}
	for _, skipped := range result.Session.Skipped {
		if skipped.Path == path {
			return true
		}
	}
	return false
}
