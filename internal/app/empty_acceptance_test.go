package app_test

import (
	"path/filepath"
	"testing"
)

func TestAcceptance_EmptyFilesAreNotAnExactGroup(t *testing.T) {
	root := t.TempDir()
	photos := []string{
		filepath.Join(root, "photo.jpg"),
		filepath.Join(root, "copies", "photo.jpg"),
	}
	empty := []string{
		filepath.Join(root, "empty-a"),
		filepath.Join(root, "nested", "empty-b"),
	}
	for _, path := range photos {
		writeFile(t, path, []byte("same-photo"))
	}
	for _, path := range empty {
		writeFile(t, path, nil)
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
	for _, path := range empty {
		ref := mustFile(t, result.Files, path)
		if ref.ContentID == "" {
			t.Fatalf("%s has no content ID", path)
		}
		if ref.ContentID != emptyBLAKE3 {
			t.Fatalf("%s content ID = %s, want %s", path, ref.ContentID, emptyBLAKE3)
		}
		if got[path] {
			t.Fatalf("empty file %s is in the exact group", path)
		}
	}
	for _, group := range result.Session.Similar {
		for _, member := range group.Members() {
			for _, path := range empty {
				if member.Path == path {
					t.Fatalf("empty file %s is in a similar group", path)
				}
			}
		}
	}
}
