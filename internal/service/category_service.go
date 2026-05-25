package service

import (
	"errors"
	"fmt"

	"todolist-go/internal/dto"
	"todolist-go/internal/model"
	"todolist-go/internal/repository"

	"gorm.io/gorm"
)

type CategoryService struct {
	categoryRepo *repository.CategoryRepo
	todoRepo     *repository.TodoRepo
}

func NewCategoryService() *CategoryService {
	return &CategoryService{
		categoryRepo: repository.NewCategoryRepo(),
		todoRepo:     repository.NewTodoRepo(),
	}
}

func (s *CategoryService) Create(userID uint, req dto.CreateCategoryReq) (*model.Category, error) {
	cat := &model.Category{
		UserID: userID,
		Name:   req.Name,
		Color:  req.Color,
	}
	if cat.Color == "" {
		cat.Color = "#6b7280"
	}
	if err := s.categoryRepo.Create(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *CategoryService) List(userID uint) ([]model.Category, error) {
	return s.categoryRepo.FindAll(userID)
}

func (s *CategoryService) Update(id, userID uint, req dto.UpdateCategoryReq) (*model.Category, error) {
	cat, err := s.categoryRepo.FindByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}

	if req.Name != nil {
		cat.Name = *req.Name
	}
	if req.Color != nil {
		cat.Color = *req.Color
	}

	if err := s.categoryRepo.Update(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *CategoryService) Delete(id, userID uint) error {
	if _, err := s.categoryRepo.FindByID(id, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("category not found")
		}
		return err
	}

	count, err := s.todoRepo.CountByCategory(id, userID)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("category has %d todo(s); unlink or delete them first", count)
	}

	return s.categoryRepo.Delete(id, userID)
}
