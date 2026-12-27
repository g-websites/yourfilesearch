package engine

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"yourfilesearch/internal/model"
)

type watchEntry struct {
	path   string
	rootID int64
}

// watchManager 维护「目录路径 -> 根目录」的监听集合。
type watchManager struct {
	fw      *fsnotify.Watcher
	mu      sync.Mutex
	entries map[string]watchEntry
}

func newWatchManager(fw *fsnotify.Watcher) *watchManager {
	return &watchManager{fw: fw, entries: make(map[string]watchEntry)}
}

func (w *watchManager) add(rootID int64, path string) error {
	key := pathKey(path)
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.entries[key]; ok {
		return nil
	}
	if err := w.fw.Add(path); err != nil {
		return err
	}
	w.entries[key] = watchEntry{path: path, rootID: rootID}
	return nil
}

func (w *watchManager) removeRoot(rootID int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for k, en := range w.entries {
		if en.rootID == rootID {
			_ = w.fw.Remove(en.path)
			delete(w.entries, k)
		}
	}
}

func (w *watchManager) removeSubtree(prefix string) {
	key := pathKey(prefix)
	prefixKey := strings.TrimSuffix(key, string(os.PathSeparator)) + string(os.PathSeparator)
	w.mu.Lock()
	defer w.mu.Unlock()
	for k, en := range w.entries {
		if k == key || strings.HasPrefix(k, prefixKey) {
			_ = w.fw.Remove(en.path)
			delete(w.entries, k)
		}
	}
}

// retain 只保留本次扫描仍然存在的目录监听（清理已删除目录）。
func (w *watchManager) retain(rootID int64, keep map[string]struct{}) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for k, en := range w.entries {
		if en.rootID != rootID {
			continue
		}
		if _, ok := keep[k]; !ok {
			_ = w.fw.Remove(en.path)
			delete(w.entries, k)
		}
	}
}

func (w *watchManager) count(rootID int64) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := 0
	for _, en := range w.entries {
		if en.rootID == rootID {
			n++
		}
	}
	return n
}

// watchEventLoop 接收 fsnotify 事件并写入对应根目录的待处理队列。
func (e *Engine) watchEventLoop() {
	defer e.loopsWG.Done()
	for {
		select {
		case <-e.ctx.Done():
			return
		case ev, ok := <-e.fw.Events:
			if !ok {
				return
			}
			e.handleWatchEvent(ev)
		case err, ok := <-e.fw.Errors:
			if !ok {
				return
			}
			if err == nil {
				continue
			}
			if errors.Is(err, fsnotify.ErrEventOverflow) {
				log.Printf("[watch] 事件队列溢出，触发全量重扫: %v", err)
				e.rescanAllForOverflow()
			} else {
				log.Printf("[watch] 监听错误: %v", err)
			}
		}
	}
}

func (e *Engine) rescanAllForOverflow() {
	e.mu.RLock()
	states := make([]*rootState, 0, len(e.states))
	for _, st := range e.states {
		states = append(states, st)
	}
	e.mu.RUnlock()
	for _, st := range states {
		_ = e.startScan(st, "overflow")
	}
}

func (e *Engine) handleWatchEvent(ev fsnotify.Event) {
	if ev.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 {
		return
	}
	name := filepath.Clean(ev.Name)
	if e.isExcludedPath(name) {
		return
	}
	st := e.findRootByPath(name)
	if st == nil {
		return
	}
	rootPath := st.root.Path
	var dirty string
	if strings.EqualFold(name, rootPath) {
		dirty = rootPath
	} else {
		dirty = filepath.Dir(name)
	}
	if dirty == "" || e.isExcludedPath(dirty) {
		return
	}
	e.enqueueDirty(st, dirty)
}

func (e *Engine) enqueueDirty(st *rootState, dir string) {
	now := time.Now()
	key := pathKey(dir)
	e.mu.Lock()
	defer e.mu.Unlock()
	if st.removed {
		return
	}
	if st.pending == nil {
		st.pending = make(map[string]string)
		st.pendingFirst = now
	}
	st.pending[key] = dir
	st.pendingLast = now
}

