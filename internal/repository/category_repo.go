package repository

import (
	"todolist-go/internal/database"
	"todolist-go/internal/model"
)

type CategoryRepo struct{}

func NewCategoryRepo() *CategoryRepo {
	return &CategoryRepo{}
}

func (r *CategoryRepo) Create(c *model.Category) error {
	return database.DB.Create(c).Error
}

func (r *CategoryRepo) FindByID(id, userID uint) (*model.Category, error) {
	var c model.Category
	err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepo) FindAll(userID uint) ([]model.Category, error) {
	var categories []model.Category
	err := database.DB.Where("user_id = ?", userID).Order("name ASC").Find(&categories).Error
	return categories, err
}

func (r *CategoryRepo) Update(c *model.Category) error {
	return database.DB.Save(c).Error
}

func (r *CategoryRepo) Delete(id, userID uint) error {
	return database.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Category{}).Error
}
