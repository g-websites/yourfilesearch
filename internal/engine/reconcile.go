package engine

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"yourfilesearch/internal/model"
	"yourfilesearch/internal/scanner"
	"yourfilesearch/internal/store"
)

const maxActivitiesPerDir = 60

type reconcileResult struct {
	changed     bool
	changeCount int
	sizeDelta   int64
	activities  []model.Activity
	rootChanged bool
	rootMissing bool
}

type scannedChild struct {
	node *scanner.Node
}

// reconcileDir 把磁盘上某个目录的直接内容与缓存对账，并按增量逐层更新祖先统计。
func (e *Engine) reconcileDir(st *rootState, dirPath string, now int64) (reconcileResult, error) {
	var zero reconcileResult

	rootID := st.root.ID
	rootPath := st.root.Path
	dirPath = cleanDir(dirPath)
	if dirPath == "" || !isSameOrInside(dirPath, rootPath) || e.isExcludedPath(dirPath) {
		return zero, nil
	}

	cachedDir, err := e.st.GetDir(rootID, dirPath)
	if err != nil {
		if !store.IsNoRows(err) {
			return zero, err
		}
		return e.reconcileUncachedDir(st, dirPath, now)
	}

	entries, rerr := os.ReadDir(dirPath)
	if rerr != nil {
		if os.IsNotExist(rerr) || !dirExists(dirPath) {
			if strings.EqualFold(dirPath, rootPath) {
				_ = e.st.SetRootMissing(rootID, true)
				return reconcileResult{rootChanged: true, rootMissing: true}, nil
			}
			return e.removeDeletedDir(st, cachedDir, now)
		}
		return zero, rerr
	}

	// ---------- 1. 读取磁盘直接内容 ----------
	diskFiles := make(map[string]model.FileItem)
	diskDirs := make(map[string]string)
	for _, entry := range entries {
		childPath := filepath.Join(dirPath, entry.Name())
		if e.isExcludedPath(childPath) {
			continue
		}
		if entry.IsDir() {
			diskDirs[pathKey(childPath)] = childPath
			continue
		}
		info, ierr := entry.Info()
		if ierr != nil {
			continue
		}
		size := info.Size()
		if size < 0 {
			size = 0
		}
		name := entry.Name()
		diskFiles[pathKey(childPath)] = model.FileItem{
			RootID:  rootID,
			Path:    childPath,
			DirPath: dirPath,
			Name:    name,
			Ext:     strings.ToLower(strings.TrimPrefix(filepath.Ext(name), ".")),
			Size:    size,
			Mtime:   info.ModTime().UnixMilli(),
		}
	}

	cachedFileList, err := e.st.ListAllFilesInDir(rootID, dirPath)
	if err != nil {
		return zero, err
	}
	cachedFiles := make(map[string]model.FileItem, len(cachedFileList))
	for _, f := range cachedFileList {
		cachedFiles[pathKey(f.Path)] = f
	}

	cachedChildList, err := e.st.ListAllChildDirs(rootID, dirPath)
	if err != nil {
		return zero, err
	}
	cachedChildren := make(map[string]model.DirInfo, len(cachedChildList))
	for _, d := range cachedChildList {
		cachedChildren[pathKey(d.Path)] = d
	}

	// ---------- 2. 文件差异 ----------
	var addedFiles, modifiedFiles, removedFiles []model.FileItem
	var fileSizeDelta, fileCountDelta int64
	changeCount := 0
	var acts []model.Activity

	addAct := func(a model.Activity) {
		changeCount++
		if len(acts) < maxActivitiesPerDir {
			a.Time = now
			acts = append(acts, a)
		}
	}

	for key, df := range diskFiles {
		cf, ok := cachedFiles[key]
		if !ok {
			addedFiles = append(addedFiles, df)
			fileSizeDelta += df.Size
			fileCountDelta++
			addAct(model.Activity{Kind: "created", ItemType: "file", Path: df.Path, Name: df.Name, Size: df.Size, SizeDelta: df.Size})
			continue
		}
		if cf.Size != df.Size || cf.Mtime != df.Mtime {
			modifiedFiles = append(modifiedFiles, df)
			fileSizeDelta += df.Size - cf.Size
			addAct(model.Activity{Kind: "modified", ItemType: "file", Path: df.Path, Name: df.Name, Size: df.Size, SizeDelta: df.Size - cf.Size})
		}
	}
	for key, cf := range cachedFiles {
		if _, ok := diskFiles[key]; !ok {
			removedFiles = append(removedFiles, cf)
			fileSizeDelta -= cf.Size
			fileCountDelta--
			addAct(model.Activity{Kind: "deleted", ItemType: "file", Path: cf.Path, Name: cf.Name, Size: cf.Size, SizeDelta: -cf.Size})
		}
	}

	// ---------- 3. 子目录差异 ----------
	var newChildren []*scanner.Node
	var removedChildren []model.DirInfo
	for key, childPath := range diskDirs {
		if _, ok := cachedChildren[key]; ok {
			continue
		}
		node, serr := scanner.ScanSubtree(childPath, dirPath, scanner.Options{
			Exclude: []string{e.dataDir},
			OnDir: func(p string) {
				if e.wm != nil {
					_ = e.wm.add(rootID, p)
				}
			},
			ShouldCancel: func() bool {
				return e.ctx.Err() != nil
			},
		})
		if serr != nil {
			log.Printf("[reconcile] 扫描新目录 %s 失败: %v", childPath, serr)
			continue
		}
		node.ParentPath = dirPath
		node.Name = filepath.Base(childPath)
		newChildren = append(newChildren, node)
	}
	for key, cd := range cachedChildren {
		if _, ok := diskDirs[key]; !ok {
			removedChildren = append(removedChildren, cd)
		}
	}

	if len(addedFiles) == 0 && len(modifiedFiles) == 0 && len(removedFiles) == 0 &&
		len(newChildren) == 0 && len(removedChildren) == 0 {
		return zero, nil
	}

	// ---------- 4. 计算汇总增量 ----------
	var addedChildSize, addedChildFiles, addedChildDirs int64
	for _, node := range newChildren {
		addedChildSize += node.Size
		addedChildFiles += node.FileCount
		addedChildDirs += 1 + node.DirCount
		addAct(model.Activity{Kind: "created", ItemType: "dir", Path: node.Path, Name: node.Name, Size: node.Size, SizeDelta: node.Size})
	}
	var removedChildSize, removedChildFiles, removedChildDirs int64
	for _, cd := range removedChildren {
		removedChildSize += cd.Size
		removedChildFiles += cd.FileCount
		removedChildDirs += 1 + cd.DirCount
		addAct(model.Activity{Kind: "deleted", ItemType: "dir", Path: cd.Path, Name: cd.Name, Size: cd.Size, SizeDelta: -cd.Size})
	}

	totalSizeDelta := fileSizeDelta + addedChildSize - removedChildSize
	totalFilesDelta := fileCountDelta + addedChildFiles - removedChildFiles
	totalDirsDelta := addedChildDirs - removedChildDirs
	directDirsDelta := int64(len(newChildren) - len(removedChildren))

	updated := cachedDir
	updated.Size += totalSizeDelta
	updated.OwnSize += fileSizeDelta
	updated.FileCount += totalFilesDelta
	updated.DirCount += totalDirsDelta
	updated.DirectFiles += fileCountDelta
	updated.DirectDirs += directDirsDelta
	if updated.Size < 0 {
		updated.Size = 0
	}
	if updated.OwnSize < 0 {
		updated.OwnSize = 0
	}
	if updated.FileCount < 0 {
		updated.FileCount = 0
	}
	if updated.DirCount < 0 {
		updated.DirCount = 0
	}
	if m := scanner.ModifyTimeMillis(dirPath); m != 0 {
		updated.Mtime = m
	}
	updated.UpdatedAt = now

	// ---------- 5. 原子写入缓存 ----------
	werr := e.st.Write(func(tx *store.Tx) error {
		for _, f := range addedFiles {
			if err := tx.InsertFile(rootID, f); err != nil {
				return err
			}
		}
		for _, f := range modifiedFiles {
			if err := tx.UpdateFile(rootID, f); err != nil {
				return err
			}
		}
		for _, f := range removedFiles {
			if err := tx.DeleteFile(rootID, f.Path); err != nil {
				return err
			}
		}
		for _, node := range newChildren {
			if err := tx.InsertSubtree(rootID, node, now); err != nil {
				return err
			}
		}
		for _, cd := range removedChildren {
			if err := tx.DeleteSubtree(rootID, cd.Path); err != nil {
				return err
			}
		}
		if err := tx.UpdateDirReconcile(updated); err != nil {
			return err
		}
		if err := addToAncestors(tx, rootID, rootPath, dirPath, totalSizeDelta, totalFilesDelta, totalDirsDelta, now); err != nil {
			return err
		}
		return tx.AddRootTotals(rootID, totalSizeDelta, totalFilesDelta, totalDirsDelta)
	})
	if werr != nil {
		return zero, werr
	}

	// 写入成功后再移除已删除子树的监听。
	if e.wm != nil {
		for _, cd := range removedChildren {
			e.wm.removeSubtree(cd.Path)
		}
	}

	if changeCount > len(acts) {
		acts = append(acts, model.Activity{
			Time:      now,
			Kind:      "batch",
			ItemType:  "dir",
			Path:      dirPath,
			Name:      fmt.Sprintf("此目录共 %d 项变更", changeCount),
			SizeDelta: totalSizeDelta,
		})
	}

	return reconcileResult{
		changed:     true,
		changeCount: changeCount,
		sizeDelta:   totalSizeDelta,
		activities:  acts,
	}, nil
}

