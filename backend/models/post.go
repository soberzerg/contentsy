package models

import (
	"time"

	"gorm.io/gorm"
)

type PostType string

const (
	PostTypeText     PostType = "text"
	PostTypeImage    PostType = "image"
	PostTypeVideo    PostType = "video"
	PostTypeLink     PostType = "link"
	PostTypeStory    PostType = "story"
	PostTypeReel     PostType = "reel"
	PostTypeCarousel PostType = "carousel"
)

type Post struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	OwnerID   uint           `json:"owner_id" gorm:"not null;index"`
	Title     string         `json:"title"`
	Content   string         `json:"content"`
	Type      PostType       `json:"type" gorm:"not null;default:text"`
	Status    string         `json:"status" gorm:"not null;default:draft;index"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Owner        User          `json:"-" gorm:"foreignKey:OwnerID"`
	Attachments  []Attachment  `json:"attachments,omitempty" gorm:"foreignKey:PostID"`
	Publications []Publication `json:"publications,omitempty" gorm:"foreignKey:PostID"`
}

type ValidPostTypes = []PostType

func IsValidPostType(t PostType) bool {
	switch t {
	case PostTypeText, PostTypeImage, PostTypeVideo, PostTypeLink, PostTypeStory, PostTypeReel, PostTypeCarousel:
		return true
	}
	return false
}

var ValidPostStatuses = []string{"draft", "scheduled", "published", "failed"}