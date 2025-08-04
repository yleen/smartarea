package models

import (
	"time"
)

// WorkOrder 工单模型
type WorkOrder struct {
	BaseModel
	Title          string    `json:"title" gorm:"not null;size:200"`                    // 工单标题
	Description    string    `json:"description" gorm:"type:text"`                      // 工单描述
	Type           string    `json:"type" gorm:"not null;size:50"`                      // 工单类型
	Priority       int       `json:"priority" gorm:"default:1"`                         // 优先级：1低 2中 3高 4紧急
	Status         string    `json:"status" gorm:"default:'pending';size:20"`           // 状态：pending待处理,processing处理中,completed已完成,rejected已拒绝,closed已关闭
	Category       string    `json:"category" gorm:"size:50"`                           // 分类：maintenance维修,complaint投诉,suggestion建议,inquiry咨询
	Location       string    `json:"location" gorm:"size:200"`                          // 位置信息
	ContactPhone   string    `json:"contact_phone" gorm:"size:20"`                      // 联系电话
	ExpectedTime   *time.Time `json:"expected_time"`                                    // 期望处理时间
	CreatorID      uint      `json:"creator_id" gorm:"not null;index"`                  // 创建者ID
	AssigneeID     uint      `json:"assignee_id" gorm:"index"`                          // 分配给的处理人员ID
	CommunityID    uint      `json:"community_id" gorm:"index"`                         // 所属社区ID
	Attachments    string    `json:"attachments" gorm:"type:json"`                      // 附件列表（JSON格式）
	Tags           string    `json:"tags" gorm:"type:json"`                             // 标签（JSON格式）
	UrgentLevel    int       `json:"urgent_level" gorm:"default:0"`                     // 紧急程度：0正常 1紧急 2特急
	EstimatedHours float32   `json:"estimated_hours" gorm:"default:0"`                  // 预计处理时长（小时）
	ActualHours    float32   `json:"actual_hours" gorm:"default:0"`                     // 实际处理时长（小时）
	ClosedAt       *time.Time `json:"closed_at"`                                        // 关闭时间
	CompletedAt    *time.Time `json:"completed_at"`                                     // 完成时间
	
	// 关联
	Creator   User                `json:"creator" gorm:"foreignKey:CreatorID"`
	Assignee  User                `json:"assignee" gorm:"foreignKey:AssigneeID"`
	Comments  []WorkOrderComment  `json:"comments" gorm:"foreignKey:WorkOrderID"`
	Logs      []WorkOrderLog      `json:"logs" gorm:"foreignKey:WorkOrderID"`
}

// WorkOrderComment 工单评论模型
type WorkOrderComment struct {
	BaseModel
	WorkOrderID uint   `json:"work_order_id" gorm:"not null;index"`                   // 工单ID
	UserID      uint   `json:"user_id" gorm:"not null;index"`                         // 评论用户ID
	Content     string `json:"content" gorm:"type:text;not null"`                     // 评论内容
	CommentType string `json:"comment_type" gorm:"default:'comment';size:20"`         // 评论类型：comment普通评论,internal内部备注,solution解决方案
	IsInternal  bool   `json:"is_internal" gorm:"default:false"`                      // 是否内部评论（仅工作人员可见）
	Attachments string `json:"attachments" gorm:"type:json"`                          // 附件列表（JSON格式）
	
	// 关联
	WorkOrder WorkOrder `json:"work_order" gorm:"foreignKey:WorkOrderID"`
	User      User      `json:"user" gorm:"foreignKey:UserID"`
}

// WorkOrderLog 工单操作日志模型
type WorkOrderLog struct {
	BaseModel
	WorkOrderID uint   `json:"work_order_id" gorm:"not null;index"`                   // 工单ID
	UserID      uint   `json:"user_id" gorm:"not null;index"`                         // 操作用户ID
	Action      string `json:"action" gorm:"not null;size:50"`                        // 操作类型
	OldValue    string `json:"old_value" gorm:"size:500"`                             // 旧值
	NewValue    string `json:"new_value" gorm:"size:500"`                             // 新值
	Description string `json:"description" gorm:"size:500"`                           // 操作描述
	
	// 关联
	WorkOrder WorkOrder `json:"work_order" gorm:"foreignKey:WorkOrderID"`
	User      User      `json:"user" gorm:"foreignKey:UserID"`
}

