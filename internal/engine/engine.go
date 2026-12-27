package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"yourfilesearch/internal/model"
	"yourfilesearch/internal/store"
)

var (
	// ErrAlreadyScanning 表示该根目录正在扫描中。
	ErrAlreadyScanning = errors.New("该目录正在扫描中，请稍候")
	// ErrRootNotFound 表示根目录不存在或已被移除。
	ErrRootNotFound = errors.New("目录不存在或已被移除")
	// ErrEngineStopped 表示引擎尚未启动或已停止。
	ErrEngineStopped = errors.New("应用尚未就绪")
)

// EmitFunc 向前端推送事件（Wails runtime.EventsEmit）。
type EmitFunc func(event string, data any)

type rootState struct {
	root model.Root
	// opMu 串行化该根的缓存写入（整树扫描提交、增量对账、移除）。
	opMu sync.Mutex

	// 以下运行期字段由 Engine.mu 保护。
	removed      bool
	scanning     bool
	queued       bool
	scanCancel   context.CancelFunc
	scanState    model.ScanState
	pending      map[string]string // key: pathKey(dir), value: 实际路径
	pendingFirst time.Time
	pendingLast  time.Time
	reconciling  bool
	watchDirs    int
}

// Engine 是文件检索工具的核心：根目录管理、磁盘扫描与缓存、递归监听与增量统计。
type Engine struct {
	st      *store.Store
	dataDir string
	emitFn  EmitFunc

	ctx    context.Context
	cancel context.CancelFunc

	mu     sync.RWMutex
	states map[int64]*rootState

	scanSem chan struct{}

	fw *fsnotify.Watcher
	wm *watchManager

	loopsWG  sync.WaitGroup
	wg       sync.WaitGroup
	stopOnce sync.Once
	started  bool

	actMu  sync.Mutex
	acts   []model.Activity
	actSeq int64
}

// New 创建引擎（需调用 Start 后开始工作）。
func New(st *store.Store, dataDir string, emit EmitFunc) *Engine {
	if emit == nil {
		emit = func(string, any) {}
	}
	return &Engine{
		st:      st,
		dataDir: cleanDir(dataDir),
		emitFn:  emit,
		states:  make(map[int64]*rootState),
		scanSem: make(chan struct{}, 1),
	}
}

func (e *Engine) emit(event string, data any) {
	if e.emitFn != nil {
		e.emitFn(event, data)
	}
}

// Start 加载已保存的根目录，启动监听循环，并在后台刷新各根目录的缓存。
func (e *Engine) Start() error {
	e.mu.Lock()
	if e.started {
		e.mu.Unlock()
		return nil
	}
	e.ctx, e.cancel = context.WithCancel(context.Background())
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		e.mu.Unlock()
		return fmt.Errorf("初始化文件监听失败：%w", err)
	}
	e.fw = fw
	e.wm = newWatchManager(fw)
	e.started = true
	e.mu.Unlock()

	roots, err := e.st.ListRoots()
	if err != nil {
		return err
	}

	e.mu.Lock()
	for _, r := range roots {
		e.states[r.ID] = &rootState{root: r}
	}
	states := make([]*rootState, 0, len(roots))
	for _, r := range roots {
		states = append(states, e.states[r.ID])
	}
	e.mu.Unlock()

	e.loopsWG.Add(2)
	go e.watchEventLoop()
	go e.tickerLoop()

	for _, st := range states {
		if info, statErr := os.Stat(st.root.Path); statErr != nil || !info.IsDir() {
			_ = e.st.SetRootMissing(st.root.ID, true)
			e.mu.Lock()
			st.root.Missing = true
			e.mu.Unlock()
			continue
		}
		_ = e.startScan(st, "startup")
	}
	if len(roots) > 0 {
		e.emitRootsChanged()
	}
	return nil
}

// Stop 停止监听与所有后台扫描任务。
func (e *Engine) Stop() {
	e.stopOnce.Do(func() {
		e.mu.Lock()
		e.started = false
		if e.cancel != nil {
			e.cancel()
		}
		for _, st := range e.states {
			if st.scanCancel != nil {
				st.scanCancel()
			}
		}
		fw := e.fw
		e.mu.Unlock()
		if fw != nil {
			_ = fw.Close()
		}
		e.loopsWG.Wait()
		e.wg.Wait()
	})
}

