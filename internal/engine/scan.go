package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"yourfilesearch/internal/model"
	"yourfilesearch/internal/scanner"
)

func (e *Engine) startScan(st *rootState, reason string) error {
	e.mu.Lock()
	if !e.started || e.ctx == nil {
		e.mu.Unlock()
		return ErrEngineStopped
	}
	if st.removed {
		e.mu.Unlock()
		return ErrRootNotFound
	}
	if st.scanning {
		e.mu.Unlock()
		return ErrAlreadyScanning
	}
	ctx, cancel := context.WithCancel(e.ctx)
	st.scanning = true
	st.queued = true
	st.scanCancel = cancel
	st.scanState = model.ScanState{
		RootID:    st.root.ID,
		Scanning:  true,
		StartedAt: time.Now().UnixMilli(),
		Reason:    reason,
		Current:   "准备扫描…",
	}
	payload := st.scanState
	e.mu.Unlock()
	e.emit("scan:state", payload)

	e.wg.Add(1)
	go e.runScan(st, ctx, reason)
	return nil
}

func (e *Engine) runScan(st *rootState, ctx context.Context, reason string) {
	defer e.wg.Done()

	rootID := st.root.ID
	rootPath := st.root.Path
	rootName := st.root.Name
	e.mu.RLock()
	started := st.scanState.StartedAt
	e.mu.RUnlock()

	// 全局同一时间只做一次全盘扫描，避免同时压满磁盘。
	select {
	case e.scanSem <- struct{}{}:
	case <-ctx.Done():
		e.finishScanCanceled(st)
		return
	}
	defer func() { <-e.scanSem }()

	// 记录遍历到的目录，扫描结束后清理已不存在的监听。
	visited := make(map[string]struct{}, 128)
	var lastEmit time.Time

	res, err := scanner.Scan(rootPath, scanner.Options{
		Exclude: []string{e.dataDir},
		OnDir: func(p string) {
			visited[pathKey(p)] = struct{}{}
			if e.wm != nil {
				_ = e.wm.add(rootID, p)
			}
		},
		OnProgress: func(p scanner.Progress) {
			if time.Since(lastEmit) < 120*time.Millisecond {
				return
			}
			lastEmit = time.Now()
			e.updateScanProgress(st, p)
		},
		ShouldCancel: func() bool {
			select {
			case <-ctx.Done():
				return true
			default:
				return false
			}
		},
	})
	if err != nil {
		if errors.Is(err, scanner.ErrCanceled) || errors.Is(err, context.Canceled) || ctx.Err() != nil {
			e.finishScanCanceled(st)
			return
		}
		e.finishScanError(st, err, started)
		return
	}
	res.Root.Name = rootName
	res.Root.ParentPath = ""

	// 提交快照与移除根目录互斥。
	st.opMu.Lock()
	e.mu.RLock()
	removed := st.removed
	e.mu.RUnlock()
	if removed || ctx.Err() != nil {
		st.opMu.Unlock()
		e.finishScanCanceled(st)
		return
	}
	scannedAt := time.Now().UnixMilli()
	saveErr := e.st.ReplaceRootSnapshot(rootID, res.Root, scannedAt)
	st.opMu.Unlock()
	if saveErr != nil {
		e.finishScanError(st, fmt.Errorf("写入缓存失败：%v", saveErr), started)
		return
	}
	if e.wm != nil {
		e.wm.retain(rootID, visited)
	}

	elapsed := time.Since(time.UnixMilli(started)).Milliseconds()
	now := time.Now().UnixMilli()
	e.mu.Lock()
	if st.removed {
		e.mu.Unlock()
		return
	}
	st.root.LastScanAt = scannedAt
	st.root.TotalSize = res.Root.Size
	st.root.TotalFiles = res.Root.FileCount
	st.root.TotalDirs = res.Root.DirCount + 1
	st.root.Missing = false
	st.scanning = false
	st.queued = false
	st.scanCancel = nil
	st.scanState = model.ScanState{
		RootID:     rootID,
		Scanning:   false,
		Dirs:       res.Dirs,
		Files:      res.Files,
		Bytes:      res.Bytes,
		StartedAt:  started,
		FinishedAt: now,
		ElapsedMs:  elapsed,
		Reason:     reason,
	}
	if e.wm != nil {
		st.watchDirs = e.wm.count(rootID)
	}
	final := st.scanState
	e.mu.Unlock()

	e.emit("scan:state", final)
	e.emitRootsChanged()
	e.emit("tree:changed", model.TreeChanged{
		RootID: rootID,
		Paths:  []string{rootPath},
		Time:   now,
		Reason: "scan",
	})
}

func (e *Engine) updateScanProgress(st *rootState, p scanner.Progress) {
	e.mu.Lock()
	if st.removed || !st.scanning {
		e.mu.Unlock()
		return
	}
	st.scanState.Dirs = p.Dirs
	st.scanState.Files = p.Files
	st.scanState.Bytes = p.Bytes
	st.scanState.Current = p.Current
	payload := st.scanState
	e.mu.Unlock()
	e.emit("scan:state", payload)
}

func (e *Engine) finishScanCanceled(st *rootState) {
	now := time.Now().UnixMilli()
	e.mu.Lock()
	st.scanning = false
	st.queued = false
	st.scanCancel = nil
	removed := st.removed
	stopping := e.ctx == nil || e.ctx.Err() != nil
	st.scanState.Scanning = false
	st.scanState.FinishedAt = now
	st.scanState.Current = ""
	payload := st.scanState
	e.mu.Unlock()
	if !removed && !stopping {
		e.emit("scan:state", payload)
		e.emitRootsChanged()
	}
}

func (e *Engine) finishScanError(st *rootState, scanErr error, started int64) {
	now := time.Now().UnixMilli()
	missing := errors.Is(scanErr, os.ErrNotExist) || os.IsNotExist(scanErr)
	e.mu.Lock()
	st.scanning = false
	st.queued = false
	st.scanCancel = nil
	if missing {
		st.root.Missing = true
	}
	st.scanState.Scanning = false
	st.scanState.FinishedAt = now
	st.scanState.ElapsedMs = time.Since(time.UnixMilli(started)).Milliseconds()
	st.scanState.Current = ""
	if missing {
		st.scanState.Error = "目录不存在或无法访问"
	} else {
		st.scanState.Error = scanErr.Error()
	}
	payload := st.scanState
	rootID := st.root.ID
	e.mu.Unlock()

	if missing {
		_ = e.st.SetRootMissing(rootID, true)
	}
	e.emit("scan:state", payload)
	e.emitRootsChanged()
}
