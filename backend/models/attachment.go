package models

import (
	"time"

	"gorm.io/gorm"
)

type Attachment struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	OwnerID   uint           `json:"owner_id" gorm:"not null;index"`
	PostID    uint           `json:"post_id" gorm:"not null;index"`
	URL       string         `json:"url" gorm:"not null"`
	Type      string         `json:"type" gorm:"not null"`
	MimeType  string         `json:"mime_type"`
	Size      int64          `json:"size"`
	Width     *int           `json:"width"`
	Height    *int           `json:"height"`
	AltText   string         `json:"alt_text"`
	Position  int            `json:"position"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Owner User `json:"-" gorm:"foreignKey:OwnerID"`
	Post  Post `json:"-" gorm:"foreignKey:PostID"`
}