
package handlers

import (
	"net/http"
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

type AuthHandler struct {
	userService *service.UserService
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		userService: service.NewUserService(),
	}
}

// Register 用户注册
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Logger.Warn("注册请求参数错误",
			zap.Error(err),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	userInfo, err := h.userService.Register(&req)
	if err != nil {
		logger.Logger.Error("用户注册失败",
			zap.Error(err),
			zap.String("username", req.Username),
			zap.String("email", req.Email),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	logger.Logger.Info("用户注册成功",
		zap.String("username", req.Username),
		zap.String("email", req.Email),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	response.Created(c, userInfo)
}

// Login 用户登录
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Logger.Warn("登录请求参数错误",
			zap.Error(err),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	loginResp, err := h.userService.Login(&req)
	if err != nil {
		logger.Logger.Warn("用户登录失败",
			zap.Error(err),
			zap.String("username", req.Username),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	logger.Logger.Info("用户登录成功",
		zap.String("username", req.Username),
		zap.Uint("user_id", loginResp.User.ID),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	response.Success(c, loginResp)
}

// GetProfile 获取当前用户信息
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	userInfo, err := h.userService.GetUserByID(userID)
	if err != nil {
		logger.Logger.Error("获取用户信息失败",
			zap.Error(err),
			zap.Uint("user_id", userID),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.InternalServerError(c, "获取用户信息失败", nil)
		return
	}

	response.Success(c, userInfo)
}

// UpdateProfile 更新用户信息
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	userInfo, err := h.userService.UpdateProfile(userID, &req)
	if err != nil {
		logger.Logger.Error("更新用户信息失败",
			zap.Error(err),
			zap.Uint("user_id", userID),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	logger.Logger.Info("用户信息更新成功",
		zap.Uint("user_id", userID),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	response.Success(c, userInfo)
}

// ChangePassword 修改密码
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	if err := h.userService.ChangePassword(userID, &req); err != nil {
		logger.Logger.Error("修改密码失败",
			zap.Error(err),
			zap.Uint("user_id", userID),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.BadRequest(c, err.Error(), nil)
		return
	}

	logger.Logger.Info("密码修改成功",
		zap.Uint("user_id", userID),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	response.Success(c, nil)
}

// Logout 用户登出
func (h *AuthHandler) Logout(c *gin.Context) {
	// 这里可以实现token黑名单机制
	// 当前简单返回成功
	logger.Logger.Info("用户登出",
		zap.Uint("user_id", middleware.GetUserID(c)),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	response.Success(c, gin.H{"message": "登出成功"})
}

// GetUserList 获取用户列表（管理员权限）
func (h *AuthHandler) GetUserList(c *gin.Context) {
	var req dto.PageRequest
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

	result, err := h.userService.GetUserList(&req)
	if err != nil {
		logger.Logger.Error("获取用户列表失败",
			zap.Error(err),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.InternalServerError(c, "获取用户列表失败", nil)
		return
	}

	response.Success(c, result)
}

// UpdateUserStatus 更新用户状态（管理员权限）
func (h *AuthHandler) UpdateUserStatus(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "用户ID格式错误", nil)
		return
	}

	var req struct {
		Status int `json:"status" binding:"required,oneof=0 1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err.Error())
		return
	}

	if err := h.userService.UpdateUserStatus(uint(userID), req.Status); err != nil {
		logger.Logger.Error("更新用户状态失败",
			zap.Error(err),
			zap.Uint64("target_user_id", userID),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.InternalServerError(c, "更新用户状态失败", nil)
		return
	}

	logger.Logger.Info("用户状态更新成功",
		zap.Uint64("target_user_id", userID),
		zap.Int("status", req.Status),
		zap.Uint("operator_id", middleware.GetUserID(c)),
		zap.String("trace_id", middleware.GetTraceID(c)),
	)

	response.Success(c, nil)
}

// GetUserInfo 获取指定用户信息（管理员权限）
func (h *AuthHandler) GetUserInfo(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "用户ID格式错误", nil)
		return
	}

	userInfo, err := h.userService.GetUserByID(uint(userID))
	if err != nil {
		logger.Logger.Error("获取用户信息失败",
			zap.Error(err),
			zap.Uint64("target_user_id", userID),
			zap.String("trace_id", middleware.GetTraceID(c)),
		)
		response.NotFound(c, "用户不存在")
		return
	}

	response.Success(c, userInfo)
}