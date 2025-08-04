package dto

import (
	"time"
)

// CreateWorkOrderRequest 创建工单请求
type CreateWorkOrderRequest struct {
	Title          string     `json:"title" binding:"required,min=1,max=200" example:"空调维修"`
	Description    string     `json:"description" binding:"required,min=1,max=2000" example:"客厅空调制冷效果差，需要检修"`
	Type           string     `json:"type" binding:"required,max=50" example:"maintenance"`
	Priority       int        `json:"priority" binding:"min=1,max=4" example:"2"`
	Category       string     `json:"category" binding:"required,max=50" example:"maintenance"`
	Location       string     `json:"location" binding:"max=200" example:"A座1101室"`
	ContactPhone   string     `json:"contact_phone" binding:"max=20" example:"13800138000"`
	ExpectedTime   *time.Time `json:"expected_time" example:"2025-07-31T09:00:00Z"`
	CommunityID    uint       `json:"community_id" example:"1"`
	Attachments    []string   `json:"attachments" example:"[\"https://example.com/image1.jpg\"]"`
	Tags           []string   `json:"tags" example:"[\"紧急\",\"空调\"]"`
	UrgentLevel    int        `json:"urgent_level" binding:"min=0,max=2" example:"0"`
	EstimatedHours float32    `json:"estimated_hours" binding:"min=0" example:"2.5"`
}

// UpdateWorkOrderRequest 更新工单请求
type UpdateWorkOrderRequest struct {
	Title          *string    `json:"title" binding:"omitempty,min=1,max=200"`
	Description    *string    `json:"description" binding:"omitempty,min=1,max=2000"`
	Priority       *int       `json:"priority" binding:"omitempty,min=1,max=4"`
	Location       *string    `json:"location" binding:"omitempty,max=200"`
	ContactPhone   *string    `json:"contact_phone" binding:"omitempty,max=20"`
	ExpectedTime   *time.Time `json:"expected_time"`
	Attachments    []string   `json:"attachments"`
	Tags           []string   `json:"tags"`
	UrgentLevel    *int       `json:"urgent_level" binding:"omitempty,min=0,max=2"`
	EstimatedHours *float32   `json:"estimated_hours" binding:"omitempty,min=0"`
}

// WorkOrderQueryRequest 工单查询请求
type WorkOrderQueryRequest struct {
	Page           int      `form:"page" binding:"min=1" example:"1"`
	PageSize       int      `form:"page_size" binding:"min=1,max=100" example:"20"`
	Keyword        string   `form:"keyword" example:"空调"`
	Type           string   `form:"type" example:"maintenance"`
	Status         string   `form:"status" example:"pending"`
	Category       string   `form:"category" example:"maintenance"`
	Priority       int      `form:"priority" binding:"min=0,max=4" example:"2"`
	CreatorID      uint     `form:"creator_id" example:"1"`
	AssigneeID     uint     `form:"assignee_id" example:"2"`
	CommunityID    uint     `form:"community_id" example:"1"`
	UrgentLevel    int      `form:"urgent_level" binding:"min=0,max=2" example:"0"`
	StartDate      string   `form:"start_date" example:"2025-07-01"`
	EndDate        string   `form:"end_date" example:"2025-07-31"`
	MyWorkOrders   bool     `form:"my_work_orders" example:"false"`
	AssignedToMe   bool     `form:"assigned_to_me" example:"false"`
}

// AssignWorkOrderRequest 分配工单请求
type AssignWorkOrderRequest struct {
	AssigneeID uint   `json:"assignee_id" binding:"required" example:"2"`
	Note       string `json:"note" binding:"max=500" example:"分配给专业维修人员处理"`
}

// UpdateWorkOrderStatusRequest 更新工单状态请求
type UpdateWorkOrderStatusRequest struct {
	Status      string  `json:"status" binding:"required,oneof=pending processing completed rejected closed" example:"processing"`
	Note        string  `json:"note" binding:"max=500" example:"开始处理工单"`
	ActualHours float32 `json:"actual_hours" binding:"min=0" example:"2.0"`
}

// CreateWorkOrderCommentRequest 创建工单评论请求
type CreateWorkOrderCommentRequest struct {
	Content     string   `json:"content" binding:"required,min=1,max=2000" example:"已开始处理，预计今天下午完成"`
	CommentType string   `json:"comment_type" binding:"oneof=comment internal solution" example:"comment"`
	IsInternal  bool     `json:"is_internal" example:"false"`
	Attachments []string `json:"attachments" example:"[\"https://example.com/progress.jpg\"]"`
}

// WorkOrderResponse 工单响应
type WorkOrderResponse struct {
	ID             uint                         `json:"id"`
	Title          string                       `json:"title"`
	Description    string                       `json:"description"`
	Type           string                       `json:"type"`
	Priority       int                          `json:"priority"`
	Status         string                       `json:"status"`
	Category       string                       `json:"category"`
	Location       string                       `json:"location"`
	ContactPhone   string                       `json:"contact_phone"`
	ExpectedTime   *time.Time                   `json:"expected_time"`
	CreatorID      uint                         `json:"creator_id"`
	AssigneeID     uint                         `json:"assignee_id"`
	CommunityID    uint                         `json:"community_id"`
	Attachments    []string                     `json:"attachments"`
	Tags           []string                     `json:"tags"`
	UrgentLevel    int                          `json:"urgent_level"`
	EstimatedHours float32                      `json:"estimated_hours"`
	ActualHours    float32                      `json:"actual_hours"`
	ClosedAt       *time.Time                   `json:"closed_at"`
	CompletedAt    *time.Time                   `json:"completed_at"`
	CreatedAt      time.Time                    `json:"created_at"`
	UpdatedAt      time.Time                    `json:"updated_at"`
	Creator        UserSimpleResponse           `json:"creator"`
	Assignee       *UserSimpleResponse          `json:"assignee,omitempty"`
	Comments       []WorkOrderCommentResponse   `json:"comments,omitempty"`
	RecentLogs     []WorkOrderLogResponse       `json:"recent_logs,omitempty"`
}

