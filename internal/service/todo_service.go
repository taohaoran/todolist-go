package service

import (
	"errors"

	"todolist-go/internal/dto"
	"todolist-go/internal/model"
	"todolist-go/internal/repository"

	"gorm.io/gorm"
)

type TodoService struct {
	todoRepo *repository.TodoRepo
}

func NewTodoService() *TodoService {
	return &TodoService{todoRepo: repository.NewTodoRepo()}
}

func (s *TodoService) Create(userID uint, req dto.CreateTodoReq) (*model.Todo, error) {
	todo := &model.Todo{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
		Status:      req.Status,
		DueDate:     req.DueDate,
		CategoryID:  req.CategoryID,
	}
	// set defaults for empty fields
	if todo.Priority == "" {
		todo.Priority = "medium"
	}
	if todo.Status == "" {
		todo.Status = "pending"
	}

	if err := s.todoRepo.Create(todo); err != nil {
		return nil, err
	}
	// re-fetch with preloaded category
	return s.todoRepo.FindByID(todo.ID, userID)
}

func (s *TodoService) GetByID(id, userID uint) (*model.Todo, error) {
	todo, err := s.todoRepo.FindByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("todo not found")
		}
		return nil, err
	}
	return todo, nil
}

func (s *TodoService) List(userID uint, filter dto.TodoFilter) (*dto.Paginated, error) {
	todos, total, err := s.todoRepo.FindAll(userID, filter)
	if err != nil {
		return nil, err
	}

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}

	return &dto.Paginated{
		Items: todos,
		Total: total,
		Page:  filter.Page,
		Size:  filter.PageSize,
	}, nil
}

func (s *TodoService) Update(id, userID uint, req dto.UpdateTodoReq) (*model.Todo, error) {
	todo, err := s.todoRepo.FindByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("todo not found")
		}
		return nil, err
	}

	if req.Title != nil {
		todo.Title = *req.Title
	}
	if req.Description != nil {
		todo.Description = *req.Description
	}
	if req.Priority != nil {
		todo.Priority = *req.Priority
	}
	if req.Status != nil {
		todo.Status = *req.Status
	}
	if req.DueDate != nil {
		todo.DueDate = req.DueDate
	}
	if req.CategoryID != nil {
		todo.CategoryID = req.CategoryID
	}

	if err := s.todoRepo.Update(todo); err != nil {
		return nil, err
	}
	return s.todoRepo.FindByID(todo.ID, userID)
}

func (s *TodoService) Delete(id, userID uint) error {
	_, err := s.todoRepo.FindByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("todo not found")
		}
		return err
	}
	return s.todoRepo.Delete(id, userID)
}
