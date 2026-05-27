package models

import (
	"time"

	"gorm.io/gorm"
)

type Publication struct {
	ID              uint           `json:"id" gorm:"primaryKey"`
	OwnerID         uint           `json:"owner_id" gorm:"not null;index"`
	PostID          uint           `json:"post_id" gorm:"not null;index"`
	PlatformID      uint           `json:"platform_id" gorm:"not null;index"`
	PlatformAccountID uint         `json:"platform_account_id" gorm:"index"`
	ExternalPostID  string         `json:"external_post_id"`
	ScheduledAt     *time.Time     `json:"scheduled_at" gorm:"index"`
	PublishedAt     *time.Time     `json:"published_at"`
	Status          string         `json:"status" gorm:"not null;default:pending;index"`
	ErrorMessage    string         `json:"error_message"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`

	Owner          User             `json:"-" gorm:"foreignKey:OwnerID"`
	Post           Post             `json:"-" gorm:"foreignKey:PostID"`
	Platform       Platform         `json:"-" gorm:"foreignKey:PlatformID"`
	PlatformAccount PlatformAccount `json:"-" gorm:"foreignKey:PlatformAccountID"`
}