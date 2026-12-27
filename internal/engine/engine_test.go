package engine

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"yourfilesearch/internal/model"
	"yourfilesearch/internal/store"
)

type eventSink struct {
	mu     sync.Mutex
	events []string
}

func (s *eventSink) emit(name string, _ any) {
	s.mu.Lock()
	s.events = append(s.events, name)
	s.mu.Unlock()
}

func (s *eventSink) count(name string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, e := range s.events {
		if e == name {
			n++
		}
	}
	return n
}

func mustWrite(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}

func waitFor(t *testing.T, desc string, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待超时：%s", desc)
		}
		time.Sleep(35 * time.Millisecond)
	}
}

func newTestEngine(t *testing.T) (*Engine, *store.Store, string, *eventSink) {
	t.Helper()
	base := t.TempDir()
	dataDir := filepath.Join(base, "appdata")
	rootDir := filepath.Join(base, "root")
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dataDir, "cache.db"))
	if err != nil {
		t.Fatal(err)
	}
	sink := &eventSink{}
	eng := New(st, dataDir, sink.emit)
	if err := eng.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		eng.Stop()
		_ = st.Close()
	})
	return eng, st, rootDir, sink
}

func rootByID(t *testing.T, eng *Engine, id int64) (size, files, dirs int64, scanning, watching bool) {
	t.Helper()
	roots, err := eng.ListRoots()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range roots {
		if r.ID == id {
			return r.TotalSize, r.TotalFiles, r.TotalDirs, r.Scanning, r.Watching
		}
	}
	t.Fatalf("root %d not found", id)
	return
}

func waitRoot(t *testing.T, eng *Engine, id int64, wantSize, wantFiles, wantDirs int64) {
	t.Helper()
	waitFor(t, "根目录统计更新", 8*time.Second, func() bool {
		size, files, dirs, scanning, _ := rootByID(t, eng, id)
		return !scanning && size == wantSize && files == wantFiles && dirs == wantDirs
	})
	size, files, dirs, scanning, watching := rootByID(t, eng, id)
	if size != wantSize || files != wantFiles || dirs != wantDirs || scanning {
		t.Fatalf("root stats = size %d files %d dirs %d scanning %v; want %d/%d/%d", size, files, dirs, scanning, wantSize, wantFiles, wantDirs)
	}
	if !watching {
		t.Fatalf("root should be watched")
	}
}

