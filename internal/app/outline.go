package app

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cionz0/hdsort/internal/domain"
)

// OutlineNode is one visible line in the folder outline. A directory uses
// Path as its cleaned absolute path. A set uses RowKey to find its row.
type OutlineNode struct {
	Path      string
	Name      string
	Depth     int
	Directory bool
	RowKey    string
	Kept      int64
	Total     int64
}

// FolderSizeLabel is the human-readable kept/total size drawn beside a directory.
func FolderSizeLabel(kept, total int64) string {
	return FormatSize(kept) + "/" + FormatSize(total)
}

// DirectoryName is the label the outline draws for a folder. Inside the
// scan root that is the folder's own name. Outside it, the name is the
// cleaned absolute path.
func DirectoryName(root, folder string) string {
	root = filepath.Clean(root)
	folder = filepath.Clean(folder)
	if folder == root || domain.PathInside(root, folder) {
		return filepath.Base(folder)
	}
	return folder
}

// FolderTrashLabel is the accent button for the selected directory.
func FolderTrashLabel(name string) string {
	return "Trash " + name + " and its contents"
}

type outlineDir struct {
	path     string
	name     string
	children []*outlineDir
	sets     []FolderRow
}

// Outline returns the visible nodes. expanded holds the cleaned absolute
// paths of directories the owner has opened. A missing path is collapsed.
// The scan root is always the first place a set inside it can hang from.
// A directory that contains a kept file is included even when it has no set.
// totals maps a directory to the size of every regular file on disk under it.
// A symlink is absent from both sums.
func Outline(root string, rows []FolderRow, files []domain.FileRef, totals map[string]int64, expanded []string) []OutlineNode {
	root = filepath.Clean(root)
	open := map[string]bool{}
	for _, path := range expanded {
		open[filepath.Clean(path)] = true
	}
	top := &outlineDir{path: root, name: DirectoryName(root, root)}
	var outside []*outlineDir
	byOutside := map[string]*outlineDir{}
	for _, row := range rows {
		folder := filepath.Clean(row.Folder)
		if folder == root || domain.PathInside(root, folder) {
			dir := top.add(root, folder)
			dir.sets = append(dir.sets, row)
			continue
		}
		node := byOutside[folder]
		if node == nil {
			node = &outlineDir{path: folder, name: DirectoryName(root, folder)}
			byOutside[folder] = node
			outside = append(outside, node)
		}
		node.sets = append(node.sets, row)
	}
	for _, file := range files {
		if !file.Readable {
			continue
		}
		folder := filepath.Dir(filepath.Clean(file.Path))
		if folder == root || domain.PathInside(root, folder) {
			top.add(root, folder)
		}
	}
	dirs := append([]*outlineDir{top}, outside...)
	sort.Slice(dirs, func(i, j int) bool {
		if dirs[i].name != dirs[j].name {
			return dirs[i].name < dirs[j].name
		}
		return dirs[i].path < dirs[j].path
	})
	kept := keptTotals(root, files, outside)
	var nodes []OutlineNode
	for _, dir := range dirs {
		dir.walk(0, open, kept, totals, &nodes)
	}
	return nodes
}

// FolderTotals sums every regular file under each root into that directory
// and its ancestors inside the same root. System metadata is included.
// A symlink is not counted and is not followed.
func FolderTotals(roots ...string) map[string]int64 {
	totals := map[string]int64{}
	for _, root := range roots {
		root = filepath.Clean(root)
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d == nil {
				return nil
			}
			path = filepath.Clean(path)
			if d.Type()&fs.ModeSymlink != 0 {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				if _, ok := totals[path]; !ok {
					totals[path] = 0
				}
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			addAncestors(totals, root, path, info.Size())
			return nil
		})
	}
	return totals
}

func keptTotals(root string, files []domain.FileRef, outside []*outlineDir) map[string]int64 {
	kept := map[string]int64{}
	stops := []string{filepath.Clean(root)}
	for _, dir := range outside {
		stops = append(stops, dir.path)
	}
	for _, file := range files {
		if !file.Readable {
			continue
		}
		for _, stop := range stops {
			if stop != filepath.Clean(root) && domain.PathInside(root, stop) {
				continue
			}
			if domain.PathInside(stop, file.Path) {
				addAncestors(kept, stop, file.Path, file.Size)
			}
		}
	}
	return kept
}

func addAncestors(sums map[string]int64, stop, file string, size int64) {
	stop = filepath.Clean(stop)
	dir := filepath.Dir(filepath.Clean(file))
	for {
		if dir == stop || domain.PathInside(stop, dir) {
			sums[dir] += size
		}
		if dir == stop || dir == filepath.Dir(dir) {
			break
		}
		if dir != stop && !domain.PathInside(stop, dir) {
			break
		}
		dir = filepath.Dir(dir)
	}
}

func (d *outlineDir) add(root, folder string) *outlineDir {
	if folder == root {
		return d
	}
	rel, err := filepath.Rel(root, folder)
	if err != nil || rel == "." {
		return d
	}
	cur := d
	curPath := root
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		if part == "" || part == "." {
			continue
		}
		curPath = filepath.Join(curPath, part)
		next := cur.find(curPath)
		if next == nil {
			next = &outlineDir{path: curPath, name: part}
			cur.children = append(cur.children, next)
		}
		cur = next
	}
	return cur
}

func (d *outlineDir) find(path string) *outlineDir {
	for _, child := range d.children {
		if child.path == path {
			return child
		}
	}
	return nil
}

type outlineSibling struct {
	name string
	dir  *outlineDir
	row  *FolderRow
}

func (d *outlineDir) walk(depth int, open map[string]bool, kept, totals map[string]int64, nodes *[]OutlineNode) {
	*nodes = append(*nodes, OutlineNode{
		Path:      d.path,
		Name:      d.name,
		Depth:     depth,
		Directory: true,
		Kept:      kept[d.path],
		Total:     totals[d.path],
	})
	if !open[d.path] {
		return
	}
	kids := make([]outlineSibling, 0, len(d.children)+len(d.sets))
	for _, child := range d.children {
		kids = append(kids, outlineSibling{name: child.name, dir: child})
	}
	for i := range d.sets {
		kids = append(kids, outlineSibling{name: d.sets[i].Title, row: &d.sets[i]})
	}
	sort.Slice(kids, func(i, j int) bool {
		if kids[i].name != kids[j].name {
			return kids[i].name < kids[j].name
		}
		if (kids[i].dir != nil) != (kids[j].dir != nil) {
			return kids[i].dir != nil
		}
		if kids[i].row != nil && kids[j].row != nil {
			if kids[i].row.Title != kids[j].row.Title {
				return kids[i].row.Title < kids[j].row.Title
			}
			return kids[i].row.Key < kids[j].row.Key
		}
		return kids[i].dir.path < kids[j].dir.path
	})
	for _, kid := range kids {
		if kid.dir != nil {
			kid.dir.walk(depth+1, open, kept, totals, nodes)
			continue
		}
		*nodes = append(*nodes, OutlineNode{
			Path:   kid.row.Key,
			Name:   kid.row.Title,
			Depth:  depth + 1,
			RowKey: kid.row.Key,
		})
	}
}
