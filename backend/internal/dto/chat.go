package dto

import (
	"time"
)

// CreateChatGroupRequest 创建群聊请求
type CreateChatGroupRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=100" example:"技术交流群"`
	Description string `json:"description" binding:"max=500" example:"用于技术问题讨论和交流"`
	Avatar      string `json:"avatar" binding:"max=255" example:"https://example.com/avatar.jpg"`
	Type        string `json:"type" binding:"oneof=normal official" example:"normal"`
	MaxMembers  int    `json:"max_members" binding:"min=2,max=500" example:"200"`
	CommunityID uint   `json:"community_id" example:"1"`
	IsPublic    bool   `json:"is_public" example:"false"`
}

// UpdateChatGroupRequest 更新群聊请求
type UpdateChatGroupRequest struct {
	Name        *string `json:"name" binding:"omitempty,min=1,max=100"`
	Description *string `json:"description" binding:"omitempty,max=500"`
	Avatar      *string `json:"avatar" binding:"omitempty,max=255"`
	MaxMembers  *int    `json:"max_members" binding:"omitempty,min=2,max=500"`
	IsPublic    *bool   `json:"is_public"`
}

// ChatGroupQueryRequest 群聊查询请求
type ChatGroupQueryRequest struct {
	Page        int    `form:"page" binding:"min=1" example:"1"`
	PageSize    int    `form:"page_size" binding:"min=1,max=100" example:"20"`
	Keyword     string `form:"keyword" example:"技术"`
	Type        string `form:"type" binding:"omitempty,oneof=normal official" example:"normal"`
	CommunityID uint   `form:"community_id" example:"1"`
	IsPublic    *bool  `form:"is_public" example:"true"`
	MyGroups    bool   `form:"my_groups" example:"false"` // 是否只查询我的群聊
}

// InviteToGroupRequest 邀请加入群聊请求
type InviteToGroupRequest struct {
	UserIDs []uint `json:"user_ids" binding:"required,min=1" example:"[2,3,4]"`
	Message string `json:"message" binding:"max=500" example:"邀请您加入我们的技术交流群"`
}

// RespondToInvitationRequest 响应群聊邀请请求
type RespondToInvitationRequest struct {
	Action string `json:"action" binding:"required,oneof=accept reject" example:"accept"`
}

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	Content     string `json:"content" binding:"required,max=2000" example:"大家好！"`
	MessageType string `json:"message_type" binding:"oneof=text image file" example:"text"`
	FileURL     string `json:"file_url" binding:"max=500"`
	FileName    string `json:"file_name" binding:"max=255"`
	FileSize    int64  `json:"file_size" binding:"min=0"`
	ReplyToID   uint   `json:"reply_to_id" example:"123"`
}

// MessageQueryRequest 消息查询请求
type MessageQueryRequest struct {
	Page       int    `form:"page" binding:"min=1" example:"1"`
	PageSize   int    `form:"page_size" binding:"min=1,max=100" example:"50"`
	BeforeTime string `form:"before_time" example:"2024-01-01T12:00:00Z"` // 查询此时间之前的消息
	Keyword    string `form:"keyword" example:"技术"`                        // 搜索关键词
}

// UpdateGroupMemberRequest 更新群成员请求
type UpdateGroupMemberRequest struct {
	Role      *string    `json:"role" binding:"omitempty,oneof=admin member"`
	MuteUntil *time.Time `json:"mute_until"`
}

// ChatGroupResponse 群聊响应
type ChatGroupResponse struct {
	ID          uint                    `json:"id"`
	Name        string                  `json:"name"`
	Description string                  `json:"description"`
	Avatar      string                  `json:"avatar"`
	Type        string                  `json:"type"`
	Status      int                     `json:"status"`
	MaxMembers  int                     `json:"max_members"`
	CreatorID   uint                    `json:"creator_id"`
	CommunityID uint                    `json:"community_id"`
	IsPublic    bool                    `json:"is_public"`
	MemberCount int                     `json:"member_count"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`
	Creator     UserSimpleResponse      `json:"creator"`
	MyRole      string                  `json:"my_role,omitempty"` // 当前用户在群中的角色
	Members     []ChatGroupMemberResponse `json:"members,omitempty"`
}

