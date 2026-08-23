package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户实体，用于登录与归属校验
type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	Username     string `gorm:"uniqueIndex;size:64;not null" json:"username"`
	PasswordHash string `gorm:"size:128;not null" json:"-"`
	Nickname     string `gorm:"size:64" json:"nickname"`
}

func (User) TableName() string { return "users" }

// SetPassword 由 service 层调用：存储哈希后的密码
func (u *User) SetPassword(hash string) { u.PasswordHash = hash }
