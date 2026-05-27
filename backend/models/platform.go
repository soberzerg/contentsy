package models

import (
	"time"

	"gorm.io/gorm"
)

type Platform struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"not null"`
	Code      string         `json:"code" gorm:"not null;uniqueIndex"`
	IconURL   string         `json:"icon_url"`
	Color     string         `json:"color"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Accounts    []PlatformAccount `json:"accounts,omitempty" gorm:"foreignKey:PlatformID"`
	Publications []Publication    `json:"publications,omitempty" gorm:"foreignKey:PlatformID"`
}

type PlatformType string

const (
	PlatformTypeSocial    PlatformType = "social"
	PlatformTypeBlog      PlatformType = "blog"
	PlatformTypeMessaging PlatformType = "messaging"
)

var ValidPlatformCodes = []string{
	"facebook", "instagram", "twitter", "linkedin",
	"youtube", "tiktok", "pinterest", "snapchat",
	"wordpress", "medium", "reddit", "telegram",
}