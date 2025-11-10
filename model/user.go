package model

import (
	"time"
)

type User struct {
	ID           int64     `gorm:"primaryKey;autoIncrement:false"`
	Name         string    `gorm:"size:100;not null"`
	Email        string    `gorm:"size:100;uniqueIndex;not null"`
	MobileNumber string    `gorm:"column:mobilenumber;size:15;uniqueIndex;not null"`
	PasswordHash string    `gorm:"not null;type:text"`
	Role         string    `gorm:"size:10;default:user;not null"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (User) TableName() string {
	return "users"
}