// WorkOrderAssignment 工单分配记录模型
type WorkOrderAssignment struct {
	BaseModel
	WorkOrderID  uint      `json:"work_order_id" gorm:"not null;index"`               // 工单ID
	AssigneeID   uint      `json:"assignee_id" gorm:"not null;index"`                 // 被分配人ID
	AssignerID   uint      `json:"assigner_id" gorm:"not null;index"`                 // 分配人ID
	AssignedAt   time.Time `json:"assigned_at" gorm:"default:CURRENT_TIMESTAMP"`      // 分配时间
	IsActive     bool      `json:"is_active" gorm:"default:true"`                     // 是否当前分配
	Note         string    `json:"note" gorm:"size:500"`                              // 分配备注
	
	// 关联
	WorkOrder WorkOrder `json:"work_order" gorm:"foreignKey:WorkOrderID"`
	Assignee  User      `json:"assignee" gorm:"foreignKey:AssigneeID"`
	Assigner  User      `json:"assigner" gorm:"foreignKey:AssignerID"`
}

// WorkOrderTemplate 工单模板模型
type WorkOrderTemplate struct {
	BaseModel
	Name         string `json:"name" gorm:"not null;size:100"`                        // 模板名称
	Type         string `json:"type" gorm:"not null;size:50"`                         // 工单类型
	Category     string `json:"category" gorm:"size:50"`                              // 分类
	Title        string `json:"title" gorm:"size:200"`                                // 默认标题
	Description  string `json:"description" gorm:"type:text"`                         // 默认描述
	Priority     int    `json:"priority" gorm:"default:1"`                            // 默认优先级
	EstimatedHours float32 `json:"estimated_hours" gorm:"default:0"`                 // 预计处理时长
	AssigneeID   uint   `json:"assignee_id" gorm:"index"`                             // 默认分配人
	IsActive     bool   `json:"is_active" gorm:"default:true"`                        // 是否启用
	CreatorID    uint   `json:"creator_id" gorm:"not null;index"`                     // 创建者ID
	
	// 关联
	Creator  User `json:"creator" gorm:"foreignKey:CreatorID"`
	Assignee User `json:"assignee" gorm:"foreignKey:AssigneeID"`
}

// WorkOrderNotification 工单通知模型
type WorkOrderNotification struct {
	BaseModel
	WorkOrderID uint      `json:"work_order_id" gorm:"not null;index"`               // 工单ID
	UserID      uint      `json:"user_id" gorm:"not null;index"`                     // 接收通知的用户ID
	Type        string    `json:"type" gorm:"not null;size:50"`                      // 通知类型
	Title       string    `json:"title" gorm:"not null;size:200"`                    // 通知标题
	Content     string    `json:"content" gorm:"type:text"`                          // 通知内容
	IsRead      bool      `json:"is_read" gorm:"default:false"`                      // 是否已读
	ReadAt      *time.Time `json:"read_at"`                                          // 阅读时间
	
	// 关联
	WorkOrder WorkOrder `json:"work_order" gorm:"foreignKey:WorkOrderID"`
	User      User      `json:"user" gorm:"foreignKey:UserID"`
}

// TableName 设置表名
func (WorkOrder) TableName() string {
	return "work_orders"
}

func (WorkOrderComment) TableName() string {
	return "work_order_comments"
}

func (WorkOrderLog) TableName() string {
	return "work_order_logs"
}

func (WorkOrderAssignment) TableName() string {
	return "work_order_assignments"
}

func (WorkOrderTemplate) TableName() string {
	return "work_order_templates"
}

func (WorkOrderNotification) TableName() string {
	return "work_order_notifications"
}
