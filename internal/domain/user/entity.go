package user

import (
	"time"

	"gorm.io/gorm"
)

const (
	StatusActive   = "active"
	StatusInactive = "inactive"
)

type User struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement"`
	UUID         string         `gorm:"type:char(36);not null;uniqueIndex"`
	Name         string         `gorm:"type:varchar(150);not null"`
	Email        string         `gorm:"type:varchar(191);not null;uniqueIndex"`
	PasswordHash string         `gorm:"type:varchar(255);not null"`
	Status       string         `gorm:"type:enum('active','inactive');not null;default:active;index"`
	CreatedAt    time.Time      `gorm:"not null"`
	UpdatedAt    time.Time      `gorm:"not null"`
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

func (User) TableName() string {
	return "users"
}
