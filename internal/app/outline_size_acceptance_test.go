package app_test

import (
	"path/filepath"
	"testing"

	"github.com/cionz0/hdsort/internal/app"
)

func TestAcceptance_OutlineSumsFolderSize(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	writeFile(t, filepath.Join(root, "a.txt"), []byte("0123456789"))
	writeFile(t, filepath.Join(sub, "b.txt"), []byte("01234"))
	writeFile(t, filepath.Join(root, ".DS_Store"), []byte("0123456"))
	writeFile(t, filepath.Join(sub, ".DS_Store"), []byte("0"))

	result := scan(t, root, "", nil)
	for _, file := range result.Files {
		if filepath.Base(file.Path) == ".DS_Store" {
			t.Fatalf(".DS_Store is in the file list: %s", file.Path)
		}
	}
	nodes := app.Outline(root, nil, result.Files, app.FolderTotals(root), []string{root, sub})
	rootNode := directoryNode(t, nodes, root)
	if rootNode.Kept != 15 || rootNode.Total != 23 {
		t.Fatalf("root kept/total = %d/%d, want 15/23", rootNode.Kept, rootNode.Total)
	}
	if got := app.FolderSizeLabel(rootNode.Kept, rootNode.Total); got != "15 B/23 B" {
		t.Fatalf("root label = %q, want 15 B/23 B", got)
	}
	subNode := directoryNode(t, nodes, sub)
	if subNode.Kept != 5 || subNode.Total != 6 {
		t.Fatalf("sub kept/total = %d/%d, want 5/6", subNode.Kept, subNode.Total)
	}
	if got := app.FolderSizeLabel(subNode.Kept, subNode.Total); got != "5 B/6 B" {
		t.Fatalf("sub label = %q, want 5 B/6 B", got)
	}
}

func TestAcceptance_FolderSizeLabelUsesHumanUnits(t *testing.T) {
	got := app.FolderSizeLabel(1_572_864, 2_097_152)
	if got != "1.5 MB/2.0 MB" {
		t.Fatalf("label = %q, want 1.5 MB/2.0 MB", got)
	}
}

func directoryNode(t *testing.T, nodes []app.OutlineNode, path string) app.OutlineNode {
	t.Helper()
	for _, node := range nodes {
		if node.Directory && node.Path == path {
			return node
		}
	}
	t.Fatalf("missing directory %s", path)
	return app.OutlineNode{}
}
