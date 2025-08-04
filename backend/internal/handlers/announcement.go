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

type AnnouncementHandler struct {
	announcementService *service.AnnouncementService
}

func NewAnnouncementHandler() *AnnouncementHandler {
	return &AnnouncementHandler{
		announcementService: service.NewAnnouncementService(),
	}
}

// CreateAnnouncement 创建公告（管理员权限）
func (h *AnnouncementHandler) CreateAnnouncement(c *gin.Context) {
	var req dto.CreateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Logger.Warn("创建公告请求参数错误",
			zap.Error(err),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	authorID := middleware.GetUserID(c)
	if authorID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	announcementInfo, err := h.announcementService.CreateAnnouncement(&req, authorID)
	if err != nil {
		logger.Logger.Error("创建公告失败",
			zap.Error(err),
			zap.String("title", req.Title),
			zap.Uint("author_id", authorID),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	logger.Logger.Info("公告创建成功",
		zap.String("title", req.Title),
		zap.Uint("announcement_id", announcementInfo.ID),
		zap.Uint("author_id", authorID),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	response.Created(c, announcementInfo)
}

// GetAnnouncementList 获取公告列表
func (h *AnnouncementHandler) GetAnnouncementList(c *gin.Context) {
	var req dto.AnnouncementQueryRequest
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

	result, err := h.announcementService.GetAnnouncementList(&req, userID, isAdmin)
	if err != nil {
		logger.Logger.Error("获取公告列表失败",
			zap.Error(err),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.InternalServerError(c, "获取公告列表失败", nil)
		return
	}

	response.Success(c, result)
}

// GetAnnouncementByID 获取公告详情
func (h *AnnouncementHandler) GetAnnouncementByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "公告ID格式错误", nil)
		return
	}

	userID := middleware.GetUserID(c)
	userRole := middleware.GetUserRole(c)
	isAdmin := userRole == "admin" || userRole == "manager"

	announcementInfo, err := h.announcementService.GetAnnouncementByID(uint(id), userID, isAdmin)
	if err != nil {
		logger.Logger.Error("获取公告详情失败",
			zap.Error(err),
			zap.Uint64("announcement_id", id),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, announcementInfo)
}

// UpdateAnnouncement 更新公告（管理员权限）
func (h *AnnouncementHandler) UpdateAnnouncement(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "公告ID格式错误", nil)
		return
	}

	var req dto.UpdateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	announcementInfo, err := h.announcementService.UpdateAnnouncement(uint(id), &req, userID)
	if err != nil {
		logger.Logger.Error("更新公告失败",
			zap.Error(err),
			zap.Uint64("announcement_id", id),
			zap.Uint("user_id", userID),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	logger.Logger.Info("公告更新成功",
		zap.Uint64("announcement_id", id),
		zap.Uint("user_id", userID),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	response.Success(c, announcementInfo)
}

// DeleteAnnouncement 删除公告（管理员权限）
func (h *AnnouncementHandler) DeleteAnnouncement(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "公告ID格式错误", nil)
		return
	}

	if err := h.announcementService.DeleteAnnouncement(uint(id)); err != nil {
		logger.Logger.Error("删除公告失败",
			zap.Error(err),
			zap.Uint64("announcement_id", id),
			zap.Uint("user_id", middleware.GetUserID(c)),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	logger.Logger.Info("公告删除成功",
		zap.Uint64("announcement_id", id),
		zap.Uint("user_id", middleware.GetUserID(c)),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	response.Success(c, nil)
}

// UpdateAnnouncementStatus 更新公告状态（管理员权限）
func (h *AnnouncementHandler) UpdateAnnouncementStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "公告ID格式错误", nil)
		return
	}

	var req dto.UpdateAnnouncementStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	if err := h.announcementService.UpdateAnnouncementStatus(uint(id), req.Status); err != nil {
		logger.Logger.Error("更新公告状态失败",
			zap.Error(err),
			zap.Uint64("announcement_id", id),
			zap.Int("status", req.Status),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	logger.Logger.Info("公告状态更新成功",
		zap.Uint64("announcement_id", id),
		zap.Int("status", req.Status),
		zap.Uint("user_id", middleware.GetUserID(c)),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	response.Success(c, nil)
}

// GetAnnouncementStats 获取公告统计（管理员权限）
func (h *AnnouncementHandler) GetAnnouncementStats(c *gin.Context) {
	stats, err := h.announcementService.GetAnnouncementStats()
	if err != nil {
		logger.Logger.Error("获取公告统计失败",
			zap.Error(err),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.InternalServerError(c, "获取公告统计失败", nil)
		return
	}

	response.Success(c, stats)
}

// GetPublicAnnouncementList 获取公开公告列表（无需认证）
func (h *AnnouncementHandler) GetPublicAnnouncementList(c *gin.Context) {
	var req dto.AnnouncementQueryRequest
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

	// 只显示置顶的重要公告，限制数量
	req.IsTop = &[]bool{true}[0]
	req.PageSize = 10 // 最多显示10条

	result, err := h.announcementService.GetAnnouncementList(&req, 0, false)
	if err != nil {
		logger.Logger.Error("获取公开公告列表失败",
			zap.Error(err),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.InternalServerError(c, "获取公告列表失败", nil)
		return
	}

	response.Success(c, result)
}

// GetPublicAnnouncementByID 获取公开公告详情（无需认证）
func (h *AnnouncementHandler) GetPublicAnnouncementByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "公告ID格式错误", nil)
		return
	}

	announcementInfo, err := h.announcementService.GetAnnouncementByID(uint(id), 0, false)
	if err != nil {
		logger.Logger.Error("获取公开公告详情失败",
			zap.Error(err),
			zap.Uint64("announcement_id", id),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, announcementInfo)
}