// ---------------- 路径工具 ----------------

func cleanDir(p string) string {
	if strings.TrimSpace(p) == "" {
		return ""
	}
	clean := filepath.Clean(p)
	if len(clean) == 2 && clean[1] == ':' {
		clean += string(os.PathSeparator)
	}
	return clean
}

// normPath 规范化用户输入 / 来自前端的路径。
func normPath(raw string) (string, error) {
	p := strings.TrimSpace(raw)
	p = strings.Trim(p, `"`)
	p = strings.TrimSpace(p)
	if p == "" {
		return "", errors.New("路径不能为空")
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("无法解析路径：%v", err)
	}
	return cleanDir(abs), nil
}

func pathKey(p string) string {
	c := filepath.Clean(p)
	if runtime.GOOS == "windows" {
		return strings.ToLower(c)
	}
	return c
}

// isSameOrInside 判断 path 是否等于 root 或位于 root 之下（Windows 忽略大小写）。
func isSameOrInside(path, root string) bool {
	p := filepath.Clean(path)
	r := filepath.Clean(root)
	if strings.EqualFold(p, r) {
		return true
	}
	prefix := strings.TrimSuffix(r, string(os.PathSeparator)) + string(os.PathSeparator)
	return len(p) >= len(prefix) && strings.EqualFold(p[:len(prefix)], prefix)
}

func rootDisplayName(clean string) string {
	if len(clean) == 3 && clean[1] == ':' && os.IsPathSeparator(clean[2]) {
		return strings.ToUpper(clean[:1]) + " 盘"
	}
	base := filepath.Base(clean)
	if base == "" || base == "." || base == string(os.PathSeparator) {
		vol := filepath.VolumeName(clean)
		vol = strings.TrimSuffix(vol, ":")
		if vol != "" {
			return strings.ToUpper(vol) + " 盘"
		}
	}
	return base
}

func (e *Engine) isExcludedPath(p string) bool {
	if e.dataDir == "" {
		return false
	}
	return isSameOrInside(p, e.dataDir)
}

// ---------------- 根目录管理 ----------------

// ListRoots 返回全部根目录及其运行期状态。
func (e *Engine) ListRoots() ([]model.RootView, error) {
	roots, err := e.st.ListRoots()
	if err != nil {
		return nil, err
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]model.RootView, 0, len(roots))
	for _, r := range roots {
		out = append(out, e.viewLocked(r, e.states[r.ID]))
	}
	return out, nil
}

func (e *Engine) viewLocked(r model.Root, st *rootState) model.RootView {
	v := model.RootView{Root: r}
	if st != nil {
		v.Watching = st.watchDirs > 0
		v.WatchDirs = st.watchDirs
		v.Scanning = st.scanning
		v.ScanDirs = st.scanState.Dirs
		v.ScanFiles = st.scanState.Files
		v.ScanBytes = st.scanState.Bytes
		v.ScanCurrent = st.scanState.Current
	}
	return v
}

func (e *Engine) viewByID(id int64) (model.RootView, error) {
	r, err := e.st.GetRoot(id)
	if err != nil {
		if store.IsNoRows(err) {
			return model.RootView{}, ErrRootNotFound
		}
		return model.RootView{}, err
	}
	e.mu.RLock()
	st := e.states[id]
	v := e.viewLocked(r, st)
	e.mu.RUnlock()
	return v, nil
}

func (e *Engine) emitRootsChanged() {
	roots, err := e.ListRoots()
	if err != nil {
		return
	}
	e.emit("roots:changed", roots)
}

