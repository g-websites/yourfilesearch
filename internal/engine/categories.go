package engine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"yourfilesearch/internal/model"
	"yourfilesearch/internal/store"
)

// ErrCategoryNotFound 表示分类不存在。
var ErrCategoryNotFound = errors.New("分类不存在或已被删除")

// MaxCategoryEntries 是单次分类详情最多展开的目录/文件信息条数。
const MaxCategoryEntries = 5000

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

type categoryWalkNode struct {
	entry    model.CategoryEntry
	children []*categoryWalkNode
}

type categoryWalkStats struct {
	size  int64
	files int64
	dirs  int64
}

type categoryDetailBuilder struct {
	itemID    int64
	limit     int
	scanned   int
	truncated bool
	entries   []model.CategoryEntry
}

func (b *categoryDetailBuilder) build(dir string, depth int) ([]*categoryWalkNode, categoryWalkStats, error) {
	var stats categoryWalkStats
	read, err := os.ReadDir(dir)
	if err != nil {
		return nil, stats, err
	}
	dirNodes := make([]*categoryWalkNode, 0)
	fileNodes := make([]*categoryWalkNode, 0)
	for _, ent := range read {
		if b.scanned >= b.limit {
			b.truncated = true
			break
		}
		b.scanned++
		full := filepath.Join(dir, ent.Name())
		info, ierr := ent.Info()
		if ierr != nil {
			continue
		}
		if ent.IsDir() {
			children, cs, rerr := b.build(full, depth+1)
			if rerr != nil {
				// 子目录不可读时保留占位信息，不中断其他内容展示。
				cs = categoryWalkStats{}
			}
			stats.size += cs.size
			stats.files += cs.files
			stats.dirs += cs.dirs + 1
			node := &categoryWalkNode{
				entry: model.CategoryEntry{
					ItemID:     b.itemID,
					Path:       full,
					ParentPath: dir,
					Name:       ent.Name(),
					Kind:       "dir",
					Size:       cs.size,
					Mtime:      info.ModTime().UnixMilli(),
					Depth:      depth,
					FileCount:  cs.files,
					DirCount:   cs.dirs,
				},
				children: children,
			}
			dirNodes = append(dirNodes, node)
		} else {
			size := info.Size()
			stats.size += size
			stats.files++
			ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(ent.Name())), ".")
			fileNodes = append(fileNodes, &categoryWalkNode{
				entry: model.CategoryEntry{
					ItemID:     b.itemID,
					Path:       full,
					ParentPath: dir,
					Name:       ent.Name(),
					Kind:       "file",
					Ext:        ext,
					Size:       size,
					Mtime:      info.ModTime().UnixMilli(),
					Depth:      depth,
				},
			})
		}
	}
	sort.Slice(dirNodes, func(i, j int) bool {
		a, c := dirNodes[i].entry, dirNodes[j].entry
		if a.Size != c.Size {
			return a.Size > c.Size
		}
		return strings.ToLower(a.Name) < strings.ToLower(c.Name)
	})
	sort.Slice(fileNodes, func(i, j int) bool {
		a, c := fileNodes[i].entry, fileNodes[j].entry
		if a.Size != c.Size {
			return a.Size > c.Size
		}
		return strings.ToLower(a.Name) < strings.ToLower(c.Name)
	})
	return append(dirNodes, fileNodes...), stats, nil
}

func (b *categoryDetailBuilder) flatten(nodes []*categoryWalkNode) {
	for _, n := range nodes {
		if len(b.entries) >= b.limit {
			b.truncated = true
			return
		}
		b.entries = append(b.entries, n.entry)
		if len(n.children) > 0 {
			b.flatten(n.children)
		}
	}
}

// GetCategoryDetail 返回分类条目及其目录下递归展开的全部目录/文件信息。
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
		Entries:  make([]model.CategoryEntry, 0),
	}
	builder := &categoryDetailBuilder{limit: MaxCategoryEntries, entries: detail.Entries}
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
			view.Error = "符号链接不展开"
			detail.Items = append(detail.Items, view)
			continue
		}
		if info.IsDir() {
			builder.itemID = it.ID
			nodes, stats, rerr := builder.build(it.Path, 1)
			if rerr != nil {
				view.Error = rerr.Error()
			}
			view.Size = stats.size
			view.FileCount = stats.files
			view.DirCount = stats.dirs
			if len(nodes) > 0 {
				builder.flatten(nodes)
			}
			detail.TotalSize += stats.size
			detail.TotalFiles += stats.files
			detail.TotalDirs += stats.dirs
		} else {
			view.Size = info.Size()
			view.FileCount = 0
			view.DirCount = 0
			detail.TotalSize += info.Size()
			detail.TotalFiles++
			if len(builder.entries) < builder.limit {
				ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(it.Name)), ".")
				builder.entries = append(builder.entries, model.CategoryEntry{
					ItemID:     it.ID,
					Path:       it.Path,
					ParentPath: filepath.Dir(it.Path),
					Name:       it.Name,
					Kind:       "file",
					Ext:        ext,
					Size:       info.Size(),
					Mtime:      info.ModTime().UnixMilli(),
					Depth:      0,
				})
			} else {
				builder.truncated = true
			}
		}
		detail.Items = append(detail.Items, view)
	}
	detail.Entries = builder.entries
	detail.EntriesTotal = len(detail.Entries)
	detail.Truncated = builder.truncated
	detail.Category.ItemCount = len(detail.Items)
	return detail, nil
}