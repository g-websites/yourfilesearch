package scanner

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ErrCanceled 表示扫描被调用方取消。
var ErrCanceled = errors.New("scan canceled")

// Options 控制一次磁盘扫描。
type Options struct {
	// Exclude 是需要跳过的目录绝对路径（例如程序自己的数据目录）。
	Exclude []string
	// OnDir 在进入每个目录（读取目录项之前）时回调，便于先挂监听再读取，避免漏事件。
	OnDir func(path string)
	// OnProgress 会以较细的粒度回调累计进度，由调用方自行节流。
	OnProgress func(p Progress)
	// ShouldCancel 返回 true 时尽快中止扫描。
	ShouldCancel func() bool
}

// Progress 是扫描的实时累计进度。
type Progress struct {
	Dirs    int64
	Files   int64
	Bytes   int64
	Current string
}

// File 是扫描得到的一个文件节点。
type File struct {
	Path    string
	DirPath string
	Name    string
	Ext     string
	Size    int64
	Mtime   int64
}

// Node 是扫描得到的目录树节点（含递归汇总）。
type Node struct {
	Path        string
	ParentPath  string
	Name        string
	Size        int64 // 递归总大小（含所有子目录）
	OwnSize     int64 // 直接文件大小
	FileCount   int64 // 递归文件数
	DirCount    int64 // 递归子目录数（不含自身）
	DirectFiles int64
	DirectDirs  int64
	Mtime       int64
	Children    []*Node
	Files       []File
}

// Result 是一次完整扫描的结果。
type Result struct {
	Root    *Node
	Dirs    int64
	Files   int64
	Bytes   int64
	Skipped int64 // 读取失败或无权限而跳过的条目数
}

type walker struct {
	opt     Options
	dirs    int64
	files   int64
	bytes   int64
	skipped int64
}

// Scan 从 rootPath 开始做一次完整的深度优先扫描，并在内存中汇总每一级目录的大小。
func Scan(rootPath string, opt Options) (*Result, error) {
	w := &walker{opt: opt}
	abs, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, err
	}
	abs = normalizeDir(abs)
	root, err := w.scanDir(abs, "", "")
	if err != nil {
		return nil, err
	}
	return &Result{Root: root, Dirs: w.dirs, Files: w.files, Bytes: w.bytes, Skipped: w.skipped}, nil
}

func normalizeDir(p string) string {
	clean := filepath.Clean(p)
	// 保留盘符根目录的尾部分隔符（如 D:\），普通目录去掉末尾分隔符。
	if len(clean) == 2 && clean[1] == ':' {
		clean += string(os.PathSeparator)
	}
	return clean
}

func (w *walker) canceled() bool {
	return w.opt.ShouldCancel != nil && w.opt.ShouldCancel()
}

func (w *walker) excluded(p string) bool {
	for _, ex := range w.opt.Exclude {
		if ex == "" {
			continue
		}
		if sameOrInside(p, ex) {
			return true
		}
	}
	return false
}

func sameOrInside(p, root string) bool {
	if strings.EqualFold(p, root) {
		return true
	}
	prefix := root
	if !strings.HasSuffix(prefix, string(os.PathSeparator)) {
		prefix += string(os.PathSeparator)
	}
	return len(p) >= len(prefix) && strings.EqualFold(p[:len(prefix)], prefix)
}

func (w *walker) progress(current string) {
	if w.opt.OnProgress == nil {
		return
	}
	w.opt.OnProgress(Progress{Dirs: w.dirs, Files: w.files, Bytes: w.bytes, Current: current})
}

func (w *walker) scanDir(dirPath, parentPath, name string) (*Node, error) {
	if w.canceled() {
		return nil, ErrCanceled
	}
	if w.opt.OnDir != nil {
		w.opt.OnDir(dirPath)
	}
	w.dirs++
	if name == "" {
		name = filepath.Base(dirPath)
	}
	node := &Node{
		Path:       dirPath,
		ParentPath: parentPath,
		Name:       name,
	}
	w.progress(dirPath)

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		// 根目录都读不了属于致命错误，子目录无权限则记为 0 继续。
		if parentPath == "" {
			return nil, err
		}
		w.skipped++
		if st, serr := os.Stat(dirPath); serr == nil {
			node.Mtime = st.ModTime().UnixMilli()
		}
		return node, nil
	}

	for i, e := range entries {
		if i%128 == 0 && w.canceled() {
			return nil, ErrCanceled
		}
		childPath := filepath.Join(dirPath, e.Name())
		if w.excluded(childPath) {
			continue
		}
		if e.IsDir() {
			child, cerr := w.scanDir(childPath, dirPath, e.Name())
			if cerr != nil {
				return nil, cerr
			}
			node.Children = append(node.Children, child)
			node.DirectDirs++
			node.DirCount += 1 + child.DirCount
			node.Size += child.Size
			node.FileCount += child.FileCount
			continue
		}
		info, ierr := e.Info()
		if ierr != nil {
			w.skipped++
			continue
		}
		size := info.Size()
		if size < 0 {
			size = 0
		}
		f := File{
			Path:    childPath,
			DirPath: dirPath,
			Name:    e.Name(),
			Ext:     strings.ToLower(strings.TrimPrefix(filepath.Ext(e.Name()), ".")),
			Size:    size,
			Mtime:   info.ModTime().UnixMilli(),
		}
		node.Files = append(node.Files, f)
		node.DirectFiles++
		node.OwnSize += size
		node.Size += size
		node.FileCount++
		w.files++
		w.bytes += size
		if w.files%256 == 0 {
			w.progress(dirPath)
		}
	}
	if st, serr := os.Stat(dirPath); serr == nil {
		node.Mtime = st.ModTime().UnixMilli()
	}
	w.progress(dirPath)
	return node, nil
}

// ScanSubtree 扫描单个目录子树（用于监听发现新目录时补录），并返回以 parentPath 为上级的节点。
func ScanSubtree(dirPath, parentPath string, opt Options) (*Node, error) {
	w := &walker{opt: opt}
	abs, err := filepath.Abs(dirPath)
	if err != nil {
		return nil, err
	}
	abs = normalizeDir(abs)
	return w.scanDir(abs, parentPath, filepath.Base(abs))
}

// ModifyTimeMillis 返回路径的修改时间（毫秒），失败返回 0。
func ModifyTimeMillis(path string) int64 {
	st, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return st.ModTime().UnixMilli()
}

// NowMillis 方便测试与调用方统一时间口径。
func NowMillis() int64 { return time.Now().UnixMilli() }
