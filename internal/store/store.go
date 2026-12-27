package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"yourfilesearch/internal/model"
	"yourfilesearch/internal/scanner"
)

// Store 封装 SQLite 缓存库。所有写入通过 Write 串行化（WAL 模式下读写互不阻塞）。
type Store struct {
	db      *sql.DB
	writeMu sync.Mutex
}

// MaxActivities 是 SQLite 中变更动态保留的最大条数（始终保留最新记录）。
const MaxActivities = 500

// Tx 是写入事务的薄封装，提供缓存增量更新所需的原子操作。
type Tx struct {
	tx *sql.Tx
}

const schemaSQL = `
CREATE TABLE IF NOT EXISTS roots (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  path TEXT NOT NULL COLLATE NOCASE UNIQUE,
  name TEXT NOT NULL,
  added_at INTEGER NOT NULL,
  last_scan_at INTEGER NOT NULL DEFAULT 0,
  total_size INTEGER NOT NULL DEFAULT 0,
  total_files INTEGER NOT NULL DEFAULT 0,
  total_dirs INTEGER NOT NULL DEFAULT 0,
  missing INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS dirs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  root_id INTEGER NOT NULL REFERENCES roots(id) ON DELETE CASCADE,
  path TEXT NOT NULL COLLATE NOCASE,
  parent_path TEXT NOT NULL COLLATE NOCASE,
  name TEXT NOT NULL COLLATE NOCASE,
  size INTEGER NOT NULL DEFAULT 0,
  own_size INTEGER NOT NULL DEFAULT 0,
  file_count INTEGER NOT NULL DEFAULT 0,
  dir_count INTEGER NOT NULL DEFAULT 0,
  direct_files INTEGER NOT NULL DEFAULT 0,
  direct_dirs INTEGER NOT NULL DEFAULT 0,
  mtime INTEGER NOT NULL DEFAULT 0,
  updated_at INTEGER NOT NULL DEFAULT 0,
  UNIQUE(root_id, path)
);
CREATE INDEX IF NOT EXISTS idx_dirs_parent ON dirs(root_id, parent_path);
CREATE INDEX IF NOT EXISTS idx_dirs_parent_size ON dirs(root_id, parent_path, size DESC, name COLLATE NOCASE);
CREATE INDEX IF NOT EXISTS idx_dirs_size ON dirs(root_id, size DESC);
CREATE INDEX IF NOT EXISTS idx_dirs_name ON dirs(root_id, name COLLATE NOCASE);

CREATE TABLE IF NOT EXISTS files (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  root_id INTEGER NOT NULL REFERENCES roots(id) ON DELETE CASCADE,
  path TEXT NOT NULL COLLATE NOCASE,
  dir_path TEXT NOT NULL COLLATE NOCASE,
  name TEXT NOT NULL COLLATE NOCASE,
  ext TEXT NOT NULL DEFAULT '',
  size INTEGER NOT NULL DEFAULT 0,
  mtime INTEGER NOT NULL DEFAULT 0,
  UNIQUE(root_id, path)
);
CREATE INDEX IF NOT EXISTS idx_files_dir ON files(root_id, dir_path);
CREATE INDEX IF NOT EXISTS idx_files_dir_size ON files(root_id, dir_path, size DESC, name COLLATE NOCASE);
CREATE INDEX IF NOT EXISTS idx_files_name ON files(root_id, name COLLATE NOCASE);
CREATE INDEX IF NOT EXISTS idx_files_size ON files(root_id, size DESC);

CREATE TABLE IF NOT EXISTS activities (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  time INTEGER NOT NULL,
  root_id INTEGER NOT NULL,
  root_name TEXT NOT NULL,
  kind TEXT NOT NULL,
  item_type TEXT NOT NULL,
  path TEXT NOT NULL,
  name TEXT NOT NULL,
  size INTEGER NOT NULL DEFAULT 0,
  size_delta INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_activities_root_time ON activities(time DESC);

CREATE TABLE IF NOT EXISTS categories (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL COLLATE NOCASE UNIQUE,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS category_items (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
  path TEXT NOT NULL COLLATE NOCASE,
  name TEXT NOT NULL,
  item_type TEXT NOT NULL,
  added_at INTEGER NOT NULL,
  UNIQUE(category_id, path)
);
CREATE INDEX IF NOT EXISTS idx_category_items_cat ON category_items(category_id, id);
`

