package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"yourfilesearch/internal/scanner"
	"yourfilesearch/internal/store"
)

func newCategoryTestEnv(t *testing.T) (*Engine, *store.Store, string) {
	t.Helper()
	tmp := t.TempDir()
	dataDir := filepath.Join(tmp, "appdata")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "keep.db"), []byte("db"), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(tmp, "cache", "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return New(st, dataDir, nil), st, tmp
}

func writeTestFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCategoryCRUDAddDetailAndCleanup(t *testing.T) {
	eng, _, tmp := newCategoryTestEnv(t)
	work := filepath.Join(tmp, "work")
	folderA := filepath.Join(work, "folderA")
	folderB := filepath.Join(work, "folderB")
	outside := filepath.Join(work, "outside")
	direct := filepath.Join(work, "direct.txt")
	writeTestFile(t, filepath.Join(folderA, "sub1", "a.txt"), []byte("hello"))
	writeTestFile(t, filepath.Join(folderA, "sub2", "deep", "b.bin"), []byte("12345"))
	writeTestFile(t, filepath.Join(folderB, "c.txt"), []byte("cc"))
	writeTestFile(t, filepath.Join(outside, "keep.txt"), []byte("safe"))
	writeTestFile(t, direct, []byte("direct"))

	if _, err := eng.CreateCategory("   "); err == nil {
		t.Fatal("空分类名应当失败")
	}
	cat, err := eng.CreateCategory("项目资料")
	if err != nil {
		t.Fatalf("创建分类失败: %v", err)
	}
	if _, err := eng.CreateCategory("项目资料"); err == nil {
		t.Fatal("重名分类应当失败")
	}
	if err := eng.RenameCategory(cat.ID, "项目资料"); err != nil {
		t.Fatalf("同名重命名应成功: %v", err)
	}
	other, err := eng.CreateCategory("待清理")
	if err != nil {
		t.Fatal(err)
	}

	for _, p := range []string{folderA, folderB, direct} {
		if _, err := eng.AddCategoryItem(cat.ID, p); err != nil {
			t.Fatalf("加入分类 %s 失败: %v", p, err)
		}
	}
	// 同一路径重复加入与嵌套加入都应拒绝。
	if _, err := eng.AddCategoryItem(cat.ID, folderA); err == nil {
		t.Fatal("重复路径应当被拒绝")
	}
	if _, err := eng.AddCategoryItem(cat.ID, filepath.Join(folderA, "sub1")); err == nil {
		t.Fatal("嵌套目录应当被拒绝")
	}
	if _, err := eng.AddCategoryItem(cat.ID, filepath.Join(folderA, "sub1", "a.txt")); err == nil {
		t.Fatal("已包含目录中的文件应当被拒绝")
	}

	detail, err := eng.GetCategoryDetail(cat.ID)
	if err != nil {
		t.Fatalf("读取分类详情失败: %v", err)
	}
	if len(detail.Items) != 3 {
		t.Fatalf("分类条目数 = %d, 期望 3", len(detail.Items))
	}
	// 分类只维护直接加入的条目列表，不展开内部文件和子目录；
	// 但目录条目需要展示占用大小（未命中检索缓存时兜底统计磁盘大小）。
	if detail.TotalFiles != 1 {
		t.Fatalf("直接文件数 = %d, 期望 1（不应统计目录内部文件）", detail.TotalFiles)
	}
	if detail.TotalDirs != 2 {
		t.Fatalf("直接目录数 = %d, 期望 2（不应统计目录内部子目录）", detail.TotalDirs)
	}
	if detail.TotalSize != 10+2+6 {
		t.Fatalf("总占用大小 = %d, 期望 18（两个目录占用 + 直接文件大小）", detail.TotalSize)
	}
	for _, it := range detail.Items {
		if !it.Exists {
			t.Fatalf("条目应存在: %+v", it)
		}
		if it.ItemType == "dir" && it.Name != "folderA" && it.Name != "folderB" {
			t.Fatalf("出现非直接加入的目录条目: %+v", it)
		}
		if it.ItemType == "dir" && it.Name == "folderA" && it.Size != 10 {
			t.Fatalf("folderA 目录占用大小 = %d, 期望 10", it.Size)
		}
		if it.ItemType == "dir" && it.Name == "folderB" && it.Size != 2 {
			t.Fatalf("folderB 目录占用大小 = %d, 期望 2", it.Size)
		}
		if it.ItemType == "file" && (it.Name != "direct.txt" || it.Size != 6) {
			t.Fatalf("直接文件条目异常: %+v", it)
		}
	}

	// 移出条目只删关联，不删磁盘文件。
	if err := eng.RemoveCategoryItem(cat.ID, detail.Items[1].ID); err != nil {
		t.Fatalf("移出条目失败: %v", err)
	}
	if _, err := os.Stat(filepath.Join(folderB, "c.txt")); err != nil {
		t.Fatalf("移出分类不应删除磁盘文件: %v", err)
	}
	if _, err := eng.AddCategoryItem(cat.ID, folderB); err != nil {
		t.Fatalf("重新加入 folderB 失败: %v", err)
	}

	// 全部清理：仅处理临时目录，目录本身保留，直接文件被删除。
	res, err := eng.ClearCategory(cat.ID)
	if err != nil {
		t.Fatalf("全部清理失败: %v", err)
	}
	if res.RemovedFiles != 4 || res.RemovedDirs != 3 || res.RemovedBytes != 18 {
		t.Fatalf("清理统计异常: %+v", res)
	}
	if res.KeptDirs != 2 || len(res.Failures) != 0 {
		t.Fatalf("清理结果异常: %+v", res)
	}
	for _, d := range []string{folderA, folderB} {
		info, err := os.Stat(d)
		if err != nil || !info.IsDir() {
			t.Fatalf("目录本身 %s 应保留: %v", d, err)
		}
		children, err := os.ReadDir(d)
		if err != nil {
			t.Fatal(err)
		}
		if len(children) != 0 {
			t.Fatalf("目录 %s 清理后应为空，剩余 %d 项", d, len(children))
		}
	}
	if _, err := os.Stat(direct); !os.IsNotExist(err) {
		t.Fatalf("直接加入分类的文件应被删除: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outside, "keep.txt")); err != nil {
		t.Fatalf("分类外文件不应被触碰: %v", err)
	}
	after, err := eng.GetCategoryDetail(cat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Items) != 2 {
		t.Fatalf("清理后分类应保留两个目录条目，实际 %d", len(after.Items))
	}
	if after.TotalDirs != 2 || after.TotalFiles != 0 || after.TotalSize != 0 {
		t.Fatalf("清理后应仅保留两个直接目录条目: %+v", after)
	}

	// 保护路径：包含程序数据目录的父目录必须拒绝清理且不删除任何内容。
	if _, err := eng.AddCategoryItem(other.ID, tmp); err != nil {
		t.Fatalf("加入父目录失败: %v", err)
	}
	blocked, err := eng.ClearCategory(other.ID)
	if err == nil || !strings.Contains(err.Error(), "程序数据目录") {
		t.Fatalf("包含数据目录的路径应当拒绝清理: res=%+v err=%v", blocked, err)
	}
	if _, err := os.Stat(filepath.Join(tmp, "appdata", "keep.db")); err != nil {
		t.Fatalf("数据目录文件不应被删除: %v", err)
	}
	if reason := eng.cleanupPathBlockedReason(filepath.VolumeName(work) + string(os.PathSeparator)); !strings.Contains(reason, "根目录") {
		t.Fatalf("磁盘根目录应当被保护: %q", reason)
	}

	// 重命名与删除分类。
	if err := eng.RenameCategory(other.ID, "已重命名"); err != nil {
		t.Fatalf("重命名失败: %v", err)
	}
	cats, err := eng.ListCategories()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range cats {
		if c.ID == other.ID && c.Name == "已重命名" && c.ItemCount == 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("重命名后的分类未出现在列表: %+v", cats)
	}
	if err := eng.DeleteCategory(other.ID); err != nil {
		t.Fatalf("删除分类失败: %v", err)
	}
	if _, err := eng.GetCategoryDetail(other.ID); err == nil {
		t.Fatal("删除后的分类不应可读")
	}
	if _, err := os.Stat(tmp); err != nil {
		t.Fatalf("删除分类/清理不应删除父目录: %v", err)
	}
}

func TestCategoryDirSizePrefersScannedCache(t *testing.T) {
	eng, st, tmp := newCategoryTestEnv(t)
	folder := filepath.Join(tmp, "work", "cached")
	writeTestFile(t, filepath.Join(folder, "a.txt"), []byte("12345"))

	cat, err := eng.CreateCategory("缓存大小")
	if err != nil {
		t.Fatalf("创建分类失败: %v", err)
	}
	if _, err := eng.AddCategoryItem(cat.ID, folder); err != nil {
		t.Fatalf("加入分类失败: %v", err)
	}

	// 模拟已监听检索目录的扫描缓存：缓存中的递归大小与磁盘实际大小不同，
	// 分类详情应直接采用缓存中的大小，而不是重新扫描磁盘。
	root, err := st.InsertRoot(folder, "cached", time.Now().UnixMilli())
	if err != nil {
		t.Fatalf("插入检索根失败: %v", err)
	}
	node := &scanner.Node{
		Path:        root.Path,
		Name:        root.Name,
		Size:        4242,
		OwnSize:     4242,
		FileCount:   1,
		DirectFiles: 1,
		Mtime:       time.Now().UnixMilli(),
	}
	if err := st.ReplaceRootSnapshot(root.ID, node, time.Now().UnixMilli()); err != nil {
		t.Fatalf("写入扫描缓存失败: %v", err)
	}
	eng.mu.Lock()
	eng.states[root.ID] = &rootState{root: root}
	eng.mu.Unlock()

	detail, err := eng.GetCategoryDetail(cat.ID)
	if err != nil {
		t.Fatalf("读取分类详情失败: %v", err)
	}
	if len(detail.Items) != 1 {
		t.Fatalf("分类条目数 = %d, 期望 1", len(detail.Items))
	}
	if detail.Items[0].Size != 4242 {
		t.Fatalf("目录大小应优先取自检索缓存 4242，实际 %d", detail.Items[0].Size)
	}
	if detail.TotalSize != 4242 {
		t.Fatalf("总占用大小 = %d, 期望 4242", detail.TotalSize)
	}
}