// AddRoot 校验并添加一个被检索目录，随后在后台开始扫描并挂上递归监听。
func (e *Engine) AddRoot(rawPath string) (model.RootView, error) {
	p, err := normPath(rawPath)
	if err != nil {
		return model.RootView{}, err
	}
	info, err := os.Stat(p)
	if err != nil {
		if os.IsNotExist(err) {
			return model.RootView{}, fmt.Errorf("目录不存在：%s", p)
		}
		return model.RootView{}, fmt.Errorf("无法访问该目录：%v", err)
	}
	if !info.IsDir() {
		return model.RootView{}, errors.New("所选路径不是文件夹")
	}

	e.mu.RLock()
	for _, st := range e.states {
		if st.removed {
			continue
		}
		existing := st.root.Path
		if strings.EqualFold(p, existing) {
			e.mu.RUnlock()
			return model.RootView{}, fmt.Errorf("该目录已经添加过了：%s", existing)
		}
		if isSameOrInside(p, existing) {
			e.mu.RUnlock()
			return model.RootView{}, fmt.Errorf("该目录已包含在「%s」中，无需重复添加", st.root.Name)
		}
		if isSameOrInside(existing, p) {
			e.mu.RUnlock()
			return model.RootView{}, fmt.Errorf("该目录包含已添加的「%s」，请先移除后再添加", st.root.Name)
		}
	}
	e.mu.RUnlock()

	name := rootDisplayName(p)
	root, err := e.st.InsertRoot(p, name, time.Now().UnixMilli())
	if err != nil {
		return model.RootView{}, fmt.Errorf("保存目录失败：%v", err)
	}
	st := &rootState{root: root}
	e.mu.Lock()
	e.states[root.ID] = st
	e.mu.Unlock()

	_ = e.startScan(st, "initial")
	e.emitRootsChanged()
	return e.viewByID(root.ID)
}

// RemoveRoot 移除根目录及其缓存，并停止对应监听（不会删除磁盘上的任何文件）。
func (e *Engine) RemoveRoot(id int64) error {
	e.mu.Lock()
	st := e.states[id]
	if st == nil {
		e.mu.Unlock()
		return ErrRootNotFound
	}
	st.removed = true
	cancel := st.scanCancel
	if cancel != nil {
		cancel()
	}
	e.mu.Unlock()

	// 等待正在进行的增量对账 / 扫描提交退出，避免移除过程中又有写入。
	st.opMu.Lock()
	st.opMu.Unlock()

	if e.wm != nil {
		e.wm.removeRoot(id)
	}
	err := e.st.DeleteRoot(id)

	e.mu.Lock()
	delete(e.states, id)
	e.mu.Unlock()
	e.emitRootsChanged()
	if err != nil {
		return fmt.Errorf("移除目录失败：%v", err)
	}
	return nil
}

// RescanRoot 手动触发一次完整重扫（后台执行，进度通过事件推送）。
func (e *Engine) RescanRoot(id int64) error {
	e.mu.RLock()
	st := e.states[id]
	e.mu.RUnlock()
	if st == nil {
		return ErrRootNotFound
	}
	return e.startScan(st, "manual")
}

// ---------------- 目录下钻 ----------------