// Open 打开或创建缓存数据库。
func Open(path string) (*Store, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败：%w", err)
	}
	params := "_pragma=" + "busy_timeout(5000)" +
		"&_pragma=" + "journal_mode(WAL)" +
		"&_pragma=" + "synchronous(NORMAL)" +
		"&_pragma=" + "foreign_keys(1)" +
		"&_pragma=" + "temp_store(MEMORY)"
	db, err := sql.Open("sqlite", abs+"?"+params)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("初始化数据库结构失败：%w", err)
	}
	return &Store{db: db}, nil
}

// Close 关闭数据库。
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Write 在一个串行化的写事务中执行 fn。
func (s *Store) Write(fn func(tx *Tx) error) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()
	if err := fn(&Tx{tx: tx}); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// ---------------- Roots ----------------

func scanRoot(sc interface {
	Scan(dest ...any) error
}) (model.Root, error) {
	var r model.Root
	var missing int
	err := sc.Scan(&r.ID, &r.Path, &r.Name, &r.AddedAt, &r.LastScanAt, &r.TotalSize, &r.TotalFiles, &r.TotalDirs, &missing)
	r.Missing = missing != 0
	return r, err
}

const rootCols = `id, path, name, added_at, last_scan_at, total_size, total_files, total_dirs, missing`