// reconcileUncachedDir 处理缓存里还没有、但磁盘上确实存在的新目录（补录整棵子树）。
func (e *Engine) reconcileUncachedDir(st *rootState, dirPath string, now int64) (reconcileResult, error) {
	var zero reconcileResult
	rootID := st.root.ID
	rootPath := st.root.Path

	info, serr := os.Stat(dirPath)
	if serr != nil || !info.IsDir() {
		return zero, nil
	}
	if strings.EqualFold(dirPath, rootPath) {
		// 根目录缓存缺失：触发一次完整扫描自愈。
		_ = e.startScan(st, "heal")
		return zero, nil
	}
	parent := filepath.Dir(dirPath)
	if _, perr := e.st.GetDir(rootID, parent); perr != nil {
		// 上级还没入缓存，交给上级目录的对账处理。
		e.enqueueDirty(st, parent)
		return zero, nil
	}

	node, err := scanner.ScanSubtree(dirPath, parent, scanner.Options{
		Exclude: []string{e.dataDir},
		OnDir: func(p string) {
			if e.wm != nil {
				_ = e.wm.add(rootID, p)
			}
		},
		ShouldCancel: func() bool { return e.ctx.Err() != nil },
	})
	if err != nil {
		return zero, err
	}
	node.ParentPath = parent
	node.Name = filepath.Base(dirPath)

	deltaSize := node.Size
	deltaFiles := node.FileCount
	deltaDirs := 1 + node.DirCount

	err = e.st.Write(func(tx *store.Tx) error {
		if err := tx.InsertSubtree(rootID, node, now); err != nil {
			return err
		}
		if err := tx.AdjustDirTotals(rootID, parent, deltaSize, deltaFiles, deltaDirs, 1, now); err != nil {
			return err
		}
		if err := addToAncestors(tx, rootID, rootPath, parent, deltaSize, deltaFiles, deltaDirs, now); err != nil {
			return err
		}
		return tx.AddRootTotals(rootID, deltaSize, deltaFiles, deltaDirs)
	})
	if err != nil {
		return zero, err
	}

	acts := []model.Activity{{
		Time:      now,
		Kind:      "created",
		ItemType:  "dir",
		Path:      node.Path,
		Name:      node.Name,
		Size:      node.Size,
		SizeDelta: node.Size,
	}}
	return reconcileResult{
		changed:     true,
		changeCount: 1,
		sizeDelta:   deltaSize,
		activities:  acts,
	}, nil
}