// GetDirectory 返回某个目录的缓存详情（子目录、直接文件、面包屑）。
func (e *Engine) GetDirectory(rootID int64, rawPath string) (model.DirListing, error) {
	e.mu.RLock()
	st := e.states[rootID]
	e.mu.RUnlock()
	if st == nil {
		return model.DirListing{}, ErrRootNotFound
	}
	root, err := e.st.GetRoot(rootID)
	if err != nil {
		if store.IsNoRows(err) {
			return model.DirListing{}, ErrRootNotFound
		}
		return model.DirListing{}, err
	}
	path := root.Path
	if strings.TrimSpace(rawPath) != "" {
		path, err = normPath(rawPath)
		if err != nil {
			return model.DirListing{}, err
		}
	}
	if !isSameOrInside(path, root.Path) {
		return model.DirListing{}, errors.New("该路径不在已添加的目录中")
	}

	listing := model.DirListing{
		Root:        e.viewByIDSafe(rootID),
		Exists:      true,
		Breadcrumbs: []model.Crumb{},
		Dirs:        []model.DirInfo{},
		Files:       []model.FileItem{},
	}
	e.mu.RLock()
	if s := e.states[rootID]; s != nil {
		listing.Scanning = s.scanning
	}
	e.mu.RUnlock()

	dir, err := e.st.GetDir(rootID, path)
	if err != nil {
		if !store.IsNoRows(err) {
			return listing, err
		}
		if !strings.EqualFold(path, root.Path) {
			return listing, errors.New("该目录已不存在，可能已被删除或移动")
		}
		// 根目录尚未完成首次扫描：返回占位信息，前端展示扫描进度。
		listing.Exists = false
		listing.Dir = model.DirInfo{RootID: rootID, Path: root.Path, Name: root.Name}
		listing.Breadcrumbs = []model.Crumb{{Name: root.Name, Path: root.Path}}
		return listing, nil
	}

	listing.Dir = dir
	if !strings.EqualFold(path, root.Path) {
		listing.ParentPath = filepath.Dir(path)
	}
	listing.Breadcrumbs = buildCrumbs(root, path)

	const childLimit = 500
	dirs, err := e.st.ListChildDirs(rootID, path, childLimit)
	if err != nil {
		return listing, err
	}
	files, err := e.st.ListFiles(rootID, path, childLimit)
	if err != nil {
		return listing, err
	}
	listing.Dirs = dirs
	listing.Files = files
	listing.DirsTotal = dir.DirectDirs
	listing.FilesTotal = dir.DirectFiles
	listing.DirsTruncated = dir.DirectDirs > int64(len(dirs))
	listing.FilesTruncated = dir.DirectFiles > int64(len(files))
	return listing, nil
}

func (e *Engine) viewByIDSafe(id int64) model.RootView {
	v, err := e.viewByID(id)
	if err != nil {
		return model.RootView{}
	}
	return v
}

func buildCrumbs(root model.Root, path string) []model.Crumb {
	crumbs := []model.Crumb{{Name: root.Name, Path: root.Path}}
	if strings.EqualFold(path, root.Path) {
		return crumbs
	}
	var chain []model.Crumb
	cur := path
	for !strings.EqualFold(cur, root.Path) {
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		chain = append(chain, model.Crumb{Name: filepath.Base(cur), Path: cur})
		cur = parent
	}
	for i := len(chain) - 1; i >= 0; i-- {
		crumbs = append(crumbs, chain[i])
	}
	return crumbs
}

// ---------------- 检索与动态 ----------------

// Search 在缓存中检索目录与文件。
func (e *Engine) Search(req model.SearchRequest) (model.SearchResult, error) {
	return e.st.Search(req)
}

func (e *Engine) appendActivities(root model.Root, items []model.Activity) []model.Activity {
	if len(items) == 0 {
		return items
	}
	now := time.Now().UnixMilli()
	e.actMu.Lock()
	for i := range items {
		e.actSeq++
		items[i].ID = e.actSeq
		items[i].RootID = root.ID
		items[i].RootName = root.Name
		if items[i].Time == 0 {
			items[i].Time = now
		}
		e.acts = append(e.acts, items[i])
	}
	if len(e.acts) > 500 {
		e.acts = append([]model.Activity(nil), e.acts[len(e.acts)-500:]...)
	}
	e.actMu.Unlock()
	return items
}

// GetActivities 返回最近的变更动态（新 -> 旧）。
func (e *Engine) GetActivities(limit int) []model.Activity {
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	e.actMu.Lock()
	defer e.actMu.Unlock()
	n := len(e.acts)
	if n > limit {
		n = limit
	}
	out := make([]model.Activity, 0, n)
	for i := len(e.acts) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, e.acts[i])
	}
	return out
}

// DataDir 返回被排除在索引外的程序数据目录。
func (e *Engine) DataDir() string { return e.dataDir }

// findRootByPath 找到包含指定路径的根目录状态（根目录之间不允许嵌套）。
func (e *Engine) findRootByPath(p string) *rootState {
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, st := range e.states {
		if st.removed {
			continue
		}
		if isSameOrInside(p, st.root.Path) {
			return st
		}
	}
	return nil
}

// 确保 time 包在无额外使用时也被引用（活动时间）。
var _ = time.Now
