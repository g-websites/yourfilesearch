package store

import (
	"database/sql"
	"strings"
	"time"

	"yourfilesearch/internal/model"
)

const categoryCols = `c.id, c.name, c.created_at, c.updated_at, (SELECT COUNT(1) FROM category_items i WHERE i.category_id = c.id)`

func scanCategory(sc interface {
	Scan(dest ...any) error
}) (model.CategoryView, error) {
	var c model.CategoryView
	err := sc.Scan(&c.ID, &c.Name, &c.CreatedAt, &c.UpdatedAt, &c.ItemCount)
	return c, err
}

// IsUniqueConstraint 判断错误是否来自 UNIQUE 约束冲突。
func IsUniqueConstraint(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "unique constraint") || strings.Contains(s, "constraint failed")
}

// ListCategories 按创建顺序返回全部分类及条目数量。
func (s *Store) ListCategories() ([]model.CategoryView, error) {
	rows, err := s.db.Query(`SELECT ` + categoryCols + ` FROM categories c ORDER BY c.id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.CategoryView, 0)
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetCategory 读取单个分类。
func (s *Store) GetCategory(id int64) (model.CategoryView, error) {
	return scanCategory(s.db.QueryRow(`SELECT `+categoryCols+` FROM categories c WHERE c.id = ?`, id))
}

// CreateCategory 新建分类。
func (s *Store) CreateCategory(name string, now int64) (model.CategoryView, error) {
	s.writeMu.Lock()
	res, err := s.db.Exec(`INSERT INTO categories(name, created_at, updated_at) VALUES(?, ?, ?)`, name, now, now)
	s.writeMu.Unlock()
	if err != nil {
		return model.CategoryView{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.CategoryView{}, err
	}
	return s.GetCategory(id)
}

// RenameCategory 修改分类名称。
func (s *Store) RenameCategory(id int64, name string, now int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.Exec(`UPDATE categories SET name=?, updated_at=? WHERE id=?`, name, now, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// DeleteCategory 删除分类及其条目关联（不会删除磁盘文件）。
func (s *Store) DeleteCategory(id int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.Exec(`DELETE FROM categories WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

const categoryItemCols = `id, category_id, path, name, item_type, added_at`

func scanCategoryItem(sc interface {
	Scan(dest ...any) error
}) (model.CategoryItem, error) {
	var it model.CategoryItem
	err := sc.Scan(&it.ID, &it.CategoryID, &it.Path, &it.Name, &it.ItemType, &it.AddedAt)
	return it, err
}

// ListCategoryItems 按加入顺序返回分类中的条目。
func (s *Store) ListCategoryItems(categoryID int64) ([]model.CategoryItem, error) {
	rows, err := s.db.Query(`SELECT `+categoryItemCols+` FROM category_items WHERE category_id=? ORDER BY id ASC`, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.CategoryItem, 0)
	for rows.Next() {
		it, err := scanCategoryItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// InsertCategoryItem 向分类添加一个条目；重复路径由唯一约束拒绝。
func (s *Store) InsertCategoryItem(categoryID int64, path, name, itemType string, addedAt int64) (model.CategoryItem, error) {
	s.writeMu.Lock()
	res, err := s.db.Exec(`INSERT INTO category_items(category_id, path, name, item_type, added_at) VALUES(?,?,?,?,?)`,
		categoryID, path, name, itemType, addedAt)
	s.writeMu.Unlock()
	if err != nil {
		return model.CategoryItem{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.CategoryItem{}, err
	}
	if _, err := s.db.Exec(`UPDATE categories SET updated_at=? WHERE id=?`, addedAt, categoryID); err != nil {
		return model.CategoryItem{}, err
	}
	return s.GetCategoryItem(categoryID, id)
}

// GetCategoryItem 读取分类中的单个条目。
func (s *Store) GetCategoryItem(categoryID, itemID int64) (model.CategoryItem, error) {
	return scanCategoryItem(s.db.QueryRow(`SELECT `+categoryItemCols+` FROM category_items WHERE category_id=? AND id=?`, categoryID, itemID))
}

// DeleteCategoryItem 从分类移除一个条目关联（不删除磁盘文件）。
func (s *Store) DeleteCategoryItem(categoryID, itemID int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.Exec(`DELETE FROM category_items WHERE category_id=? AND id=?`, categoryID, itemID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	_, _ = s.db.Exec(`UPDATE categories SET updated_at=? WHERE id=?`, time.Now().UnixMilli(), categoryID)
	return nil
}