// ChatGroupMemberResponse 群成员响应
type ChatGroupMemberResponse struct {
	ID        uint               `json:"id"`
	GroupID   uint               `json:"group_id"`
	UserID    uint               `json:"user_id"`
	Role      string             `json:"role"`
	Status    int                `json:"status"`
	JoinedAt  time.Time          `json:"joined_at"`
	InviterID uint               `json:"inviter_id"`
	MuteUntil *time.Time         `json:"mute_until"`
	User      UserSimpleResponse `json:"user"`
	Inviter   UserSimpleResponse `json:"inviter,omitempty"`
}

// ChatMessageResponse 聊天消息响应
type ChatMessageResponse struct {
	ID          uint                  `json:"id"`
	GroupID     uint                  `json:"group_id"`
	SenderID    uint                  `json:"sender_id"`
	Content     string                `json:"content"`
	MessageType string                `json:"message_type"`
	FileURL     string                `json:"file_url"`
	FileName    string                `json:"file_name"`
	FileSize    int64                 `json:"file_size"`
	ReplyToID   uint                  `json:"reply_to_id"`
	Status      int                   `json:"status"`
	ReadCount   int                   `json:"read_count"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`
	Sender      UserSimpleResponse    `json:"sender"`
	ReplyTo     *ChatMessageResponse  `json:"reply_to,omitempty"`
	IsRead      bool                  `json:"is_read,omitempty"` // 当前用户是否已读
}

// ChatInvitationResponse 群聊邀请响应
type ChatInvitationResponse struct {
	ID        uint               `json:"id"`
	GroupID   uint               `json:"group_id"`
	InviterID uint               `json:"inviter_id"`
	InviteeID uint               `json:"invitee_id"`
	Status    string             `json:"status"`
	Message   string             `json:"message"`
	ExpiresAt time.Time          `json:"expires_at"`
	CreatedAt time.Time          `json:"created_at"`
	Group     ChatGroupResponse  `json:"group"`
	Inviter   UserSimpleResponse `json:"inviter"`
	Invitee   UserSimpleResponse `json:"invitee"`
}

// ChatStatsResponse 聊天统计响应
type ChatStatsResponse struct {
	TotalGroups         int `json:"total_groups"`
	MyGroups            int `json:"my_groups"`
	UnreadMessages      int `json:"unread_messages"`
	PendingInvitations  int `json:"pending_invitations"`
}

// UserSimpleResponse 用户简单信息响应
type UserSimpleResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	RealName string `json:"real_name"`
	Avatar   string `json:"avatar"`
	Role     string `json:"role"`
}

// PaginatedChatGroupResponse 分页群聊响应
type PaginatedChatGroupResponse struct {
	Data       []ChatGroupResponse `json:"data"`
	Total      int64               `json:"total"`
	Page       int                 `json:"page"`
	PageSize   int                 `json:"page_size"`
	TotalPages int                 `json:"total_pages"`
}

// PaginatedChatMessageResponse 分页消息响应
type PaginatedChatMessageResponse struct {
	Data       []ChatMessageResponse `json:"data"`
	Total      int64                 `json:"total"`
	Page       int                   `json:"page"`
	PageSize   int                   `json:"page_size"`
	TotalPages int                   `json:"total_pages"`
	HasMore    bool                  `json:"has_more"` // 是否还有更多消息
}

// PaginatedChatInvitationResponse 分页邀请响应
type PaginatedChatInvitationResponse struct {
	Data       []ChatInvitationResponse `json:"data"`
	Total      int64                    `json:"total"`
	Page       int                      `json:"page"`
	PageSize   int                      `json:"page_size"`
	TotalPages int                      `json:"total_pages"`
}
