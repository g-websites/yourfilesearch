package engine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"yourfilesearch/internal/model"
	"yourfilesearch/internal/store"
)

const maxCleanupFailureDetails = 50

func addCleanupFailure(res *model.CategoryCleanupResult, path string, err error) {
	if err == nil {
		return
	}
	if len(res.Failures) < maxCleanupFailureDetails {
		res.Failures = append(res.Failures, model.CategoryCleanupFailure{
			Path:  path,
			Error: err.Error(),
		})
	}
}

func isVolumeRootPath(p string) bool {
	clean := filepath.Clean(p)
	if filepath.Dir(clean) == clean {
		return true
	}
	if len(clean) == 3 && clean[1] == ':' && os.IsPathSeparator(clean[2]) {
		return true
	}
	return false
}

// cleanupPathBlockedReason 返回不允许执行清理的原因；为空表示可以清理。
func (e *Engine) cleanupPathBlockedReason(p string) string {
	if strings.TrimSpace(p) == "" {
		return "路径不能为空"
	}
	if isVolumeRootPath(p) {
		return "不允许清理磁盘根目录"
	}
	if e.dataDir != "" && (isSameOrInside(p, e.dataDir) || isSameOrInside(e.dataDir, p)) {
		return "路径涉及程序数据目录，已拒绝清理"
	}
	return ""
}

// removeTree 递归删除路径；符号链接仅删除链接本身，不跟随目标。
// 删除失败会记录到 Failures 并继续处理其余内容。
func removeTree(path string, res *model.CategoryCleanupResult) bool {
	info, err := os.Lstat(path)
	if err != nil {
		if !os.IsNotExist(err) {
			addCleanupFailure(res, path, err)
		}
		return false
	}
	if !info.IsDir() {
		if err := os.Remove(path); err != nil {
			addCleanupFailure(res, path, err)
			return false
		}
		res.RemovedFiles++
		if info.Size() > 0 {
			res.RemovedBytes += info.Size()
		}
		return true
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		addCleanupFailure(res, path, err)
		return false
	}
	for _, ent := range entries {
		removeTree(filepath.Join(path, ent.Name()), res)
	}
	if err := os.Remove(path); err != nil {
		addCleanupFailure(res, path, err)
		return false
	}
	res.RemovedDirs++
	return true
}

func (e *Engine) rescanRootsContaining(paths []string) {
	if len(paths) == 0 {
		return
	}
	e.mu.RLock()
	targets := make([]*rootState, 0)
	for _, st := range e.states {
		if st == nil || st.removed {
			continue
		}
		for _, p := range paths {
			if isSameOrInside(p, st.root.Path) {
				targets = append(targets, st)
				break
			}
		}
	}
	e.mu.RUnlock()
	for _, st := range targets {
		_ = e.startScan(st, "category-clear")
	}
}

// ClearCategory 清理分类内所有条目对应的磁盘内容：
// 目录条目删除其下全部文件与子目录但保留目录本身；直接文件条目会被删除并移出分类。
func (e *Engine) ClearCategory(categoryID int64) (model.CategoryCleanupResult, error) {
	result := model.CategoryCleanupResult{
		CategoryID: categoryID,
		Skipped:    make([]string, 0),
		Failures:   make([]model.CategoryCleanupFailure, 0),
	}
	if _, err := e.st.GetCategory(categoryID); err != nil {
		if store.IsNoRows(err) {
			return result, ErrCategoryNotFound
		}
		return result, err
	}
	items, err := e.st.ListCategoryItems(categoryID)
	if err != nil {
		return result, err
	}
	if len(items) == 0 {
		return result, nil
	}

	// 先整体校验保护路径，任何一项不允许清理时都不开始删除。
	for _, it := range items {
		if reason := e.cleanupPathBlockedReason(it.Path); reason != "" {
			return result, fmt.Errorf("无法清理「%s」：%s", it.Name, reason)
		}
	}

	e.cleanupMu.Lock()
	defer e.cleanupMu.Unlock()

	affected := make([]string, 0, len(items))
	// 先处理目录条目，再处理直接文件条目。
	for _, it := range items {
		if it.ItemType != "dir" {
			continue
		}
		info, lerr := os.Lstat(it.Path)
		if lerr != nil {
			if os.IsNotExist(lerr) {
				result.Skipped = append(result.Skipped, it.Path)
				continue
			}
			addCleanupFailure(&result, it.Path, lerr)
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			result.Skipped = append(result.Skipped, it.Path)
			continue
		}
		entries, rerr := os.ReadDir(it.Path)
		if rerr != nil {
			addCleanupFailure(&result, it.Path, rerr)
			continue
		}
		for _, ent := range entries {
			removeTree(filepath.Join(it.Path, ent.Name()), &result)
		}
		result.KeptDirs++
		affected = append(affected, it.Path)
	}

	for _, it := range items {
		if it.ItemType == "dir" {
			continue
		}
		info, lerr := os.Lstat(it.Path)
		if lerr != nil {
			if os.IsNotExist(lerr) {
				result.Skipped = append(result.Skipped, it.Path)
				if derr := e.st.DeleteCategoryItem(categoryID, it.ID); derr != nil && !store.IsNoRows(derr) {
					addCleanupFailure(&result, it.Path, derr)
				}
				continue
			}
			addCleanupFailure(&result, it.Path, lerr)
			continue
		}
		if info.IsDir() {
			addCleanupFailure(&result, it.Path, errors.New("路径已变为目录，未自动清理"))
			continue
		}
		if rerr := os.Remove(it.Path); rerr != nil {
			addCleanupFailure(&result, it.Path, rerr)
			continue
		}
		result.RemovedFiles++
		if info.Size() > 0 {
			result.RemovedBytes += info.Size()
		}
		affected = append(affected, it.Path)
		// 直接添加的文件已删除：同步移出分类，目录条目则保留在分类中。
		if derr := e.st.DeleteCategoryItem(categoryID, it.ID); derr != nil && !store.IsNoRows(derr) {
			addCleanupFailure(&result, it.Path, derr)
		}
	}

	e.rescanRootsContaining(affected)
	return result, nil
}