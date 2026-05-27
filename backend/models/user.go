package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Email     string         `json:"email" gorm:"uniqueIndex;not null"`
	Password  string         `json:"-" gorm:"not null"`
	Name      string         `json:"name" gorm:"not null"`
	Role      string         `json:"role" gorm:"not null;default:user"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	AccessStatus          string     `json:"access_status" gorm:"default:'active';index"`
	AccessSource          *string    `json:"access_source"`
	AccessExpiresAt       *time.Time `json:"access_expires_at"`
	AccessRevokedAt       *time.Time `json:"access_revoked_at"`
}

func (u *User) HashPassword() error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

func (u *User) HasActiveAccess() bool {
	if u.AccessStatus == "revoked" {
		return false
	}
	if u.AccessExpiresAt == nil {
		return u.AccessStatus == "active" || u.AccessStatus == "trialing"
	}
	return u.AccessExpiresAt.After(time.Now())
}