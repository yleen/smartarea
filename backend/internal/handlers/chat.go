package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"smart-property-backend/internal/dto"
	"smart-property-backend/internal/logger"
	"smart-property-backend/internal/middleware"
	"smart-property-backend/internal/service"
	"smart-property-backend/pkg/constants"
	"smart-property-backend/pkg/response"
)

type ChatHandler struct {
	chatService *service.ChatService
}

func NewChatHandler() *ChatHandler {
	return &ChatHandler{
		chatService: service.NewChatService(),
	}
}

// CreateGroup 创建群聊（管理员权限）
func (h *ChatHandler) CreateGroup(c *gin.Context) {
	var req dto.CreateChatGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Logger.Warn("创建群聊请求参数错误",
			zap.Error(err),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	creatorID := middleware.GetUserID(c)
	if creatorID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	groupInfo, err := h.chatService.CreateGroup(&req, creatorID)
	if err != nil {
		logger.Logger.Error("创建群聊失败",
			zap.Error(err),
			zap.String("name", req.Name),
			zap.Uint("creator_id", creatorID),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	logger.Logger.Info("群聊创建成功",
		zap.String("name", req.Name),
		zap.Uint("group_id", groupInfo.ID),
		zap.Uint("creator_id", creatorID),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	response.Created(c, groupInfo)
}

// GetGroupList 获取群聊列表
func (h *ChatHandler) GetGroupList(c *gin.Context) {
	var req dto.ChatGroupQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = constants.DefaultPageSize
	}
	if req.PageSize > constants.MaxPageSize {
		req.PageSize = constants.MaxPageSize
	}

	userID := middleware.GetUserID(c)
	userRole := middleware.GetUserRole(c)
	isAdmin := userRole == "admin" || userRole == "manager"

	result, err := h.chatService.GetGroupList(&req, userID, isAdmin)
	if err != nil {
		logger.Logger.Error("获取群聊列表失败",
			zap.Error(err),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.InternalServerError(c, "获取群聊列表失败", nil)
		return
	}

	response.Success(c, result)
}

// GetGroupByID 获取群聊详情
func (h *ChatHandler) GetGroupByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "群聊ID格式错误", nil)
		return
	}

	userID := middleware.GetUserID(c)

	groupInfo, err := h.chatService.GetGroupByID(uint(id), userID)
	if err != nil {
		logger.Logger.Error("获取群聊详情失败",
			zap.Error(err),
			zap.Uint64("group_id", id),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, groupInfo)
}

// InviteToGroup 邀请用户加入群聊（管理员权限）
func (h *ChatHandler) InviteToGroup(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "群聊ID格式错误", nil)
		return
	}

	var req dto.InviteToGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	inviterID := middleware.GetUserID(c)
	if inviterID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	if err := h.chatService.InviteToGroup(uint(id), &req, inviterID); err != nil {
		logger.Logger.Error("邀请用户加入群聊失败",
			zap.Error(err),
			zap.Uint64("group_id", id),
			zap.Uint("inviter_id", inviterID),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	logger.Logger.Info("邀请用户加入群聊成功",
		zap.Uint64("group_id", id),
		zap.Uint("inviter_id", inviterID),
		zap.Int("invitee_count", len(req.UserIDs)),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	response.Success(c, "邀请发送成功")
}

// RespondToInvitation 响应群聊邀请
func (h *ChatHandler) RespondToInvitation(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "邀请ID格式错误", nil)
		return
	}

	var req dto.RespondToInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	if err := h.chatService.RespondToInvitation(uint(id), &req, userID); err != nil {
		logger.Logger.Error("响应群聊邀请失败",
			zap.Error(err),
			zap.Uint64("invitation_id", id),
			zap.Uint("user_id", userID),
			zap.String("action", req.Action),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	logger.Logger.Info("响应群聊邀请成功",
		zap.Uint64("invitation_id", id),
		zap.Uint("user_id", userID),
		zap.String("action", req.Action),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	action := "拒绝"
	if req.Action == "accept" {
		action = "接受"
	}
	response.Success(c, action+"邀请成功")
}

// SendMessage 发送消息
func (h *ChatHandler) SendMessage(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "群聊ID格式错误", nil)
		return
	}

	var req dto.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	senderID := middleware.GetUserID(c)
	if senderID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	messageInfo, err := h.chatService.SendMessage(uint(id), &req, senderID)
	if err != nil {
		logger.Logger.Error("发送消息失败",
			zap.Error(err),
			zap.Uint64("group_id", id),
			zap.Uint("sender_id", senderID),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	logger.Logger.Info("发送消息成功",
		zap.Uint64("group_id", id),
		zap.Uint("sender_id", senderID),
		zap.Uint("message_id", messageInfo.ID),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	response.Created(c, messageInfo)
}

// GetMessageList 获取消息列表
func (h *ChatHandler) GetMessageList(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "群聊ID格式错误", nil)
		return
	}

	var req dto.MessageQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 50 // 消息列表默认50条
	}
	if req.PageSize > 100 {
		req.PageSize = 100 // 消息列表最多100条
	}

	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	result, err := h.chatService.GetMessageList(uint(id), &req, userID)
	if err != nil {
		logger.Logger.Error("获取消息列表失败",
			zap.Error(err),
			zap.Uint64("group_id", id),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, result)
}

// MarkMessageAsRead 标记消息为已读
func (h *ChatHandler) MarkMessageAsRead(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "消息ID格式错误", nil)
		return
	}

	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	if err := h.chatService.MarkMessageAsRead(uint(id), userID); err != nil {
		logger.Logger.Error("标记消息已读失败",
			zap.Error(err),
			zap.Uint64("message_id", id),
			zap.Uint("user_id", userID),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "标记已读成功")
}

// GetMyInvitations 获取我的邀请列表
func (h *ChatHandler) GetMyInvitations(c *gin.Context) {
	status := c.Query("status") // pending, accepted, rejected, expired

	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	invitations, err := h.chatService.GetMyInvitations(userID, status)
	if err != nil {
		logger.Logger.Error("获取邀请列表失败",
			zap.Error(err),
			zap.Uint("user_id", userID),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.InternalServerError(c, "获取邀请列表失败", nil)
		return
	}

	response.Success(c, invitations)
}

// GetChatStats 获取聊天统计
func (h *ChatHandler) GetChatStats(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	stats, err := h.chatService.GetChatStats(userID)
	if err != nil {
		logger.Logger.Error("获取聊天统计失败",
			zap.Error(err),
			zap.Uint("user_id", userID),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.InternalServerError(c, "获取聊天统计失败", nil)
		return
	}

	response.Success(c, stats)
}
