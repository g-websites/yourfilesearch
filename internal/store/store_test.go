package store

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"yourfilesearch/internal/model"
	"yourfilesearch/internal/scanner"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "数据 目录", "缓存.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func buildTree(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "movies")
	mk := func(rel string, size int) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, make([]byte, size), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mk("readme.txt", 10)
	mk("video.mp4", 1000)
	mk(filepath.Join("clips", "a.mp4"), 300)
	mk(filepath.Join("clips", "b.txt"), 20)
	mk(filepath.Join("clips", "sub", "c.mp4"), 500)
	return root
}

func TestOpenWithChinesePath(t *testing.T) {
	st := newTestStore(t)
	if _, err := st.InsertRoot(`D:\demo`, "demo", 123); err != nil {
		t.Fatalf("insert root: %v", err)
	}
	roots, err := st.ListRoots()
	if err != nil || len(roots) != 1 {
		t.Fatalf("list roots: %v %v", roots, err)
	}
}

func TestSnapshotListingAndSearch(t *testing.T) {
	st := newTestStore(t)
	rootPath := buildTree(t)
	res, err := scanner.Scan(rootPath, scanner.Options{})
	if err != nil {
		t.Fatal(err)
	}
	res.Root.Name = "movies"
	root, err := st.InsertRoot(rootPath, "movies", 1000)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.ReplaceRootSnapshot(root.ID, res.Root, 2000); err != nil {
		t.Fatal(err)
	}
	root, err = st.GetRoot(root.ID)
	if err != nil {
		t.Fatal(err)
	}
	if root.TotalSize != 1830 || root.TotalFiles != 5 || root.TotalDirs != 3 || root.LastScanAt != 2000 {
		t.Fatalf("root totals wrong: %+v", root)
	}

	rd, err := st.GetDir(root.ID, rootPath)
	if err != nil {
		t.Fatal(err)
	}
	if rd.Size != 1830 || rd.DirectDirs != 1 || rd.DirectFiles != 2 {
		t.Fatalf("root dir wrong: %+v", rd)
	}

	children, err := st.ListChildDirs(root.ID, rootPath, 10)
	if err != nil || len(children) != 1 || children[0].Name != "clips" || children[0].Size != 820 {
		t.Fatalf("children wrong: %+v err=%v", children, err)
	}

	files, err := st.ListFiles(root.ID, rootPath, 10)
	if err != nil || len(files) != 2 {
		t.Fatalf("files wrong: %+v err=%v", files, err)
	}
	if files[0].Name != "video.mp4" || files[0].Size != 1000 {
		t.Fatalf("files order wrong: %+v", files)
	}

	// 名称检索（不区分大小写）
	got, err := st.Search(model.SearchRequest{Query: "MP4", RootID: root.ID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 3 || len(got.Items) != 3 {
		t.Fatalf("search mp4 total=%d items=%d", got.Total, len(got.Items))
	}
	if got.Items[0].Size != 1000 { // 默认大小倒序
		t.Fatalf("search order wrong: %+v", got.Items[0])
	}

	// 仅目录
	got, err = st.Search(model.SearchRequest{Query: "cl", Kind: "dir", RootID: root.ID})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 1 || got.Items[0].Kind != "dir" || got.Items[0].Name != "clips" {
		t.Fatalf("dir search wrong: %+v", got)
	}

	// 限定在当前目录子树
	subPath := filepath.Join(rootPath, "clips")
	got, err = st.Search(model.SearchRequest{Query: "c", ScopePath: subPath, Kind: "file", RootID: root.ID})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 1 || got.Items[0].Name != "c.mp4" {
		t.Fatalf("scope search wrong: %+v", got)
	}

	// 特殊字符转义：不应把 % 当通配符
	got, err = st.Search(model.SearchRequest{Query: "%", RootID: root.ID})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 0 {
		t.Fatalf("wildcard should be escaped, got %+v", got.Items)
	}

	// 删除根目录级联清理缓存
	if err := st.DeleteRoot(root.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetDir(root.ID, rootPath); !IsNoRows(err) {
		t.Fatalf("dir should be cascaded, err=%v", err)
	}
	got, err = st.Search(model.SearchRequest{Query: "mp4"})
	if err != nil || got.Total != 0 {
		t.Fatalf("search after delete: %+v err=%v", got, err)
	}
}

func TestDirectoryListingUsesCompositeIndexes(t *testing.T) {
	st := newTestStore(t)
	cases := []struct {
		index string
		query string
		args  []any
	}{
		{
			index: "idx_dirs_parent_size",
			query: `EXPLAIN QUERY PLAN SELECT root_id, path FROM dirs WHERE root_id=? AND parent_path=? ORDER BY size DESC, name COLLATE NOCASE ASC LIMIT 500`,
			args:  []any{1, `D:\demo`},
		},
		{
			index: "idx_files_dir_size",
			query: `EXPLAIN QUERY PLAN SELECT root_id, path FROM files WHERE root_id=? AND dir_path=? ORDER BY size DESC, name COLLATE NOCASE ASC LIMIT 500`,
			args:  []any{1, `D:\demo`},
		},
	}
	for _, tc := range cases {
		rows, err := st.db.Query(tc.query, tc.args...)
		if err != nil {
			t.Fatalf("explain %s: %v", tc.index, err)
		}
		var plan []string
		for rows.Next() {
			var id, parent, notUsed int
			var detail string
			if err := rows.Scan(&id, &parent, &notUsed, &detail); err != nil {
				rows.Close()
				t.Fatalf("scan plan: %v", err)
			}
			plan = append(plan, detail)
		}
		rows.Close()
		if !strings.Contains(strings.Join(plan, "\n"), tc.index) {
			t.Fatalf("query should use %s, plan=%v", tc.index, plan)
		}
	}
}

func TestReconcileTxHelpers(t *testing.T) {
	st := newTestStore(t)
	rootPath := buildTree(t)
	res, err := scanner.Scan(rootPath, scanner.Options{})
	if err != nil {
		t.Fatal(err)
	}
	root, err := st.InsertRoot(rootPath, "movies", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.ReplaceRootSnapshot(root.ID, res.Root, 2); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(rootPath, "clips")
	d, err := st.GetDir(root.ID, sub)
	if err != nil {
		t.Fatal(err)
	}
	err = st.Write(func(tx *Tx) error {
		if err := tx.DeleteSubtree(root.ID, filepath.Join(sub, "sub")); err != nil {
			return err
		}
		d.Size -= 500
		d.FileCount -= 1
		d.DirCount -= 1
		d.DirectDirs -= 1
		if err := tx.UpdateDirReconcile(d); err != nil {
			return err
		}
		if err := tx.AddDirAggregate(root.ID, rootPath, -500, -1, -1, 3); err != nil {
			return err
		}
		return tx.AddRootTotals(root.ID, -500, -1, -1)
	})
	if err != nil {
		t.Fatal(err)
	}
	rootAfter, _ := st.GetRoot(root.ID)
	if rootAfter.TotalSize != 1330 || rootAfter.TotalFiles != 4 || rootAfter.TotalDirs != 2 {
		t.Fatalf("root totals after delta wrong: %+v", rootAfter)
	}
	if _, err := st.GetDir(root.ID, filepath.Join(sub, "sub")); !IsNoRows(err) {
		t.Fatalf("deleted subtree should be gone: %v", err)
	}
}

func TestActivitiesPersistAndTrim(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "activities.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	mkBatch := func(from, to int) []model.Activity {
		items := make([]model.Activity, 0, to-from+1)
		for i := from; i <= to; i++ {
			items = append(items, model.Activity{
				Time: int64(1000 + i), RootID: 7, RootName: "demo",
				Kind: "created", ItemType: "file",
				Path: "/demo/f" + strconv.Itoa(i) + ".txt", Name: "f" + strconv.Itoa(i) + ".txt",
				Size: int64(i), SizeDelta: int64(i),
			})
		}
		return items
	}
	if err := st.AddActivities(mkBatch(1, 260)); err != nil {
		t.Fatalf("add first batch: %v", err)
	}
	if err := st.AddActivities(mkBatch(261, 510)); err != nil {
		t.Fatalf("add second batch: %v", err)
	}

	got, err := st.ListActivities(1000) // 超过上限应按 500 截断
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != MaxActivities {
		t.Fatalf("len = %d, want %d", len(got), MaxActivities)
	}
	if got[0].Size != 510 || got[0].Time != 1510 || got[0].RootName != "demo" || got[0].Kind != "created" || got[0].ItemType != "file" {
		t.Fatalf("newest activity wrong: %+v", got[0])
	}
	if got[len(got)-1].Size != 11 {
		t.Fatalf("oldest kept activity size = %d, want 11 (newest 500 only)", got[len(got)-1].Size)
	}
	for i := 1; i < len(got); i++ {
		if got[i-1].ID <= got[i].ID {
			t.Fatalf("activities should be ordered newest first: %+v -> %+v", got[i-1], got[i])
		}
	}
	if err := st.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	// 重新打开数据库模拟重启，记录仍应存在且仍为最新 500 条。
	st2, err := Open(dbPath)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer st2.Close()
	got2, err := st2.ListActivities(500)
	if err != nil {
		t.Fatalf("list after reopen: %v", err)
	}
	if len(got2) != MaxActivities || got2[0].Size != 510 || got2[len(got2)-1].Size != 11 {
		t.Fatalf("after reopen wrong: len=%d first=%+v last=%+v", len(got2), got2[0], got2[len(got2)-1])
	}
	if err := st2.AddActivities(mkBatch(511, 511)); err != nil {
		t.Fatalf("add after reopen: %v", err)
	}
	got3, err := st2.ListActivities(5)
	if err != nil {
		t.Fatalf("list limit 5: %v", err)
	}
	if len(got3) != 5 || got3[0].Size != 511 || got3[4].Size != 507 {
		t.Fatalf("limit 5 wrong: %+v", got3)
	}
	all, _ := st2.ListActivities(1000)
	if len(all) != MaxActivities || all[len(all)-1].Size != 12 {
		t.Fatalf("trim after reopen wrong: len=%d last=%+v", len(all), all[len(all)-1])
	}
}
