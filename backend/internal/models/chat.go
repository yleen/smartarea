package models

import (
	"time"
)

// ChatGroup 群聊模型
type ChatGroup struct {
	BaseModel
	Name        string `json:"name" gorm:"not null;size:100"`                    // 群聊名称
	Description string `json:"description" gorm:"size:500"`                      // 群聊描述
	Avatar      string `json:"avatar" gorm:"size:255"`                           // 群聊头像
	Type        string `json:"type" gorm:"default:'normal';size:20"`             // normal:普通群聊, official:官方群聊
	Status      int    `json:"status" gorm:"default:1"`                          // 1:正常 0:已解散
	MaxMembers  int    `json:"max_members" gorm:"default:200"`                   // 最大成员数
	CreatorID   uint   `json:"creator_id" gorm:"not null;index"`                 // 创建者ID
	CommunityID uint   `json:"community_id" gorm:"index"`                        // 所属社区ID
	IsPublic    bool   `json:"is_public" gorm:"default:false"`                   // 是否公开可见
	
	// 关联
	Creator   User               `json:"creator" gorm:"foreignKey:CreatorID"`
	Members   []ChatGroupMember  `json:"members" gorm:"foreignKey:GroupID"`
	Messages  []ChatMessage      `json:"messages" gorm:"foreignKey:GroupID"`
}

// ChatGroupMember 群聊成员模型
type ChatGroupMember struct {
	BaseModel
	GroupID    uint      `json:"group_id" gorm:"not null;index;uniqueIndex:idx_group_user"`
	UserID     uint      `json:"user_id" gorm:"not null;index;uniqueIndex:idx_group_user"`
	Role       string    `json:"role" gorm:"default:'member';size:20"`        // admin:管理员, member:普通成员
	Status     int       `json:"status" gorm:"default:1"`                     // 1:正常 0:已退出
	JoinedAt   time.Time `json:"joined_at" gorm:"default:CURRENT_TIMESTAMP"`  // 加入时间
	InviterID  uint      `json:"inviter_id" gorm:"index"`                     // 邀请人ID
	MuteUntil  *time.Time `json:"mute_until"`                                 // 禁言到期时间
	
	// 关联
	Group    ChatGroup `json:"group" gorm:"foreignKey:GroupID"`
	User     User      `json:"user" gorm:"foreignKey:UserID"`
	Inviter  User      `json:"inviter" gorm:"foreignKey:InviterID"`
}

// ChatMessage 聊天消息模型
type ChatMessage struct {
	BaseModel
	GroupID     uint   `json:"group_id" gorm:"not null;index"`                    // 群聊ID
	SenderID    uint   `json:"sender_id" gorm:"not null;index"`                   // 发送者ID
	Content     string `json:"content" gorm:"type:text"`                          // 消息内容
	MessageType string `json:"message_type" gorm:"default:'text';size:20"`        // text:文本, image:图片, file:文件, system:系统消息
	FileURL     string `json:"file_url" gorm:"size:500"`                          // 文件URL（图片、文件消息）
	FileName    string `json:"file_name" gorm:"size:255"`                         // 文件名
	FileSize    int64  `json:"file_size"`                                         // 文件大小
	ReplyToID   uint   `json:"reply_to_id" gorm:"index"`                          // 回复的消息ID
	Status      int    `json:"status" gorm:"default:1"`                           // 1:正常 0:已撤回
	ReadCount   int    `json:"read_count" gorm:"default:0"`                       // 已读人数
	
	// 关联
	Group    ChatGroup   `json:"group" gorm:"foreignKey:GroupID"`
	Sender   User        `json:"sender" gorm:"foreignKey:SenderID"`
	ReplyTo  *ChatMessage `json:"reply_to" gorm:"foreignKey:ReplyToID"`
	ReadBy   []ChatMessageRead `json:"read_by" gorm:"foreignKey:MessageID"`
}

// ChatMessageRead 消息阅读记录
type ChatMessageRead struct {
	BaseModel
	MessageID uint      `json:"message_id" gorm:"not null;index;uniqueIndex:idx_message_user"`
	UserID    uint      `json:"user_id" gorm:"not null;index;uniqueIndex:idx_message_user"`
	ReadAt    time.Time `json:"read_at" gorm:"default:CURRENT_TIMESTAMP"`
	
	// 关联
	Message ChatMessage `json:"message" gorm:"foreignKey:MessageID"`
	User    User        `json:"user" gorm:"foreignKey:UserID"`
}

// ChatInvitation 群聊邀请模型
type ChatInvitation struct {
	BaseModel
	GroupID    uint      `json:"group_id" gorm:"not null;index"`
	InviterID  uint      `json:"inviter_id" gorm:"not null;index"`
	InviteeID  uint      `json:"invitee_id" gorm:"not null;index"`
	Status     string    `json:"status" gorm:"default:'pending';size:20"`      // pending:待处理, accepted:已接受, rejected:已拒绝, expired:已过期
	Message    string    `json:"message" gorm:"size:500"`                      // 邀请消息
	ExpiresAt  time.Time `json:"expires_at"`                                   // 过期时间
	
	// 关联
	Group    ChatGroup `json:"group" gorm:"foreignKey:GroupID"`
	Inviter  User      `json:"inviter" gorm:"foreignKey:InviterID"`
	Invitee  User      `json:"invitee" gorm:"foreignKey:InviteeID"`
}

// TableName 设置表名
func (ChatGroup) TableName() string {
	return "chat_groups"
}

func (ChatGroupMember) TableName() string {
	return "chat_group_members"
}

func (ChatMessage) TableName() string {
	return "chat_messages"
}

func (ChatMessageRead) TableName() string {
	return "chat_message_reads"
}

func (ChatInvitation) TableName() string {
	return "chat_invitations"
}
