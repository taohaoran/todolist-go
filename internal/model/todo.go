package model

import "time"

type Todo struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	UserID      uint       `gorm:"index;not null" json:"user_id"`
	CategoryID  *uint      `gorm:"index" json:"category_id"` // nullable FK
	Title       string     `gorm:"size:256;not null" json:"title"`
	Description string     `gorm:"type:text" json:"description"`
	Status      string     `gorm:"size:32;default:'pending';index" json:"status"` // pending | in_progress | completed
	Priority    string     `gorm:"size:16;default:'medium'" json:"priority"`      // low | medium | high
	DueDate     *time.Time `gorm:"type:date" json:"due_date"`                     // nullable
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// preload when needed
	Category *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}