// removeDeletedDir 处理某个已缓存目录在磁盘上被删除的情况。
func (e *Engine) removeDeletedDir(st *rootState, cached model.DirInfo, now int64) (reconcileResult, error) {
	var zero reconcileResult
	rootID := st.root.ID
	rootPath := st.root.Path
	parent := filepath.Dir(cached.Path)
	if _, perr := e.st.GetDir(rootID, parent); perr != nil {
		e.enqueueDirty(st, parent)
		return zero, nil
	}

	deltaSize := -cached.Size
	deltaFiles := -cached.FileCount
	deltaDirs := -(1 + cached.DirCount)

	err := e.st.Write(func(tx *store.Tx) error {
		if err := tx.DeleteSubtree(rootID, cached.Path); err != nil {
			return err
		}
		if err := tx.AdjustDirTotals(rootID, parent, deltaSize, deltaFiles, deltaDirs, -1, now); err != nil {
			return err
		}
		if err := addToAncestors(tx, rootID, rootPath, parent, deltaSize, deltaFiles, deltaDirs, now); err != nil {
			return err
		}
		return tx.AddRootTotals(rootID, deltaSize, deltaFiles, deltaDirs)
	})
	if err != nil {
		return zero, err
	}
	if e.wm != nil {
		e.wm.removeSubtree(cached.Path)
	}

	acts := []model.Activity{{
		Time:      now,
		Kind:      "deleted",
		ItemType:  "dir",
		Path:      cached.Path,
		Name:      cached.Name,
		Size:      cached.Size,
		SizeDelta: -cached.Size,
	}}
	return reconcileResult{
		changed:     true,
		changeCount: 1,
		sizeDelta:   deltaSize,
		activities:  acts,
	}, nil
}

// addToAncestors 从 fromDir 的父级开始一直累加到根目录（含根目录对应的目录行）。
// 当前目录行本身的汇总由调用方用 UpdateDirReconcile / AdjustDirTotals 更新。
func addToAncestors(tx *store.Tx, rootID int64, rootPath, fromDir string, dSize, dFiles, dDirs, now int64) error {
	cur := filepath.Dir(fromDir)
	for isSameOrInside(cur, rootPath) && !strings.EqualFold(cur, fromDir) {
		if err := tx.AddDirAggregate(rootID, cur, dSize, dFiles, dDirs, now); err != nil {
			return err
		}
		if strings.EqualFold(cur, rootPath) {
			break
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	return nil
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
