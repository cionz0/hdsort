package app_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cionz0/hdsort/internal/domain"
)

func TestAcceptance_BrokenSymlinkIsReported(t *testing.T) {
	root := t.TempDir()
	link := filepath.Join(root, "missing-link")
	if err := os.Symlink("missing.txt", link); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	result := scan(t, root, "", nil)
	if _, ok := findFile(result.Files, link); ok {
		t.Fatal("broken symlink is in the file list")
	}
	assertSkipped(t, result.Session.Skipped, link, domain.SkipBrokenSymlink, "missing.txt")
}

func TestAcceptance_ExistingSymlinkStaysASymlink(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "real.txt")
	link := filepath.Join(root, "link.txt")
	writeFile(t, real, []byte("hello"))
	if err := os.Symlink("real.txt", link); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	result := scan(t, root, "", nil)
	if mustFile(t, result.Files, real).ContentID == "" {
		t.Fatal("real file has no content ID")
	}
	if _, ok := findFile(result.Files, link); ok {
		t.Fatal("symlink is in the file list")
	}
	assertSkipped(t, result.Session.Skipped, link, domain.SkipSymlink, "real.txt")
}

func assertSkipped(t *testing.T, skipped []domain.Skipped, path string, reason domain.SkipReason, target string) {
	t.Helper()
	for _, item := range skipped {
		if item.Path != path {
			continue
		}
		if item.Reason != reason {
			t.Fatalf("reason = %q, want %s", item.Reason, reason)
		}
		if item.Target != target {
			t.Fatalf("target = %q, want %q", item.Target, target)
		}
		return
	}
	t.Fatalf("skipped = %+v, want %s as %s to %s", skipped, path, reason, target)
}
