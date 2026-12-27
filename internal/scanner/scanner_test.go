package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanAggregatesSizesAndCounts(t *testing.T) {
	root := filepath.Join(t.TempDir(), "demo")
	writeFile(t, filepath.Join(root, "a.txt"), 100)
	writeFile(t, filepath.Join(root, "sub", "b.bin"), 200)
	writeFile(t, filepath.Join(root, "sub", "deep", "c.txt"), 300)
	if err := os.MkdirAll(filepath.Join(root, "sub", "deep", "empty"), 0o755); err != nil {
		t.Fatal(err)
	}

	visited := 0
	res, err := Scan(root, Options{OnDir: func(string) { visited++ }})
	if err != nil {
		t.Fatal(err)
	}
	if res.Root.Size != 600 {
		t.Fatalf("root size = %d, want 600", res.Root.Size)
	}
	if res.Root.FileCount != 3 {
		t.Fatalf("root files = %d, want 3", res.Root.FileCount)
	}
	if res.Root.DirCount != 3 {
		t.Fatalf("root recursive dirs = %d, want 3", res.Root.DirCount)
	}
	if res.Root.DirectDirs != 1 || res.Root.DirectFiles != 1 || res.Root.OwnSize != 100 {
		t.Fatalf("root direct stats wrong: %+v", res.Root)
	}
	if res.Dirs != 4 || res.Files != 3 || res.Bytes != 600 {
		t.Fatalf("result stats = dirs %d files %d bytes %d", res.Dirs, res.Files, res.Bytes)
	}
	if visited != 4 {
		t.Fatalf("visited = %d, want 4", visited)
	}

	var sub *Node
	for _, c := range res.Root.Children {
		if c.Name == "sub" {
			sub = c
		}
	}
	if sub == nil {
		t.Fatal("sub not found")
	}
	if sub.Size != 500 || sub.FileCount != 2 || sub.DirCount != 2 || sub.DirectDirs != 1 || sub.DirectFiles != 1 || sub.OwnSize != 200 {
		t.Fatalf("sub stats wrong: %+v", sub)
	}
	var deep *Node
	for _, c := range sub.Children {
		if c.Name == "deep" {
			deep = c
		}
	}
	if deep == nil {
		t.Fatal("deep not found")
	}
	if deep.Size != 300 || deep.FileCount != 1 || deep.DirCount != 1 || deep.DirectDirs != 1 {
		t.Fatalf("deep stats wrong: %+v", deep)
	}
}

func TestScanExcludeDirectory(t *testing.T) {
	root := filepath.Join(t.TempDir(), "demo")
	writeFile(t, filepath.Join(root, "keep.txt"), 100)
	writeFile(t, filepath.Join(root, "skip", "big.bin"), 9999)
	res, err := Scan(root, Options{Exclude: []string{filepath.Join(root, "skip")}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Root.Size != 100 || res.Root.FileCount != 1 || res.Root.DirCount != 0 {
		t.Fatalf("exclude not applied: %+v", res.Root)
	}
}

func TestScanCanceled(t *testing.T) {
	root := filepath.Join(t.TempDir(), "demo")
	writeFile(t, filepath.Join(root, "a.txt"), 1)
	if _, err := Scan(root, Options{ShouldCancel: func() bool { return true }}); err != ErrCanceled {
		t.Fatalf("err = %v, want ErrCanceled", err)
	}
}

func TestScanSubtree(t *testing.T) {
	root := filepath.Join(t.TempDir(), "demo")
	sub := filepath.Join(root, "newdir")
	writeFile(t, filepath.Join(sub, "x.txt"), 42)
	node, err := ScanSubtree(sub, root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if node.Name != "newdir" || node.ParentPath != root || node.Size != 42 || node.FileCount != 1 {
		t.Fatalf("subtree node wrong: %+v", node)
	}
}
