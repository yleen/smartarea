package constants

// HTTP状态码常量
const (
	StatusOK                  = 200
	StatusCreated            = 201
	StatusNoContent          = 204
	StatusBadRequest         = 400
	StatusUnauthorized       = 401
	StatusForbidden          = 403
	StatusNotFound           = 404
	StatusInternalServerError = 500
)

// 用户状态常量
const (
	UserStatusNormal   = 1 // 正常
	UserStatusDisabled = 0 // 禁用
)

// 小区状态常量
const (
	CommunityStatusNormal   = 1 // 正常
	CommunityStatusDisabled = 0 // 禁用
)

// 公告类型常量
const (
	AnnouncementTypeNormal = "normal" // 普通公告
	AnnouncementTypeUrgent = "urgent" // 紧急公告
	AnnouncementTypeNotice = "notice" // 通知公告
)

// 公告状态常量
const (
	AnnouncementStatusDraft     = 0 // 草稿
	AnnouncementStatusPublished = 1 // 已发布
	AnnouncementStatusOffline   = 2 // 已下线
)

// 公告优先级常量
const (
	AnnouncementPriorityNormal = 0 // 普通
	AnnouncementPriorityHigh   = 1 // 重要
	AnnouncementPriorityUrgent = 2 // 紧急
)

// 响应消息常量
const (
	MsgSuccess               = "success"
	MsgError                 = "error"
	MsgInternalError         = "服务器内部错误"
	MsgBadRequest            = "请求参数错误"
	MsgUnauthorized          = "未授权"
	MsgForbidden             = "禁止访问"
	MsgNotFound              = "资源不存在"
	MsgUserNotFound          = "用户不存在"
	MsgCommunityNotFound     = "小区不存在"
	MsgAnnouncementNotFound  = "公告不存在"
)

// 缓存键前缀
const (
	CacheKeyUserPrefix      = "user:"
	CacheKeyCommunityPrefix = "community:"
	CacheKeyTokenPrefix     = "token:"
)

// JWT相关常量
const (
	JWTTokenExpiration = 24 * 60 * 60 // 24小时
	JWTIssuer         = "smart-property"
)

// 默认分页参数
const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)