func (s *Store) ListRoots() ([]model.Root, error) {
	rows, err := s.db.Query(`SELECT ` + rootCols + ` FROM roots ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Root, 0)
	for rows.Next() {
		r, err := scanRoot(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) GetRoot(id int64) (model.Root, error) {
	return scanRoot(s.db.QueryRow(`SELECT `+rootCols+` FROM roots WHERE id = ?`, id))
}

func (s *Store) GetRootByPath(path string) (model.Root, error) {
	return scanRoot(s.db.QueryRow(`SELECT `+rootCols+` FROM roots WHERE path = ?`, path))
}

func (s *Store) InsertRoot(path, name string, addedAt int64) (model.Root, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.Exec(`INSERT INTO roots(path, name, added_at) VALUES(?, ?, ?)`, path, name, addedAt)
	if err != nil {
		return model.Root{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.Root{}, err
	}
	return s.GetRoot(id)
}

func (s *Store) DeleteRoot(id int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.db.Exec(`DELETE FROM roots WHERE id = ?`, id)
	return err
}

func (s *Store) UpdateRootScan(rootID, scannedAt, totalSize, totalFiles, totalDirs int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.db.Exec(`UPDATE roots SET last_scan_at=?, total_size=?, total_files=?, total_dirs=?, missing=0 WHERE id=?`,
		scannedAt, totalSize, totalFiles, totalDirs, rootID)
	return err
}

func (s *Store) SetRootMissing(rootID int64, missing bool) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	m := 0
	if missing {
		m = 1
	}
	_, err := s.db.Exec(`UPDATE roots SET missing=? WHERE id=?`, m, rootID)
	return err
}

// ---------------- Activities 变更动态 ----------------

const activityCols = `id, time, root_id, root_name, kind, item_type, path, name, size, size_delta`

func scanActivity(sc interface {
	Scan(dest ...any) error
}) (model.Activity, error) {
	var a model.Activity
	err := sc.Scan(&a.ID, &a.Time, &a.RootID, &a.RootName, &a.Kind, &a.ItemType, &a.Path, &a.Name, &a.Size, &a.SizeDelta)
	return a, err
}

// AddActivities 追加变更动态并裁剪为仅保留最新的 MaxActivities 条。
func (s *Store) AddActivities(items []model.Activity) error {
	if len(items) == 0 {
		return nil
	}
	return s.Write(func(tx *Tx) error {
		stmt, err := tx.tx.Prepare(`INSERT INTO activities(time, root_id, root_name, kind, item_type, path, name, size, size_delta) VALUES(?,?,?,?,?,?,?,?,?)`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, a := range items {
			if _, err := stmt.Exec(a.Time, a.RootID, a.RootName, a.Kind, a.ItemType, a.Path, a.Name, a.Size, a.SizeDelta); err != nil {
				return err
			}
		}
		_, err = tx.tx.Exec(`DELETE FROM activities WHERE id <= COALESCE((SELECT id FROM activities ORDER BY id DESC LIMIT 1 OFFSET ?), 0)`, MaxActivities)
		return err
	})
}

// ListActivities 按时间倒序（新 -> 旧，同一时间按写入顺序）读取最近的变更动态。
func (s *Store) ListActivities(limit int) ([]model.Activity, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > MaxActivities {
		limit = MaxActivities
	}
	rows, err := s.db.Query(`SELECT `+activityCols+` FROM activities ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Activity, 0)
	for rows.Next() {
		a, err := scanActivity(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// ---------------- Dirs / Files 查询 ----------------

const dirCols = `root_id, path, parent_path, name, size, own_size, file_count, dir_count, direct_files, direct_dirs, mtime, updated_at`

func scanDirRow(sc interface {
	Scan(dest ...any) error
}) (model.DirInfo, error) {
	var d model.DirInfo
	err := sc.Scan(&d.RootID, &d.Path, &d.ParentPath, &d.Name, &d.Size, &d.OwnSize, &d.FileCount, &d.DirCount,
		&d.DirectFiles, &d.DirectDirs, &d.Mtime, &d.UpdatedAt)
	return d, err
}

const fileCols = `root_id, path, dir_path, name, ext, size, mtime`

func scanFileRow(sc interface {
	Scan(dest ...any) error
}) (model.FileItem, error) {
	var f model.FileItem
	err := sc.Scan(&f.RootID, &f.Path, &f.DirPath, &f.Name, &f.Ext, &f.Size, &f.Mtime)
	return f, err
}

// GetDir 读取单个目录缓存。
func (s *Store) GetDir(rootID int64, path string) (model.DirInfo, error) {
	row := s.db.QueryRow(`SELECT `+dirCols+` FROM dirs WHERE root_id=? AND path=?`, rootID, path)
	return scanDirRow(row)
}

// ListChildDirs 按占用大小倒序列出直接子目录（限制条数）。
func (s *Store) ListChildDirs(rootID int64, parentPath string, limit int) ([]model.DirInfo, error) {
	if limit <= 0 {
		limit = 500
	}
	rows, err := s.db.Query(`SELECT `+dirCols+` FROM dirs WHERE root_id=? AND parent_path=? ORDER BY size DESC, name COLLATE NOCASE ASC LIMIT ?`,
		rootID, parentPath, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.DirInfo, 0)
	for rows.Next() {
		d, err := scanDirRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// ListAllChildDirs 列出全部直接子目录（增量对账使用，不限制条数）。
func (s *Store) ListAllChildDirs(rootID int64, parentPath string) ([]model.DirInfo, error) {
	rows, err := s.db.Query(`SELECT `+dirCols+` FROM dirs WHERE root_id=? AND parent_path=?`, rootID, parentPath)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.DirInfo, 0)
	for rows.Next() {
		d, err := scanDirRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// ListFiles 按大小倒序列出目录下的直接文件（限制条数）。
func (s *Store) ListFiles(rootID int64, dirPath string, limit int) ([]model.FileItem, error) {
	if limit <= 0 {
		limit = 500
	}
	rows, err := s.db.Query(`SELECT `+fileCols+` FROM files WHERE root_id=? AND dir_path=? ORDER BY size DESC, name COLLATE NOCASE ASC LIMIT ?`,
		rootID, dirPath, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.FileItem, 0)
	for rows.Next() {
		f, err := scanFileRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// ListAllFilesInDir 列出目录下全部直接文件（增量对账使用，不限制条数）。
func (s *Store) ListAllFilesInDir(rootID int64, dirPath string) ([]model.FileItem, error) {
	rows, err := s.db.Query(`SELECT `+fileCols+` FROM files WHERE root_id=? AND dir_path=?`, rootID, dirPath)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.FileItem, 0)
	for rows.Next() {
		f, err := scanFileRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// ---------------- 快照写入 ----------------

// ReplaceRootSnapshot 用一次完整扫描的结果整体替换该根的缓存。
func (s *Store) ReplaceRootSnapshot(rootID int64, rootNode *scanner.Node, scannedAt int64) error {
	return s.Write(func(tx *Tx) error {
		if _, err := tx.tx.Exec(`DELETE FROM files WHERE root_id=?`, rootID); err != nil {
			return err
		}
		if _, err := tx.tx.Exec(`DELETE FROM dirs WHERE root_id=?`, rootID); err != nil {
			return err
		}
		dirStmt, err := tx.tx.Prepare(`INSERT INTO dirs(root_id, path, parent_path, name, size, own_size, file_count, dir_count, direct_files, direct_dirs, mtime, updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`)
		if err != nil {
			return err
		}
		defer dirStmt.Close()
		fileStmt, err := tx.tx.Prepare(`INSERT INTO files(root_id, path, dir_path, name, ext, size, mtime) VALUES(?,?,?,?,?,?,?)`)
		if err != nil {
			return err
		}
		defer fileStmt.Close()
		var walk func(n *scanner.Node) error
		walk = func(n *scanner.Node) error {
			if _, err := dirStmt.Exec(rootID, n.Path, n.ParentPath, n.Name, n.Size, n.OwnSize, n.FileCount, n.DirCount, n.DirectFiles, n.DirectDirs, n.Mtime, scannedAt); err != nil {
				return err
			}
			for _, f := range n.Files {
				if _, err := fileStmt.Exec(rootID, f.Path, f.DirPath, f.Name, f.Ext, f.Size, f.Mtime); err != nil {
					return err
				}
			}
			for _, c := range n.Children {
				if err := walk(c); err != nil {
					return err
				}
			}
			return nil
		}
		if err := walk(rootNode); err != nil {
			return err
		}
		_, err = tx.tx.Exec(`UPDATE roots SET last_scan_at=?, total_size=?, total_files=?, total_dirs=?, missing=0 WHERE id=?`,
			scannedAt, rootNode.Size, rootNode.FileCount, rootNode.DirCount+1, rootID)
		return err
	})
}

// InsertSubtree 将新发现的目录子树写入缓存（目录及其内部所有文件）。
func (tx *Tx) InsertSubtree(rootID int64, rootNode *scanner.Node, updatedAt int64) error {
	dirStmt, err := tx.tx.Prepare(`INSERT INTO dirs(root_id, path, parent_path, name, size, own_size, file_count, dir_count, direct_files, direct_dirs, mtime, updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer dirStmt.Close()
	fileStmt, err := tx.tx.Prepare(`INSERT INTO files(root_id, path, dir_path, name, ext, size, mtime) VALUES(?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer fileStmt.Close()
	var walk func(n *scanner.Node) error
	walk = func(n *scanner.Node) error {
		if _, err := dirStmt.Exec(rootID, n.Path, n.ParentPath, n.Name, n.Size, n.OwnSize, n.FileCount, n.DirCount, n.DirectFiles, n.DirectDirs, n.Mtime, updatedAt); err != nil {
			return err
		}
		for _, f := range n.Files {
			if _, err := fileStmt.Exec(rootID, f.Path, f.DirPath, f.Name, f.Ext, f.Size, f.Mtime); err != nil {
				return err
			}
		}
		for _, c := range n.Children {
			if err := walk(c); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(rootNode)
}

// InsertFile 新增一个直接文件。
func (tx *Tx) InsertFile(rootID int64, f model.FileItem) error {
	_, err := tx.tx.Exec(`INSERT INTO files(root_id, path, dir_path, name, ext, size, mtime) VALUES(?,?,?,?,?,?,?)`,
		rootID, f.Path, f.DirPath, f.Name, f.Ext, f.Size, f.Mtime)
	return err
}

// UpdateFile 更新一个直接文件的大小与修改时间。
func (tx *Tx) UpdateFile(rootID int64, f model.FileItem) error {
	_, err := tx.tx.Exec(`UPDATE files SET size=?, mtime=? WHERE root_id=? AND path=?`, f.Size, f.Mtime, rootID, f.Path)
	return err
}

// DeleteFile 删除一个文件缓存。
func (tx *Tx) DeleteFile(rootID int64, path string) error {
	_, err := tx.tx.Exec(`DELETE FROM files WHERE root_id=? AND path=?`, rootID, path)
	return err
}

// DeleteSubtree 删除以 path 为根的目录子树缓存（不含对上级统计的调整）。
func (tx *Tx) DeleteSubtree(rootID int64, path string) error {
	prefix := path
	if !strings.HasSuffix(prefix, string(os.PathSeparator)) {
		prefix += string(os.PathSeparator)
	}
	like := escapeLike(prefix) + "%"
	if _, err := tx.tx.Exec(`DELETE FROM files WHERE root_id=? AND (dir_path=? OR dir_path LIKE ? ESCAPE '!')`, rootID, path, like); err != nil {
		return err
	}
	_, err := tx.tx.Exec(`DELETE FROM dirs WHERE root_id=? AND (path=? OR path LIKE ? ESCAPE '!')`, rootID, path, like)
	return err
}

// UpdateDirReconcile 用增量计算后的绝对值更新一个目录节点。
func (tx *Tx) UpdateDirReconcile(d model.DirInfo) error {
	_, err := tx.tx.Exec(`UPDATE dirs SET size=?, own_size=?, file_count=?, dir_count=?, direct_files=?, direct_dirs=?, mtime=?, updated_at=? WHERE root_id=? AND path=?`,
		d.Size, d.OwnSize, d.FileCount, d.DirCount, d.DirectFiles, d.DirectDirs, d.Mtime, d.UpdatedAt, d.RootID, d.Path)
	return err
}

// AdjustDirTotals 调整某个目录行的汇总值与直接子目录数（父目录增删子目录时使用）。
func (tx *Tx) AdjustDirTotals(rootID int64, path string, dSize, dFiles, dDirs, directDirs int64, updatedAt int64) error {
	_, err := tx.tx.Exec(`UPDATE dirs SET size=size+?, file_count=file_count+?, dir_count=dir_count+?, direct_dirs=direct_dirs+?, updated_at=? WHERE root_id=? AND path=?`,
		dSize, dFiles, dDirs, directDirs, updatedAt, rootID, path)
	return err
}

// AddDirAggregate 把增量累加到某个目录（不含直接子目录数）。
func (tx *Tx) AddDirAggregate(rootID int64, path string, dSize, dFiles, dDirs, updatedAt int64) error {
	_, err := tx.tx.Exec(`UPDATE dirs SET size=size+?, file_count=file_count+?, dir_count=dir_count+?, updated_at=? WHERE root_id=? AND path=?`,
		dSize, dFiles, dDirs, updatedAt, rootID, path)
	return err
}

// AddRootTotals 把增量累加到 roots 汇总。
func (tx *Tx) AddRootTotals(rootID, dSize, dFiles, dDirs int64) error {
	_, err := tx.tx.Exec(`UPDATE roots SET total_size=total_size+?, total_files=total_files+?, total_dirs=total_dirs+? WHERE id=?`,
		dSize, dFiles, dDirs, rootID)
	return err
}

// ---------------- 搜索 ----------------

func escapeLike(s string) string {
	return strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(s)
}

// Search 在 SQLite 缓存中按名称检索目录与文件。
func (s *Store) Search(req model.SearchRequest) (model.SearchResult, error) {
	start := time.Now()
	q := strings.TrimSpace(req.Query)
	limit := req.Limit
	if limit <= 0 {
		limit = 200
	}
	if limit > 500 {
		limit = 500
	}
	offset := req.Offset
	if offset < 0 {
		offset = 0
	}
	res := model.SearchResult{Items: make([]model.SearchItem, 0), Query: q, Limit: limit, Offset: offset, Total: 0}
	if q == "" {
		res.ElapsedMs = time.Since(start).Milliseconds()
		return res, nil
	}

	kind := strings.ToLower(strings.TrimSpace(req.Kind))
	if kind != "dir" && kind != "file" {
		kind = "all"
	}
	pattern := "%" + escapeLike(q) + "%"
	scopePath := strings.TrimSpace(req.ScopePath)
	scopeLike := ""
	if scopePath != "" {
		prefix := scopePath
		if !strings.HasSuffix(prefix, string(os.PathSeparator)) {
			prefix += string(os.PathSeparator)
		}
		scopeLike = escapeLike(prefix) + "%"
	}

	var parts []string
	var args []any

	if kind == "all" || kind == "dir" {
		part := `SELECT 'dir' AS kind, d.id AS id, d.root_id AS root_id, r.name AS root_name, r.path AS root_path,
			d.path AS path, d.parent_path AS dir_path, d.name AS name, '' AS ext, d.size AS size, d.mtime AS mtime,
			d.file_count AS file_count, d.dir_count AS dir_count
			FROM dirs d JOIN roots r ON r.id = d.root_id
			WHERE d.parent_path <> '' AND d.name LIKE ? ESCAPE '!'`
		partArgs := []any{pattern}
		if req.RootID > 0 {
			part += ` AND d.root_id = ?`
			partArgs = append(partArgs, req.RootID)
		}
		if scopePath != "" {
			part += ` AND d.path LIKE ? ESCAPE '!'`
			partArgs = append(partArgs, scopeLike)
		}
		parts = append(parts, part)
		args = append(args, partArgs...)
	}
	if kind == "all" || kind == "file" {
		part := `SELECT 'file' AS kind, f.id AS id, f.root_id AS root_id, r.name AS root_name, r.path AS root_path,
			f.path AS path, f.dir_path AS dir_path, f.name AS name, f.ext AS ext, f.size AS size, f.mtime AS mtime,
			0 AS file_count, 0 AS dir_count
			FROM files f JOIN roots r ON r.id = f.root_id
			WHERE f.name LIKE ? ESCAPE '!'`
		partArgs := []any{pattern}
		if req.RootID > 0 {
			part += ` AND f.root_id = ?`
			partArgs = append(partArgs, req.RootID)
		}
		if scopePath != "" {
			part += ` AND (f.dir_path = ? OR f.dir_path LIKE ? ESCAPE '!')`
			partArgs = append(partArgs, scopePath, scopeLike)
		}
		parts = append(parts, part)
		args = append(args, partArgs...)
	}

	union := strings.Join(parts, " UNION ALL ")

	// 总数
	countSQL := `SELECT COUNT(*) FROM (` + union + `)`
	var total int
	if err := s.db.QueryRow(countSQL, args...).Scan(&total); err != nil {
		return res, err
	}
	res.Total = total

	order := "size DESC, name COLLATE NOCASE ASC, path COLLATE NOCASE ASC"
	switch strings.ToLower(strings.TrimSpace(req.Sort)) {
	case "name":
		order = "name COLLATE NOCASE ASC, size DESC, path COLLATE NOCASE ASC"
	case "mtime":
		order = "mtime DESC, size DESC, path COLLATE NOCASE ASC"
	}

	listSQL := `SELECT kind, id, root_id, root_name, root_path, path, dir_path, name, ext, size, mtime, file_count, dir_count FROM (` + union + `) ORDER BY ` + order + ` LIMIT ? OFFSET ?`
	listArgs := append(append([]any{}, args...), limit, offset)
	rows, err := s.db.Query(listSQL, listArgs...)
	if err != nil {
		return res, err
	}
	defer rows.Close()
	for rows.Next() {
		var it model.SearchItem
		if err := rows.Scan(&it.Kind, &it.ID, &it.RootID, &it.RootName, &it.RootPath, &it.Path, &it.DirPath,
			&it.Name, &it.Ext, &it.Size, &it.Mtime, &it.FileCount, &it.DirCount); err != nil {
			return res, err
		}
		res.Items = append(res.Items, it)
	}
	if err := rows.Err(); err != nil {
		return res, err
	}
	res.ElapsedMs = time.Since(start).Milliseconds()
	return res, nil
}

// IsNoRows 判断是否为未找到记录。
func IsNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
