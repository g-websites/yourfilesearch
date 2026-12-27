package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"yourfilesearch/internal/engine"
	"yourfilesearch/internal/model"
	"yourfilesearch/internal/store"
)

// App 是暴露给 Wails 前端的绑定对象。
type App struct {
	ctx       context.Context
	version   string
	buildTime string

	dataDir string
	dbPath  string
	store   *store.Store
	eng     *engine.Engine
	initErr error
	logFile *os.File
}

// NewApp 在 wails.Run 之前完成数据目录解析与缓存库初始化。
func NewApp(version, buildTime string) *App {
	a := &App{version: version, buildTime: buildTime}
	dataDir, err := resolveDataDir()
	if err != nil {
		a.initErr = fmt.Errorf("解析数据目录失败：%w", err)
		return a
	}
	a.dataDir = dataDir
	a.dbPath = filepath.Join(dataDir, "yourfilesearch.db")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		a.initErr = fmt.Errorf("创建数据目录失败：%w", err)
		return a
	}
	if f, ferr := os.OpenFile(filepath.Join(dataDir, "app.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); ferr == nil {
		a.logFile = f
		log.SetOutput(f)
	}
	st, err := store.Open(a.dbPath)
	if err != nil {
		a.initErr = fmt.Errorf("打开缓存数据库失败：%w", err)
		log.Printf("[init] %v", a.initErr)
		return a
	}
	a.store = st
	a.eng = engine.New(st, dataDir, a.emit)
	return a
}

func (a *App) emit(event string, data any) {
	if a.ctx == nil {
		return
	}
	runtime.EventsEmit(a.ctx, event, data)
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if a.initErr != nil {
		log.Printf("[startup] 初始化失败：%v", a.initErr)
		return
	}
	if err := a.eng.Start(); err != nil {
		a.initErr = err
		log.Printf("[startup] 启动引擎失败：%v", err)
	}
}

func (a *App) shutdown(ctx context.Context) {
	if a.eng != nil {
		a.eng.Stop()
	}
	if a.store != nil {
		_ = a.store.Close()
	}
	if a.logFile != nil {
		_ = a.logFile.Close()
	}
}

func (a *App) readyEngine() (*engine.Engine, error) {
	if a.initErr != nil {
		return nil, a.initErr
	}
	if a.eng == nil {
		return nil, errors.New("应用尚未就绪")
	}
	return a.eng, nil
}

func (a *App) webviewDir() string {
	if a.dataDir == "" {
		return filepath.Join(os.TempDir(), "YourFileSearch", "webview")
	}
	return filepath.Join(a.dataDir, "webview")
}

// GetAppInfo 返回应用名称、版本与数据目录。
func (a *App) GetAppInfo() model.AppInfo {
	info := model.AppInfo{
		Name:      "文件检索工具",
		Version:   a.version,
		DataDir:   a.dataDir,
		DBPath:    a.dbPath,
		BuildTime: a.buildTime,
	}
	if a.initErr != nil {
		info.InitError = a.initErr.Error()
	}
	return info
}

// ChooseDirectory 弹出系统文件夹选择框，只返回路径，不落盘。
func (a *App) ChooseDirectory() (string, error) {
	if a.ctx == nil {
		return "", errors.New("应用尚未就绪")
	}
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                "选择要检索和监听的文件夹",
		CanCreateDirectories: true,
	})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(dir), nil
}

// ListRoots 返回全部已添加目录及其实时状态。
func (a *App) ListRoots() ([]model.RootView, error) {
	eng, err := a.readyEngine()
	if err != nil {
		return nil, err
	}
	return eng.ListRoots()
}

// AddRoot 添加一个指定目录，并在后台开始扫描与监听。
func (a *App) AddRoot(path string) (model.RootView, error) {
	eng, err := a.readyEngine()
	if err != nil {
		return model.RootView{}, err
	}
	return eng.AddRoot(path)
}

// RemoveRoot 移除指定目录的索引与监听（不会删除磁盘文件）。
func (a *App) RemoveRoot(id int64) error {
	eng, err := a.readyEngine()
	if err != nil {
		return err
	}
	return eng.RemoveRoot(id)
}

// RescanRoot 手动触发一次完整重扫。
func (a *App) RescanRoot(id int64) error {
	eng, err := a.readyEngine()
	if err != nil {
		return err
	}
	return eng.RescanRoot(id)
}

// GetDirectory 返回某级目录的缓存详情，用于逐层下钻。
func (a *App) GetDirectory(rootId int64, path string) (model.DirListing, error) {
	eng, err := a.readyEngine()
	if err != nil {
		return model.DirListing{}, err
	}
	return eng.GetDirectory(rootId, path)
}

