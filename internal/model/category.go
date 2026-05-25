package model

import "time"

type Category struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Name      string    `gorm:"size:128;not null" json:"name"`
	Color     string    `gorm:"size:7;default:'#6b7280'" json:"color"` // hex color
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// preload when needed
	Todos []Todo `gorm:"foreignKey:CategoryID" json:"todos,omitempty"`
}