// tickerLoop 负责防抖调度：目录稳定约 300ms（最长等待 1.2s）后执行一次增量对账。
func (e *Engine) tickerLoop() {
	defer e.loopsWG.Done()
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-e.ctx.Done():
			return
		case now := <-ticker.C:
			type job struct {
				st   *rootState
				dirs []string
			}
			var jobs []job
			e.mu.Lock()
			for _, st := range e.states {
				if st.removed || st.scanning || st.reconciling || len(st.pending) == 0 {
					continue
				}
				quiet := now.Sub(st.pendingLast) >= 280*time.Millisecond
				overdue := now.Sub(st.pendingFirst) >= 1200*time.Millisecond
				if !quiet && !overdue {
					continue
				}
				dirs := make([]string, 0, len(st.pending))
				for _, d := range st.pending {
					dirs = append(dirs, d)
				}
				st.pending = nil
				st.pendingFirst = time.Time{}
				st.pendingLast = time.Time{}
				st.reconciling = true
				jobs = append(jobs, job{st: st, dirs: dirs})
			}
			e.mu.Unlock()
			for _, j := range jobs {
				e.wg.Add(1)
				go e.runReconcile(j.st, j.dirs)
			}
		}
	}
}

func pathDepth(p string) int {
	clean := strings.TrimSuffix(filepath.Clean(p), string(os.PathSeparator))
	if clean == "" {
		return 0
	}
	return strings.Count(clean, string(os.PathSeparator))
}

// runReconcile 处理一批脏目录，并把变更汇总后推送给前端。
func (e *Engine) runReconcile(st *rootState, dirs []string) {
	defer e.wg.Done()
	defer func() {
		e.mu.Lock()
		st.reconciling = false
		e.mu.Unlock()
	}()

	// 先处理更深层的目录，再处理其上级。
	sortByDepthDesc(dirs)

	rootID := st.root.ID
	now := time.Now().UnixMilli()
	var changed []string
	var activities []model.Activity
	var totalChanges int
	var totalDelta int64
	rootChanged := false
	rootMissing := false

	for _, dir := range dirs {
		select {
		case <-e.ctx.Done():
			return
		default:
		}
		e.mu.RLock()
		removed := st.removed
		e.mu.RUnlock()
		if removed {
			return
		}
		st.opMu.Lock()
		out, err := e.reconcileDir(st, dir, now)
		st.opMu.Unlock()
		if err != nil {
			log.Printf("[reconcile] %s: %v", dir, err)
			continue
		}
		if out.changed {
			changed = append(changed, dir)
		}
		if out.changeCount > 0 {
			totalChanges += out.changeCount
			totalDelta += out.sizeDelta
			activities = append(activities, out.activities...)
		}
		if out.rootChanged {
			rootChanged = true
			rootMissing = out.rootMissing
		}
	}

	if rootChanged {
		if r, gerr := e.st.GetRoot(rootID); gerr == nil {
			e.mu.Lock()
			st.root.Missing = r.Missing
			e.mu.Unlock()
		} else {
			e.mu.Lock()
			st.root.Missing = rootMissing
			e.mu.Unlock()
		}
	}

	if len(changed) > 0 {
		// 从数据库回读根目录最新汇总，保持运行期状态与缓存一致。
		if r, gerr := e.st.GetRoot(rootID); gerr == nil {
			e.mu.Lock()
			st.root.LastScanAt = r.LastScanAt
			st.root.TotalSize = r.TotalSize
			st.root.TotalFiles = r.TotalFiles
			st.root.TotalDirs = r.TotalDirs
			st.root.Missing = r.Missing
			if e.wm != nil {
				st.watchDirs = e.wm.count(rootID)
			}
			e.mu.Unlock()
		}
		e.emit("tree:changed", model.TreeChanged{
			RootID: rootID,
			Paths:  changed,
			Time:   now,
			Reason: "watch",
		})
	}

	if totalChanges > 0 {
		e.mu.RLock()
		rootName := st.root.Name
		e.mu.RUnlock()
		e.appendActivities(st.root, activities)
		e.emit("activity:new", model.ActivityBatch{
			Count:     totalChanges,
			SizeDelta: totalDelta,
			RootID:    rootID,
			RootName:  rootName,
			Time:      now,
		})
	}

	if len(changed) > 0 || rootChanged {
		e.emitRootsChanged()
	}
}

func sortByDepthDesc(dirs []string) {
	// 插入排序足够小，且避免额外依赖。
	for i := 1; i < len(dirs); i++ {
		for j := i; j > 0 && pathDepth(dirs[j]) > pathDepth(dirs[j-1]); j-- {
			dirs[j], dirs[j-1] = dirs[j-1], dirs[j]
		}
	}
}
