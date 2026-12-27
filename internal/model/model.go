package model

// Root 是用户添加到工具里的一个被检索目录。
type Root struct {
	ID         int64  `json:"id"`
	Path       string `json:"path"`
	Name       string `json:"name"`
	AddedAt    int64  `json:"addedAt"`
	LastScanAt int64  `json:"lastScanAt"`
	TotalSize  int64  `json:"totalSize"`
	TotalFiles int64  `json:"totalFiles"`
	TotalDirs  int64  `json:"totalDirs"`
	Missing    bool   `json:"missing"`
}

// RootView 是 Root 加上运行期状态后交给前端的结构。
type RootView struct {
	Root
	Watching    bool   `json:"watching"`
	WatchDirs   int    `json:"watchDirs"`
	Scanning    bool   `json:"scanning"`
	ScanDirs    int64  `json:"scanDirs"`
	ScanFiles   int64  `json:"scanFiles"`
	ScanBytes   int64  `json:"scanBytes"`
	ScanCurrent string `json:"scanCurrent"`
}

// ScanState 是扫描进度事件（scan:state）的载荷。
type ScanState struct {
	RootID     int64  `json:"rootId"`
	Scanning   bool   `json:"scanning"`
	Dirs       int64  `json:"dirs"`
	Files      int64  `json:"files"`
	Bytes      int64  `json:"bytes"`
	Current    string `json:"current"`
	StartedAt  int64  `json:"startedAt"`
	FinishedAt int64  `json:"finishedAt,omitempty"`
	ElapsedMs  int64  `json:"elapsedMs,omitempty"`
	Error      string `json:"error,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

// DirInfo 是缓存中的一个目录节点。
type DirInfo struct {
	RootID      int64  `json:"rootId"`
	Path        string `json:"path"`
	ParentPath  string `json:"parentPath"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	OwnSize     int64  `json:"ownSize"`
	FileCount   int64  `json:"fileCount"`
	DirCount    int64  `json:"dirCount"`
	DirectFiles int64  `json:"directFiles"`
	DirectDirs  int64  `json:"directDirs"`
	Mtime       int64  `json:"mtime"`
	UpdatedAt   int64  `json:"updatedAt"`
}

// FileItem 是缓存中的一个文件节点。
type FileItem struct {
	RootID  int64  `json:"rootId"`
	Path    string `json:"path"`
	DirPath string `json:"dirPath"`
	Name    string `json:"name"`
	Ext     string `json:"ext"`
	Size    int64  `json:"size"`
	Mtime   int64  `json:"mtime"`
}

// Crumb 是面包屑导航中的一级。
type Crumb struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// DirListing 是逐层下钻时的目录详情。
type DirListing struct {
	Root           RootView   `json:"root"`
	Dir            DirInfo    `json:"dir"`
	Exists         bool       `json:"exists"`
	ParentPath     string     `json:"parentPath"`
	Breadcrumbs    []Crumb    `json:"breadcrumbs"`
	Dirs           []DirInfo  `json:"dirs"`
	Files          []FileItem `json:"files"`
	DirsTotal      int64      `json:"dirsTotal"`
	FilesTotal     int64      `json:"filesTotal"`
	DirsTruncated  bool       `json:"dirsTruncated"`
	FilesTruncated bool       `json:"filesTruncated"`
	Scanning       bool       `json:"scanning"`
}

// SearchRequest 是缓存检索请求。
type SearchRequest struct {
	Query     string `json:"query"`
	RootID    int64  `json:"rootId"`
	ScopePath string `json:"scopePath"`
	Kind      string `json:"kind"`
	Sort      string `json:"sort"`
	Limit     int    `json:"limit"`
	Offset    int    `json:"offset"`
}

// SearchItem 是检索结果中的一项（目录或文件）。
type SearchItem struct {
	Kind      string `json:"kind"`
	ID        int64  `json:"id"`
	RootID    int64  `json:"rootId"`
	RootName  string `json:"rootName"`
	RootPath  string `json:"rootPath"`
	Path      string `json:"path"`
	DirPath   string `json:"dirPath"`
	Name      string `json:"name"`
	Ext       string `json:"ext"`
	Size      int64  `json:"size"`
	Mtime     int64  `json:"mtime"`
	FileCount int64  `json:"fileCount"`
	DirCount  int64  `json:"dirCount"`
}

// SearchResult 是检索响应。
type SearchResult struct {
	Items     []SearchItem `json:"items"`
	Total     int          `json:"total"`
	Limit     int          `json:"limit"`
	Offset    int          `json:"offset"`
	ElapsedMs int64        `json:"elapsedMs"`
	Query     string       `json:"query"`
}

// Activity 是实时监听捕获到的一条变更动态。
type Activity struct {
	ID        int64  `json:"id"`
	Time      int64  `json:"time"`
	RootID    int64  `json:"rootId"`
	RootName  string `json:"rootName"`
	Kind      string `json:"kind"`     // created / modified / deleted
	ItemType  string `json:"itemType"` // dir / file
	Path      string `json:"path"`
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	SizeDelta int64  `json:"sizeDelta"`
}

// AppInfo 是应用基础信息。
type AppInfo struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	DataDir   string `json:"dataDir"`
	DBPath    string `json:"dbPath"`
	BuildTime string `json:"buildTime"`
	InitError string `json:"initError,omitempty"`
}

// ActivityBatch 是 activity:new 事件的载荷。
type ActivityBatch struct {
	Count     int    `json:"count"`
	SizeDelta int64  `json:"sizeDelta"`
	RootID    int64  `json:"rootId"`
	RootName  string `json:"rootName"`
	Time      int64  `json:"time"`
}

// TreeChanged 是 tree:changed 事件的载荷。
type TreeChanged struct {
	RootID int64    `json:"rootId"`
	Paths  []string `json:"paths"`
	Time   int64    `json:"time"`
	Reason string   `json:"reason,omitempty"`
}