// WorkOrderListItemResponse 工单列表项响应
type WorkOrderListItemResponse struct {
	ID             uint                `json:"id"`
	Title          string              `json:"title"`
	Type           string              `json:"type"`
	Priority       int                 `json:"priority"`
	Status         string              `json:"status"`
	Category       string              `json:"category"`
	Location       string              `json:"location"`
	CreatorID      uint                `json:"creator_id"`
	AssigneeID     uint                `json:"assignee_id"`
	UrgentLevel    int                 `json:"urgent_level"`
	EstimatedHours float32             `json:"estimated_hours"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
	Creator        UserSimpleResponse  `json:"creator"`
	Assignee       *UserSimpleResponse `json:"assignee,omitempty"`
	CommentCount   int                 `json:"comment_count"`
}

// WorkOrderCommentResponse 工单评论响应
type WorkOrderCommentResponse struct {
	ID          uint               `json:"id"`
	WorkOrderID uint               `json:"work_order_id"`
	UserID      uint               `json:"user_id"`
	Content     string             `json:"content"`
	CommentType string             `json:"comment_type"`
	IsInternal  bool               `json:"is_internal"`
	Attachments []string           `json:"attachments"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	User        UserSimpleResponse `json:"user"`
}

// WorkOrderLogResponse 工单日志响应
type WorkOrderLogResponse struct {
	ID          uint               `json:"id"`
	WorkOrderID uint               `json:"work_order_id"`
	UserID      uint               `json:"user_id"`
	Action      string             `json:"action"`
	OldValue    string             `json:"old_value"`
	NewValue    string             `json:"new_value"`
	Description string             `json:"description"`
	CreatedAt   time.Time          `json:"created_at"`
	User        UserSimpleResponse `json:"user"`
}

// WorkOrderStatsResponse 工单统计响应
type WorkOrderStatsResponse struct {
	TotalCount      int     `json:"total_count"`
	PendingCount    int     `json:"pending_count"`
	ProcessingCount int     `json:"processing_count"`
	CompletedCount  int     `json:"completed_count"`
	RejectedCount   int     `json:"rejected_count"`
	ClosedCount     int     `json:"closed_count"`
	MyCreatedCount  int     `json:"my_created_count"`
	AssignedToMe    int     `json:"assigned_to_me"`
	AvgProcessTime  float32 `json:"avg_process_time"` // 平均处理时间（小时）
	CompletionRate  float32 `json:"completion_rate"`  // 完成率
}

// WorkOrderNotificationResponse 工单通知响应
type WorkOrderNotificationResponse struct {
	ID          uint               `json:"id"`
	WorkOrderID uint               `json:"work_order_id"`
	UserID      uint               `json:"user_id"`
	Type        string             `json:"type"`
	Title       string             `json:"title"`
	Content     string             `json:"content"`
	IsRead      bool               `json:"is_read"`
	ReadAt      *time.Time         `json:"read_at"`
	CreatedAt   time.Time          `json:"created_at"`
	WorkOrder   WorkOrderSimpleResponse `json:"work_order"`
}

// WorkOrderSimpleResponse 工单简单信息响应
type WorkOrderSimpleResponse struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	Type     string `json:"type"`
	Status   string `json:"status"`
	Priority int    `json:"priority"`
}

// PaginatedWorkOrderResponse 分页工单响应
type PaginatedWorkOrderResponse struct {
	Data       []WorkOrderListItemResponse `json:"data"`
	Total      int64                       `json:"total"`
	Page       int                         `json:"page"`
	PageSize   int                         `json:"page_size"`
	TotalPages int                         `json:"total_pages"`
}

// PaginatedWorkOrderCommentResponse 分页工单评论响应
type PaginatedWorkOrderCommentResponse struct {
	Data       []WorkOrderCommentResponse `json:"data"`
	Total      int64                      `json:"total"`
	Page       int                        `json:"page"`
	PageSize   int                        `json:"page_size"`
	TotalPages int                        `json:"total_pages"`
}

// WorkOrderTypeConfig 工单类型配置
type WorkOrderTypeConfig struct {
	Type         string   `json:"type"`
	Name         string   `json:"name"`
	Categories   []string `json:"categories"`
	DefaultAssignees []uint `json:"default_assignees"`
	EstimatedHours float32 `json:"estimated_hours"`
}

// WorkOrderDashboardResponse 工单仪表板响应
type WorkOrderDashboardResponse struct {
	Stats           WorkOrderStatsResponse `json:"stats"`
	RecentWorkOrders []WorkOrderListItemResponse `json:"recent_work_orders"`
	UrgentWorkOrders []WorkOrderListItemResponse `json:"urgent_work_orders"`
	MyNotifications []WorkOrderNotificationResponse `json:"my_notifications"`
}
