package models

import (
	"time"

	"gorm.io/gorm"
)

type PlatformAccount struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	OwnerID      uint           `json:"owner_id" gorm:"not null;index"`
	PlatformID   uint           `json:"platform_id" gorm:"not null;index"`
	Username     string         `json:"username"`
	AccessToken  string         `json:"-" gorm:"not null"`
	RefreshToken string         `json:"-"`
	ExpiresAt    *time.Time    `json:"expires_at"`
	IsActive     bool           `json:"is_active" gorm:"default:true"`
	Metadata     string         `json:"metadata"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`

	Owner      User       `json:"-" gorm:"foreignKey:OwnerID"`
	Platform   Platform   `json:"-" gorm:"foreignKey:PlatformID"`
	Publications []Publication `json:"publications,omitempty" gorm:"foreignKey:PlatformAccountID"`
}