package models

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel 基础模型
type BaseModel struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// User 用户模型
type User struct {
	BaseModel
	Username    string `json:"username" gorm:"uniqueIndex;not null;size:50"`
	Email       string `json:"email" gorm:"uniqueIndex;not null;size:100"`
	Phone       string `json:"phone" gorm:"uniqueIndex;size:20"`
	Password    string `json:"-" gorm:"not null;size:255"`
	Avatar      string `json:"avatar" gorm:"size:255"`
	RealName    string `json:"real_name" gorm:"size:50"`
	Role        string `json:"role" gorm:"default:'user';size:20"` // admin, manager, user
	Status      int    `json:"status" gorm:"default:1"`            // 1:正常 0:禁用
	LastLoginAt *time.Time `json:"last_login_at"`
	LoginCount  int    `json:"login_count" gorm:"default:0"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// Community 小区模型示例
type Community struct {
	BaseModel
	Name        string `json:"name" gorm:"not null"`
	Address     string `json:"address"`
	Description string `json:"description"`
	Status      int    `json:"status" gorm:"default:1"`
}

// TableName 指定表名
func (Community) TableName() string {
	return "communities"
}
