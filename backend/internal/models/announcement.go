package models

import (
	"time"
)

// Announcement 公告模型
type Announcement struct {
	BaseModel
	Title       string     `json:"title" gorm:"not null;size:200"`           // 公告标题
	Content     string     `json:"content" gorm:"type:text"`                 // 公告内容
	Summary     string     `json:"summary" gorm:"size:500"`                  // 公告摘要
	Type        string     `json:"type" gorm:"default:'normal';size:20"`     // 公告类型：normal普通,urgent紧急,notice通知
	Status      int        `json:"status" gorm:"default:1"`                  // 状态：0草稿,1已发布,2已下线
	Priority    int        `json:"priority" gorm:"default:0"`                // 优先级：0普通,1重要,2紧急
	PublishAt   *time.Time `json:"publish_at"`                               // 发布时间
	ExpireAt    *time.Time `json:"expire_at"`                                // 过期时间
	ViewCount   int        `json:"view_count" gorm:"default:0"`              // 浏览次数
	IsTop       bool       `json:"is_top" gorm:"default:false"`              // 是否置顶
	AuthorID    uint       `json:"author_id" gorm:"not null"`                // 发布者ID
	Author      User       `json:"author" gorm:"foreignKey:AuthorID"`        // 发布者信息
	CommunityID *uint      `json:"community_id"`                             // 关联小区ID（可选）
	Community   *Community `json:"community,omitempty" gorm:"foreignKey:CommunityID"` // 关联小区
	Tags        string     `json:"tags" gorm:"size:200"`                     // 标签（JSON格式存储）
	Attachments string     `json:"attachments" gorm:"type:text"`             // 附件（JSON格式存储）
}

// TableName 指定表名
func (Announcement) TableName() string {
	return "announcements"
}

// AnnouncementView 公告浏览记录
type AnnouncementView struct {
	ID             uint         `json:"id" gorm:"primarykey"`
	AnnouncementID uint         `json:"announcement_id" gorm:"not null;index"`
	UserID         uint         `json:"user_id" gorm:"not null;index"`
	ViewedAt       time.Time    `json:"viewed_at"`
	Announcement   Announcement `json:"announcement" gorm:"foreignKey:AnnouncementID"`
	User           User         `json:"user" gorm:"foreignKey:UserID"`
}

// TableName 指定表名
func (AnnouncementView) TableName() string {
	return "announcement_views"
}
