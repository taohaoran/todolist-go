package repository

import (
	"todolist-go/internal/database"
	"todolist-go/internal/dto"
	"todolist-go/internal/model"

	"gorm.io/gorm"
)

type TodoRepo struct{}

func NewTodoRepo() *TodoRepo {
	return &TodoRepo{}
}

func (r *TodoRepo) Create(t *model.Todo) error {
	return database.DB.Create(t).Error
}

func (r *TodoRepo) FindByID(id, userID uint) (*model.Todo, error) {
	var t model.Todo
	err := database.DB.Preload("Category").
		Where("id = ? AND user_id = ?", id, userID).
		First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TodoRepo) FindAll(userID uint, filter dto.TodoFilter) ([]model.Todo, int64, error) {
	query := database.DB.Model(&model.Todo{}).Where("user_id = ?", userID)

	query = applyFilters(query, filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	query = applySorting(query, filter)
	query = applyPagination(query, filter)

	var todos []model.Todo
	err := query.Preload("Category").Find(&todos).Error
	return todos, total, err
}

func (r *TodoRepo) Update(t *model.Todo) error {
	return database.DB.Save(t).Error
}

func (r *TodoRepo) Delete(id, userID uint) error {
	return database.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Todo{}).Error
}

// CountByCategory returns the number of todos in a given category (for safety check before deletion).
func (r *TodoRepo) CountByCategory(categoryID, userID uint) (int64, error) {
	var count int64
	err := database.DB.Model(&model.Todo{}).
		Where("category_id = ? AND user_id = ?", categoryID, userID).
		Count(&count).Error
	return count, err
}

// --- query builders ---

func applyFilters(query *gorm.DB, f dto.TodoFilter) *gorm.DB {
	if f.Status != "" {
		query = query.Where("status = ?", f.Status)
	}
	if f.Priority != "" {
		query = query.Where("priority = ?", f.Priority)
	}
	if f.CategoryID != nil {
		query = query.Where("category_id = ?", *f.CategoryID)
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		query = query.Where("title LIKE ? OR description LIKE ?", like, like)
	}
	return query
}

func applySorting(query *gorm.DB, f dto.TodoFilter) *gorm.DB {
	allowedSorts := map[string]string{
		"created_at": "created_at",
		"priority":   "priority",
		"due_date":   "due_date",
		"title":      "title",
	}
	col, ok := allowedSorts[f.SortBy]
	if !ok {
		col = "created_at"
	}
	order := "DESC"
	if f.SortOrder == "asc" {
		order = "ASC"
	}
	// custom ordering for priority so "high" > "medium" > "low"
	if col == "priority" {
		return query.Order("CASE priority WHEN 'high' THEN 1 WHEN 'medium' THEN 2 WHEN 'low' THEN 3 END " + order)
	}
	return query.Order(col + " " + order)
}

func applyPagination(query *gorm.DB, f dto.TodoFilter) *gorm.DB {
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 || f.PageSize > 100 {
		f.PageSize = 20
	}
	offset := (f.Page - 1) * f.PageSize
	return query.Offset(offset).Limit(f.PageSize)
}
