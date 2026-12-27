package engine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"yourfilesearch/internal/model"
	"yourfilesearch/internal/store"
)

// ErrCategoryNotFound 表示分类不存在。
var ErrCategoryNotFound = errors.New("分类不存在或已被删除")

func cleanCategoryName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", errors.New("分类名称不能为空")
	}
	if utf8.RuneCountInString(name) > 40 {
		return "", errors.New("分类名称不能超过 40 个字符")
	}
	return name, nil
}

// ListCategories 返回全部分类。
func (e *Engine) ListCategories() ([]model.CategoryView, error) {
	return e.st.ListCategories()
}

// CreateCategory 新建分类。
func (e *Engine) CreateCategory(rawName string) (model.CategoryView, error) {
	name, err := cleanCategoryName(rawName)
	if err != nil {
		return model.CategoryView{}, err
	}
	c, err := e.st.CreateCategory(name, time.Now().UnixMilli())
	if err != nil {
		if store.IsUniqueConstraint(err) {
			return model.CategoryView{}, fmt.Errorf("分类「%s」已存在", name)
		}
		return model.CategoryView{}, fmt.Errorf("创建分类失败：%v", err)
	}
	return c, nil
}

// RenameCategory 重命名分类。
func (e *Engine) RenameCategory(id int64, rawName string) error {
	name, err := cleanCategoryName(rawName)
	if err != nil {
		return err
	}
	if err := e.st.RenameCategory(id, name, time.Now().UnixMilli()); err != nil {
		if store.IsNoRows(err) {
			return ErrCategoryNotFound
		}
		if store.IsUniqueConstraint(err) {
			return fmt.Errorf("分类「%s」已存在", name)
		}
		return fmt.Errorf("重命名分类失败：%v", err)
	}
	return nil
}

// DeleteCategory 删除分类及其条目关联（不会删除磁盘上的文件）。
func (e *Engine) DeleteCategory(id int64) error {
	if err := e.st.DeleteCategory(id); err != nil {
		if store.IsNoRows(err) {
			return ErrCategoryNotFound
		}
		return fmt.Errorf("删除分类失败：%v", err)
	}
	return nil
}

