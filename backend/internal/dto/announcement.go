package dto

import "time"

// CreateAnnouncementRequest 创建公告请求
type CreateAnnouncementRequest struct {
	Title       string     `json:"title" binding:"required,max=200" example:"重要通知"`
	Content     string     `json:"content" binding:"required" example:"这是公告内容..."`
	Summary     string     `json:"summary" binding:"omitempty,max=500" example:"公告摘要"`
	Type        string     `json:"type" binding:"omitempty,oneof=normal urgent notice" example:"normal"`
	Priority    int        `json:"priority" binding:"omitempty,oneof=0 1 2" example:"0"`
	PublishAt   *time.Time `json:"publish_at" binding:"omitempty" example:"2025-07-30T10:00:00Z"`
	ExpireAt    *time.Time `json:"expire_at" binding:"omitempty" example:"2025-08-30T10:00:00Z"`
	IsTop       bool       `json:"is_top" example:"false"`
	CommunityID *uint      `json:"community_id" binding:"omitempty" example:"1"`
	Tags        []string   `json:"tags" binding:"omitempty" example:"["通知","重要"]"`
	Attachments []string   `json:"attachments" binding:"omitempty" example:"["http://example.com/file.pdf"]"`
}

// UpdateAnnouncementRequest 更新公告请求
type UpdateAnnouncementRequest struct {
	Title       string     `json:"title" binding:"omitempty,max=200"`
	Content     string     `json:"content" binding:"omitempty"`
	Summary     string     `json:"summary" binding:"omitempty,max=500"`
	Type        string     `json:"type" binding:"omitempty,oneof=normal urgent notice"`
	Priority    int        `json:"priority" binding:"omitempty,oneof=0 1 2"`
	PublishAt   *time.Time `json:"publish_at" binding:"omitempty"`
	ExpireAt    *time.Time `json:"expire_at" binding:"omitempty"`
	IsTop       bool       `json:"is_top"`
	CommunityID *uint      `json:"community_id" binding:"omitempty"`
	Tags        []string   `json:"tags" binding:"omitempty"`
	Attachments []string   `json:"attachments" binding:"omitempty"`
}

// AnnouncementQueryRequest 公告查询请求
type AnnouncementQueryRequest struct {
	PageRequest
	Type        string `form:"type" binding:"omitempty,oneof=normal urgent notice"`
	Priority    *int   `form:"priority" binding:"omitempty,oneof=0 1 2"`
	IsTop       *bool  `form:"is_top" binding:"omitempty"`
	CommunityID *uint  `form:"community_id" binding:"omitempty"`
	AuthorID    *uint  `form:"author_id" binding:"omitempty"`
	Tag         string `form:"tag" binding:"omitempty"`
	StartDate   string `form:"start_date" binding:"omitempty" example:"2025-07-01"`
	EndDate     string `form:"end_date" binding:"omitempty" example:"2025-07-31"`
}

// AnnouncementInfo 公告信息响应
type AnnouncementInfo struct {
	ID          uint                   `json:"id"`
	Title       string                 `json:"title"`
	Content     string                 `json:"content"`
	Summary     string                 `json:"summary"`
	Type        string                 `json:"type"`
	Status      int                    `json:"status"`
	Priority    int                    `json:"priority"`
	PublishAt   *time.Time             `json:"publish_at"`
	ExpireAt    *time.Time             `json:"expire_at"`
	ViewCount   int                    `json:"view_count"`
	IsTop       bool                   `json:"is_top"`
	AuthorID    uint                   `json:"author_id"`
	Author      *AnnouncementAuthor    `json:"author,omitempty"`
	CommunityID *uint                  `json:"community_id"`
	Community   *AnnouncementCommunity `json:"community,omitempty"`
	Tags        []string               `json:"tags"`
	Attachments []string               `json:"attachments"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	IsViewed    bool                   `json:"is_viewed,omitempty"` // 当前用户是否已查看
}

// AnnouncementAuthor 公告作者信息
type AnnouncementAuthor struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	RealName string `json:"real_name"`
	Role     string `json:"role"`
}

// AnnouncementCommunity 公告关联小区信息
type AnnouncementCommunity struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// AnnouncementListItem 公告列表项
type AnnouncementListItem struct {
	ID          uint                   `json:"id"`
	Title       string                 `json:"title"`
	Summary     string                 `json:"summary"`
	Type        string                 `json:"type"`
	Status      int                    `json:"status"`
	Priority    int                    `json:"priority"`
	PublishAt   *time.Time             `json:"publish_at"`
	ViewCount   int                    `json:"view_count"`
	IsTop       bool                   `json:"is_top"`
	Author      *AnnouncementAuthor    `json:"author"`
	Community   *AnnouncementCommunity `json:"community,omitempty"`
	Tags        []string               `json:"tags"`
	CreatedAt   time.Time              `json:"created_at"`
	IsViewed    bool                   `json:"is_viewed,omitempty"`
}

// UpdateAnnouncementStatusRequest 更新公告状态请求
type UpdateAnnouncementStatusRequest struct {
	Status int `json:"status" binding:"required,oneof=0 1 2" example:"1"`
}

// AnnouncementStatsResponse 公告统计响应
type AnnouncementStatsResponse struct {
	TotalCount     int64 `json:"total_count"`     // 总公告数
	PublishedCount int64 `json:"published_count"` // 已发布数
	DraftCount     int64 `json:"draft_count"`     // 草稿数
	TopCount       int64 `json:"top_count"`       // 置顶数
	TodayViews     int64 `json:"today_views"`     // 今日浏览量
}