// Search 在 SQLite 缓存中快速检索文件与文件夹名称。
func (a *App) Search(req model.SearchRequest) (model.SearchResult, error) {
	eng, err := a.readyEngine()
	if err != nil {
		return model.SearchResult{}, err
	}
	return eng.Search(req)
}

// GetActivities 返回实时监听捕获到的最近变更动态。
func (a *App) GetActivities(limit int) ([]model.Activity, error) {
	eng, err := a.readyEngine()
	if err != nil {
		return nil, err
	}
	return eng.GetActivities(limit), nil
}

// ListCategories 返回全部分类。
func (a *App) ListCategories() ([]model.CategoryView, error) {
	eng, err := a.readyEngine()
	if err != nil {
		return nil, err
	}
	return eng.ListCategories()
}

// CreateCategory 新建分类。
func (a *App) CreateCategory(name string) (model.CategoryView, error) {
	eng, err := a.readyEngine()
	if err != nil {
		return model.CategoryView{}, err
	}
	return eng.CreateCategory(name)
}

// RenameCategory 重命名分类。
func (a *App) RenameCategory(id int64, name string) error {
	eng, err := a.readyEngine()
	if err != nil {
		return err
	}
	return eng.RenameCategory(id, name)
}

// DeleteCategory 删除分类（不会删除磁盘文件）。
func (a *App) DeleteCategory(id int64) error {
	eng, err := a.readyEngine()
	if err != nil {
		return err
	}
	return eng.DeleteCategory(id)
}

// ChooseCategoryDirectory 弹出系统文件夹选择框，用于向分类添加目录。
func (a *App) ChooseCategoryDirectory() (string, error) {
	if a.ctx == nil {
		return "", errors.New("应用尚未就绪")
	}
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                "选择要加入分类的文件夹",
		CanCreateDirectories: true,
	})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(dir), nil
}

// ChooseCategoryFile 弹出系统文件选择框，用于向分类添加文件。
func (a *App) ChooseCategoryFile() (string, error) {
	if a.ctx == nil {
		return "", errors.New("应用尚未就绪")
	}
	file, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择要加入分类的文件",
	})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(file), nil
}

// AddCategoryItem 将指定文件或目录加入分类。
func (a *App) AddCategoryItem(categoryID int64, path string) (model.CategoryItem, error) {
	eng, err := a.readyEngine()
	if err != nil {
		return model.CategoryItem{}, err
	}
	return eng.AddCategoryItem(categoryID, path)
}

// RemoveCategoryItem 将条目移出分类（不会删除磁盘文件）。
func (a *App) RemoveCategoryItem(categoryID, itemID int64) error {
	eng, err := a.readyEngine()
	if err != nil {
		return err
	}
	return eng.RemoveCategoryItem(categoryID, itemID)
}

// GetCategoryDetail 返回分类中直接加入的目录/文件条目（不展开目录内部内容）。
func (a *App) GetCategoryDetail(categoryID int64) (model.CategoryDetail, error) {
	eng, err := a.readyEngine()
	if err != nil {
		return model.CategoryDetail{}, err
	}
	return eng.GetCategoryDetail(categoryID)
}

// ClearCategory 清理分类内全部目录条目的内容（保留目录本身）并删除直接添加的文件。
func (a *App) ClearCategory(categoryID int64) (model.CategoryCleanupResult, error) {
	eng, err := a.readyEngine()
	if err != nil {
		return model.CategoryCleanupResult{}, err
	}
	return eng.ClearCategory(categoryID)
}

// OpenInExplorer 在资源管理器中定位并选中目标。
func (a *App) OpenInExplorer(path string, selectItem bool) error {
	p, err := normUserPath(path)
	if err != nil {
		return err
	}
	if _, serr := os.Stat(p); serr != nil {
		return errors.New("路径不存在，可能已被移动或删除")
	}
	return openInExplorerOS(p, selectItem)
}

// OpenPath 用系统默认方式打开文件或文件夹。
func (a *App) OpenPath(path string) error {
	p, err := normUserPath(path)
	if err != nil {
		return err
	}
	info, serr := os.Stat(p)
	if serr != nil {
		return errors.New("路径不存在，可能已被移动或删除")
	}
	return openPathOS(p, info.IsDir())
}

// OpenDataDir 打开程序数据目录，便于查看缓存数据库与日志。
func (a *App) OpenDataDir() error {
	if a.dataDir == "" {
		return errors.New("数据目录不可用")
	}
	return openPathOS(a.dataDir, true)
}

func normUserPath(raw string) (string, error) {
	p := strings.TrimSpace(strings.Trim(raw, `"`))
	if p == "" {
		return "", errors.New("路径不能为空")
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	return filepath.Clean(abs), nil
}