func TestAddRootInitialScanAndSearch(t *testing.T) {
	eng, _, rootDir, _ := newTestEngine(t)
	mustWrite(t, filepath.Join(rootDir, "a.txt"), 100)
	mustWrite(t, filepath.Join(rootDir, "sub", "b.txt"), 200)
	mustWrite(t, filepath.Join(rootDir, "sub", "deep", "c.bin"), 300)

	view, err := eng.AddRoot(rootDir)
	if err != nil {
		t.Fatal(err)
	}
	waitRoot(t, eng, view.ID, 600, 3, 3)

	size, _, _, _, watching := rootByID(t, eng, view.ID)
	if size != 600 || !watching {
		t.Fatalf("unexpected root view: size=%d watching=%v", size, watching)
	}

	rootList, err := eng.GetDirectory(view.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if !rootList.Exists || len(rootList.Breadcrumbs) != 1 || rootList.Dir.Size != 600 {
		t.Fatalf("root listing wrong: %+v", rootList)
	}
	if len(rootList.Dirs) != 1 || rootList.Dirs[0].Name != "sub" || rootList.Dirs[0].Size != 500 {
		t.Fatalf("root child dirs wrong: %+v", rootList.Dirs)
	}
	if len(rootList.Files) != 1 || rootList.Files[0].Name != "a.txt" || rootList.Files[0].Size != 100 {
		t.Fatalf("root files wrong: %+v", rootList.Files)
	}

	subPath := filepath.Join(rootDir, "sub")
	subList, err := eng.GetDirectory(view.ID, subPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(subList.Breadcrumbs) != 2 || subList.Breadcrumbs[1].Name != "sub" || subList.ParentPath != rootDir {
		t.Fatalf("sub crumbs wrong: %+v parent=%s", subList.Breadcrumbs, subList.ParentPath)
	}
	if len(subList.Dirs) != 1 || subList.Dirs[0].Name != "deep" || subList.Dirs[0].Size != 300 {
		t.Fatalf("sub dirs wrong: %+v", subList.Dirs)
	}
	if len(subList.Files) != 1 || subList.Files[0].Name != "b.txt" {
		t.Fatalf("sub files wrong: %+v", subList.Files)
	}

	res, err := eng.Search(makeSearch("b.txt", view.ID, "", "all", "size"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 1 || len(res.Items) != 1 || res.Items[0].Path != filepath.Join(subPath, "b.txt") {
		t.Fatalf("search wrong: %+v", res)
	}

	// 越界路径必须被拒绝
	if _, err := eng.GetDirectory(view.ID, filepath.Join(filepath.Dir(rootDir), "other")); err == nil {
		t.Fatalf("cross-root path should be rejected")
	}

	// 重复/嵌套添加必须被拒绝
	if _, err := eng.AddRoot(rootDir); err == nil {
		t.Fatalf("duplicate root should fail")
	}
	if _, err := eng.AddRoot(filepath.Dir(rootDir)); err == nil {
		t.Fatalf("parent root should fail")
	}
	nested := filepath.Join(rootDir, "sub")
	if _, err := eng.AddRoot(nested); err == nil {
		t.Fatalf("nested root should fail")
	}
}

func TestWatcherIncrementalUpdates(t *testing.T) {
	eng, st, rootDir, _ := newTestEngine(t)
	mustWrite(t, filepath.Join(rootDir, "a.txt"), 100)
	mustWrite(t, filepath.Join(rootDir, "sub", "b.txt"), 200)
	mustWrite(t, filepath.Join(rootDir, "sub", "deep", "c.bin"), 300)

	view, err := eng.AddRoot(rootDir)
	if err != nil {
		t.Fatal(err)
	}
	id := view.ID
	waitRoot(t, eng, id, 600, 3, 3)

	deepFile := filepath.Join(rootDir, "sub", "deep", "d.txt")

	// 1) 新建文件：逐层更新 deep -> sub -> root
	mustWrite(t, deepFile, 400)
	waitRoot(t, eng, id, 1000, 4, 3)
	subList, err := eng.GetDirectory(id, filepath.Join(rootDir, "sub"))
	if err != nil {
		t.Fatal(err)
	}
	if subList.Dir.Size != 900 {
		t.Fatalf("sub size after create = %d, want 900", subList.Dir.Size)
	}
	deepList, err := eng.GetDirectory(id, filepath.Join(rootDir, "sub", "deep"))
	if err != nil {
		t.Fatal(err)
	}
	if deepList.Dir.Size != 700 || len(deepList.Files) != 2 {
		t.Fatalf("deep after create: size=%d files=%d", deepList.Dir.Size, len(deepList.Files))
	}

	// 2) 修改文件大小：同级与所有祖先的增量都应正确
	mustWrite(t, deepFile, 1000)
	waitRoot(t, eng, id, 1600, 4, 3)
	subList, _ = eng.GetDirectory(id, filepath.Join(rootDir, "sub"))
	if subList.Dir.Size != 1500 {
		t.Fatalf("sub size after modify = %d, want 1500", subList.Dir.Size)
	}

	// 3) 新建目录（含文件）：新增目录树并挂上递归监听
	newDir := filepath.Join(rootDir, "newdir")
	mustWrite(t, filepath.Join(newDir, "e.txt"), 50)
	waitRoot(t, eng, id, 1650, 5, 4)
	rootList, _ := eng.GetDirectory(id, "")
	var newdir *struct{ Size int64 }
	for _, d := range rootList.Dirs {
		if d.Name == "newdir" {
			s := d.Size
			newdir = &struct{ Size int64 }{s}
		}
	}
	if newdir == nil || newdir.Size != 50 {
		t.Fatalf("newdir not listed correctly: %+v", rootList.Dirs)
	}

	// 新目录内部继续新建文件：验证新挂上的监听生效
	mustWrite(t, filepath.Join(newDir, "f.txt"), 70)
	waitRoot(t, eng, id, 1720, 6, 4)
	ndList, err := eng.GetDirectory(id, newDir)
	if err != nil {
		t.Fatal(err)
	}
	if ndList.Dir.Size != 120 || len(ndList.Files) != 2 {
		t.Fatalf("newdir after inner create: size=%d files=%d", ndList.Dir.Size, len(ndList.Files))
	}

	// 4) 重命名目录：旧路径移除、新路径补录并继承监听
	renamed := filepath.Join(rootDir, "renamed")
	if err := os.Rename(newDir, renamed); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "重命名后根目录子项更新", 8*time.Second, func() bool {
		rl, err := eng.GetDirectory(id, "")
		if err != nil {
			return false
		}
		hasRenamed, hasOld := false, false
		for _, d := range rl.Dirs {
			if d.Name == "renamed" && d.Size == 120 {
				hasRenamed = true
			}
			if d.Name == "newdir" {
				hasOld = true
			}
		}
		return hasRenamed && !hasOld
	})
	waitRoot(t, eng, id, 1720, 6, 4)

	mustWrite(t, filepath.Join(renamed, "g.txt"), 30)
	waitRoot(t, eng, id, 1750, 7, 4)
	renList, err := eng.GetDirectory(id, renamed)
	if err != nil {
		t.Fatal(err)
	}
	if renList.Dir.Size != 150 {
		t.Fatalf("renamed dir size = %d, want 150", renList.Dir.Size)
	}

	// 5) 删除文件：逐层回退
	if err := os.Remove(deepFile); err != nil {
		t.Fatal(err)
	}
	waitRoot(t, eng, id, 750, 6, 4)
	deepList, _ = eng.GetDirectory(id, filepath.Join(rootDir, "sub", "deep"))
	if deepList.Dir.Size != 300 || len(deepList.Files) != 1 {
		t.Fatalf("deep after delete: size=%d files=%d", deepList.Dir.Size, len(deepList.Files))
	}

	// 6) 删除目录：整棵子树移除；再次重建仍能被监听
	if err := os.RemoveAll(renamed); err != nil {
		t.Fatal(err)
	}
	waitRoot(t, eng, id, 600, 3, 3)
	rootList, _ = eng.GetDirectory(id, "")
	for _, d := range rootList.Dirs {
		if d.Name == "renamed" {
			t.Fatalf("renamed dir should be removed from cache")
		}
	}

	recreated := filepath.Join(rootDir, "renamed")
	mustWrite(t, filepath.Join(recreated, "h.txt"), 40)
	waitRoot(t, eng, id, 640, 4, 4)
	mustWrite(t, filepath.Join(recreated, "i.txt"), 10)
	waitRoot(t, eng, id, 650, 5, 4)

	// 活动动态与事件
	waitFor(t, "记录删除文件动态", 5*time.Second, func() bool {
		for _, a := range eng.GetActivities(200) {
			if a.Path == deepFile && a.Kind == "deleted" {
				return true
			}
		}
		return false
	})

	// 7) 移除根目录：缓存与监听全部清理
	if err := eng.RemoveRoot(id); err != nil {
		t.Fatal(err)
	}
	roots, err := eng.ListRoots()
	if err != nil || len(roots) != 0 {
		t.Fatalf("roots after remove: %+v err=%v", roots, err)
	}
	search, err := st.Search(makeSearch("a.txt", 0, "", "all", "size"))
	if err != nil || search.Total != 0 {
		t.Fatalf("cache should be cleared after remove: %+v err=%v", search, err)
	}
}

func TestRootMissingAndRescan(t *testing.T) {
	eng, _, rootDir, _ := newTestEngine(t)
	sub := filepath.Join(rootDir, "docs")
	mustWrite(t, filepath.Join(sub, "x.txt"), 123)
	view, err := eng.AddRoot(rootDir)
	if err != nil {
		t.Fatal(err)
	}
	waitRoot(t, eng, view.ID, 123, 1, 2)

	// 手动重扫不应报错
	if err := eng.RescanRoot(view.ID); err != nil {
		t.Fatalf("rescan: %v", err)
	}
	waitFor(t, "重扫完成", 8*time.Second, func() bool {
		_, _, _, scanning, _ := rootByID(t, eng, view.ID)
		return !scanning
	})

	// 删除整个根目录后应标记 missing（缓存保留）
	if err := os.RemoveAll(rootDir); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "根目录标记不可用", 8*time.Second, func() bool {
		roots, err := eng.ListRoots()
		if err != nil {
			return false
		}
		for _, r := range roots {
			if r.ID == view.ID && r.Missing {
				return true
			}
		}
		return false
	})

	// 根目录恢复后手动重扫可恢复
	mustWrite(t, filepath.Join(rootDir, "back.txt"), 77)
	if err := eng.RescanRoot(view.ID); err != nil {
		t.Fatalf("rescan after restore: %v", err)
	}
	waitRoot(t, eng, view.ID, 77, 1, 1)
}

func TestActivitiesPersistAcrossRestart(t *testing.T) {
	base := t.TempDir()
	dataDir := filepath.Join(base, "appdata")
	rootDir := filepath.Join(base, "root")
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(rootDir, "a.txt"), 120)
	dbPath := filepath.Join(dataDir, "cache.db")

	st1, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	eng1 := New(st1, dataDir, func(string, any) {})
	if err := eng1.Start(); err != nil {
		t.Fatal(err)
	}
	view, err := eng1.AddRoot(rootDir)
	if err != nil {
		t.Fatal(err)
	}
	waitRoot(t, eng1, view.ID, 120, 1, 1)

	added := filepath.Join(rootDir, "b.txt")
	mustWrite(t, added, 55)
	waitFor(t, "新增文件动态写入 SQLite", 5*time.Second, func() bool {
		for _, a := range eng1.GetActivities(50) {
			if a.Path == added && a.Kind == "created" && a.Size == 55 {
				return true
			}
		}
		return false
	})
	before := eng1.GetActivities(50)
	eng1.Stop()
	if err := st1.Close(); err != nil {
		t.Fatal(err)
	}

	// 重新打开同一个数据库并启动新引擎，模拟软件重启。
	st2, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	eng2 := New(st2, dataDir, func(string, any) {})
	if err := eng2.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		eng2.Stop()
		_ = st2.Close()
	}()

	after := eng2.GetActivities(50)
	if len(after) < len(before) {
		t.Fatalf("after restart activities len=%d, want at least %d", len(after), len(before))
	}
	found := false
	for _, a := range after {
		if a.Path == added && a.Kind == "created" && a.Size == 55 && a.RootID == view.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("restart lost activity for %s: %+v", added, after)
	}
	if after[0].ID != before[0].ID {
		t.Fatalf("activity id not preserved across restart: before=%d after=%d", before[0].ID, after[0].ID)
	}
}

func makeSearch(q string, rootID int64, scope, kind, sort string) model.SearchRequest {
	return model.SearchRequest{
		Query:     q,
		RootID:    rootID,
		ScopePath: scope,
		Kind:      kind,
		Sort:      sort,
		Limit:     100,
	}
}
