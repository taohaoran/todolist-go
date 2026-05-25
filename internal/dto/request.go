package dto

import "time"

// --- Auth ---

type RegisterReq struct {
	Username string `json:"username" binding:"required,min=2,max=64"`
	Password string `json:"password" binding:"required,min=6,max=128"`
}

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// --- Todo ---

type CreateTodoReq struct {
	Title       string     `json:"title" binding:"required,min=1,max=256"`
	Description string     `json:"description"`
	Priority    string     `json:"priority" binding:"omitempty,oneof=low medium high"`
	Status      string     `json:"status" binding:"omitempty,oneof=pending in_progress completed"`
	DueDate     *time.Time `json:"due_date"`
	CategoryID  *uint      `json:"category_id"`
}

type UpdateTodoReq struct {
	Title       *string    `json:"title" binding:"omitempty,min=1,max=256"`
	Description *string    `json:"description"`
	Priority    *string    `json:"priority" binding:"omitempty,oneof=low medium high"`
	Status      *string    `json:"status" binding:"omitempty,oneof=pending in_progress completed"`
	DueDate     *time.Time `json:"due_date"`
	CategoryID  *uint      `json:"category_id"`
}

type TodoFilter struct {
	Status     string `form:"status"`
	Priority   string `form:"priority"`
	CategoryID *uint  `form:"category_id"`
	Search     string `form:"search"`
	SortBy     string `form:"sort_by"`    // created_at, priority, due_date, title
	SortOrder  string `form:"sort_order"` // asc, desc
	Page       int    `form:"page"`
	PageSize   int    `form:"page_size"`
}

// --- Category ---

type CreateCategoryReq struct {
	Name  string `json:"name" binding:"required,min=1,max=128"`
	Color string `json:"color" binding:"omitempty,len=7"`
}

type UpdateCategoryReq struct {
	Name  *string `json:"name" binding:"omitempty,min=1,max=128"`
	Color *string `json:"color" binding:"omitempty,len=7"`
}
