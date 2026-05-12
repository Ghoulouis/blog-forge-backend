package model

import "time"

type Article struct {
	ID     uint `gorm:"primaryKey" json:"id"`
	UserID uint `gorm:"not null" json:"user_id"`

	Title string `gorm:"not null" json:"title"`
	Slug  string `gorm:"uniqueIndex;not null" json:"slug"`

	Content string `gorm:"type:text" json:"content"`
	Excerpt string `gorm:"type:text" json:"excerpt"`

	Status string `gorm:"default:draft" json:"status"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