// AddCategoryItem 将指定文件或目录加入分类。
func (e *Engine) AddCategoryItem(categoryID int64, rawPath string) (model.CategoryItem, error) {
	if _, err := e.st.GetCategory(categoryID); err != nil {
		if store.IsNoRows(err) {
			return model.CategoryItem{}, ErrCategoryNotFound
		}
		return model.CategoryItem{}, err
	}
	p, err := normPath(rawPath)
	if err != nil {
		return model.CategoryItem{}, err
	}
	info, err := os.Lstat(p)
	if err != nil {
		if os.IsNotExist(err) {
			return model.CategoryItem{}, fmt.Errorf("路径不存在：%s", p)
		}
		return model.CategoryItem{}, fmt.Errorf("无法访问该路径：%v", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return model.CategoryItem{}, errors.New("暂不支持将符号链接加入分类")
	}
	itemType := "file"
	name := filepath.Base(p)
	if info.IsDir() {
		itemType = "dir"
		name = rootDisplayName(p)
	}

	existing, err := e.st.ListCategoryItems(categoryID)
	if err != nil {
		return model.CategoryItem{}, err
	}
	for _, it := range existing {
		if strings.EqualFold(filepath.Clean(it.Path), filepath.Clean(p)) {
			return model.CategoryItem{}, errors.New("该路径已在当前分类中")
		}
		if isSameOrInside(p, it.Path) {
			return model.CategoryItem{}, fmt.Errorf("该路径已包含在分类条目「%s」中", it.Name)
		}
		if isSameOrInside(it.Path, p) {
			return model.CategoryItem{}, fmt.Errorf("所选目录包含当前分类中已有的「%s」，为避免清理冲突暂不支持嵌套加入", it.Name)
		}
	}
	it, err := e.st.InsertCategoryItem(categoryID, p, name, itemType, time.Now().UnixMilli())
	if err != nil {
		if store.IsUniqueConstraint(err) {
			return model.CategoryItem{}, errors.New("该路径已在当前分类中")
		}
		return model.CategoryItem{}, fmt.Errorf("加入分类失败：%v", err)
	}
	return it, nil
}

// RemoveCategoryItem 将条目移出分类（不会删除磁盘文件）。
func (e *Engine) RemoveCategoryItem(categoryID, itemID int64) error {
	if err := e.st.DeleteCategoryItem(categoryID, itemID); err != nil {
		if store.IsNoRows(err) {
			return errors.New("分类条目不存在或已被移除")
		}
		return fmt.Errorf("移出分类失败：%v", err)
	}
	return nil
}

// cachedCategoryDirSize 优先从已监听检索目录的扫描缓存中读取目录占用大小。
// 命中条件是该目录位于某个已添加检索根目录之下且缓存中存在对应目录节点。
func (e *Engine) cachedCategoryDirSize(p string) (int64, bool) {
	type candidate struct {
		rootID int64
	}
	e.mu.RLock()
	candidates := make([]candidate, 0, 1)
	for _, st := range e.states {
		if st == nil || st.removed {
			continue
		}
		if isSameOrInside(p, st.root.Path) {
			candidates = append(candidates, candidate{rootID: st.root.ID})
		}
	}
	e.mu.RUnlock()
	for _, c := range candidates {
		dir, err := e.st.GetDir(c.rootID, p)
		if err == nil {
			return dir.Size, true
		}
	}
	return 0, false
}

// categoryDirDiskUsage 在未命中检索缓存时兜底统计目录下所有文件大小（不跟随符号链接）。
func categoryDirDiskUsage(dir string) (int64, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, ent := range entries {
		if ent.Type()&os.ModeSymlink != 0 {
			continue
		}
		full := filepath.Join(dir, ent.Name())
		if ent.IsDir() {
			sub, serr := categoryDirDiskUsage(full)
			if serr == nil {
				total += sub
			}
			continue
		}
		info, ierr := ent.Info()
		if ierr != nil || info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if info.IsDir() {
			sub, serr := categoryDirDiskUsage(full)
			if serr == nil {
				total += sub
			}
			continue
		}
		if info.Size() > 0 {
			total += info.Size()
		}
	}
	return total, nil
}

// GetCategoryDetail 返回分类中直接加入的目录/文件条目。
// 分类只维护指定条目本身：不展开目录内部的子目录与文件列表；
// 目录条目会展示占用大小，优先读取已监听检索目录的缓存统计。
func (e *Engine) GetCategoryDetail(categoryID int64) (model.CategoryDetail, error) {
	cat, err := e.st.GetCategory(categoryID)
	if err != nil {
		if store.IsNoRows(err) {
			return model.CategoryDetail{}, ErrCategoryNotFound
		}
		return model.CategoryDetail{}, err
	}
	rawItems, err := e.st.ListCategoryItems(categoryID)
	if err != nil {
		return model.CategoryDetail{}, err
	}
	detail := model.CategoryDetail{
		Category: cat,
		Items:    make([]model.CategoryItemView, 0, len(rawItems)),
	}
	for _, it := range rawItems {
		view := model.CategoryItemView{CategoryItem: it}
		info, lerr := os.Lstat(it.Path)
		if lerr != nil {
			if !os.IsNotExist(lerr) {
				view.Error = lerr.Error()
			}
			detail.Items = append(detail.Items, view)
			continue
		}
		view.Exists = true
		view.Mtime = info.ModTime().UnixMilli()
		if info.Mode()&os.ModeSymlink != 0 {
			view.Error = "符号链接不支持"
			detail.Items = append(detail.Items, view)
			continue
		}
		if it.ItemType == "dir" {
			if !info.IsDir() {
				view.Error = "路径已变为文件"
				detail.Items = append(detail.Items, view)
				continue
			}
			// 目录条目只展示占用大小，不展开内部子目录与文件列表。
			detail.TotalDirs++
			if size, ok := e.cachedCategoryDirSize(it.Path); ok {
				view.Size = size
				detail.TotalSize += size
			} else if size, uerr := categoryDirDiskUsage(it.Path); uerr != nil {
				view.Error = "无法统计目录大小：" + uerr.Error()
			} else {
				view.Size = size
				detail.TotalSize += size
			}
		} else {
			if info.IsDir() {
				view.Error = "路径已变为目录"
				detail.Items = append(detail.Items, view)
				continue
			}
			view.Size = info.Size()
			detail.TotalFiles++
			detail.TotalSize += info.Size()
		}
		detail.Items = append(detail.Items, view)
	}
	detail.Category.ItemCount = len(detail.Items)
	return detail, nil
}
