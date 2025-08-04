package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"smart-property-backend/internal/dto"
	"smart-property-backend/internal/service"
	"smart-property-backend/pkg/logger"
)

type WorkOrderHandler struct {
	workOrderService *service.WorkOrderService
	logger           *zap.Logger
}

func NewWorkOrderHandler() *WorkOrderHandler {
	return &WorkOrderHandler{
		workOrderService: service.NewWorkOrderService(),
		logger:           logger.Logger,
	}
}

// CreateWorkOrder 创建工单
// @Summary 创建工单
// @Description 用户创建新的工单
// @Tags 工单管理
// @Accept json
// @Produce json
// @Param request body dto.CreateWorkOrderRequest true "创建工单请求"
// @Success 200 {object} response.Response{data=dto.WorkOrderResponse} "创建成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /work-orders [post]
func (h *WorkOrderHandler) CreateWorkOrder(c *gin.Context) {
	var req dto.CreateWorkOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("绑定创建工单请求参数失败",
			zap.Error(err),
			zap.String("request_id", c.GetString("request_id")))
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "参数格式错误",
			"data":    nil,
		})
		return
	}

	// 参数验证
	if req.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "工单标题不能为空",
			"data":    nil,
		})
		return
	}

	if req.Description == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "工单描述不能为空",
			"data":    nil,
		})
		return
	}

	if req.Type == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "工单类型不能为空",
			"data":    nil,
		})
		return
	}

	if req.Category == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "工单分类不能为空",
			"data":    nil,
		})
		return
	}

	if req.Priority <= 0 || req.Priority > 5 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "优先级必须在1-5之间",
			"data":    nil,
		})
		return
	}

	if req.UrgentLevel <= 0 || req.UrgentLevel > 3 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "紧急程度必须在1-3之间",
			"data":    nil,
		})
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    http.StatusUnauthorized,
			"message": "用户未认证",
			"data":    nil,
		})
		return
	}

	workOrder, err := h.workOrderService.CreateWorkOrder(&req, userID.(uint))
	if err != nil {
		h.logger.Error("创建工单失败",
			zap.Error(err),
			zap.Uint("user_id", userID.(uint)),
			zap.String("title", req.Title),
			zap.String("request_id", c.GetString("request_id")))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"message": fmt.Sprintf("创建工单失败: %s", err.Error()),
			"data":    nil,
		})
		return
	}

	h.logger.Info("工单创建成功",
		zap.Uint("user_id", userID.(uint)),
		zap.Uint("work_order_id", workOrder.ID),
		zap.String("title", req.Title),
		zap.String("request_id", c.GetString("request_id")))

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "工单创建成功",
		"data":    workOrder,
	})
}

// GetWorkOrderList 获取工单列表
// @Summary 获取工单列表
// @Description 获取工单列表，支持分页和筛选
// @Tags 工单管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Param keyword query string false "关键词搜索"
// @Param type query string false "工单类型"
// @Param status query string false "工单状态"
// @Param category query string false "工单分类"
// @Param priority query int false "优先级"
// @Param creator_id query int false "创建者ID"
// @Param assignee_id query int false "分配人ID"
// @Param community_id query int false "社区ID"
// @Param urgent_level query int false "紧急程度"
// @Param start_date query string false "开始日期(YYYY-MM-DD)"
// @Param end_date query string false "结束日期(YYYY-MM-DD)"
// @Param my_work_orders query bool false "我的工单"
// @Param assigned_to_me query bool false "分配给我的工单"
// @Success 200 {object} response.Response{data=dto.PaginatedWorkOrderResponse} "获取成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /work-orders [get]
func (h *WorkOrderHandler) GetWorkOrderList(c *gin.Context) {
	// 获取查询参数
	req := &dto.WorkOrderQueryRequest{
		Page:     1,
		PageSize: 10,
	}

	if page := c.Query("page"); page != "" {
		if p, err := strconv.Atoi(page); err == nil && p > 0 {
			req.Page = p
		}
	}

	if pageSize := c.Query("page_size"); pageSize != "" {
		if ps, err := strconv.Atoi(pageSize); err == nil && ps > 0 && ps <= 100 {
			req.PageSize = ps
		}
	}

	req.Keyword = c.Query("keyword")
	req.Type = c.Query("type")
	req.Status = c.Query("status")
	req.Category = c.Query("category")
	req.StartDate = c.Query("start_date")
	req.EndDate = c.Query("end_date")

	if priority := c.Query("priority"); priority != "" {
		if p, err := strconv.Atoi(priority); err == nil {
			req.Priority = p
		}
	}

	if creatorID := c.Query("creator_id"); creatorID != "" {
		if cid, err := strconv.Atoi(creatorID); err == nil {
			req.CreatorID = uint(cid)
		}
	}

	if assigneeID := c.Query("assignee_id"); assigneeID != "" {
		if aid, err := strconv.Atoi(assigneeID); err == nil {
			req.AssigneeID = uint(aid)
		}
	}

	if communityID := c.Query("community_id"); communityID != "" {
		if cid, err := strconv.Atoi(communityID); err == nil {
			req.CommunityID = uint(cid)
		}
	}

	if urgentLevel := c.Query("urgent_level"); urgentLevel != "" {
		if ul, err := strconv.Atoi(urgentLevel); err == nil {
			req.UrgentLevel = ul
		}
	}

	req.MyWorkOrders = c.Query("my_work_orders") == "true"
	req.AssignedToMe = c.Query("assigned_to_me") == "true"

	// 获取当前用户信息
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    http.StatusUnauthorized,
			"message": "用户未认证",
			"data":    nil,
		})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    http.StatusUnauthorized,
			"message": "用户权限信息缺失",
			"data":    nil,
		})
		return
	}

	result, err := h.workOrderService.GetWorkOrderList(req, userID.(uint), userRole.(string))
	if err != nil {
		h.logger.Error("获取工单列表失败",
			zap.Error(err),
			zap.Uint("user_id", userID.(uint)),
			zap.String("request_id", c.GetString("request_id")))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"message": fmt.Sprintf("获取工单列表失败: %s", err.Error()),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "获取工单列表成功",
		"data":    result,
	})
}

// GetWorkOrderByID 获取工单详情
// @Summary 获取工单详情
// @Description 根据工单ID获取详细信息
// @Tags 工单管理
// @Accept json
// @Produce json
// @Param id path int true "工单ID"
// @Success 200 {object} response.Response{data=dto.WorkOrderResponse} "获取成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "工单不存在"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /work-orders/{id} [get]
func (h *WorkOrderHandler) GetWorkOrderByID(c *gin.Context) {
	idStr := c.Param("id")
	workOrderID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "无效的工单ID",
			"data":    nil,
		})
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    http.StatusUnauthorized,
			"message": "用户未认证",
			"data":    nil,
		})
		return
	}

	workOrder, err := h.workOrderService.GetWorkOrderByID(uint(workOrderID), userID.(uint))
	if err != nil {
		h.logger.Error("获取工单详情失败",
			zap.Error(err),
			zap.Uint("work_order_id", uint(workOrderID)),
			zap.Uint("user_id", userID.(uint)),
			zap.String("request_id", c.GetString("request_id")))

		if err.Error() == "工单不存在" {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    http.StatusNotFound,
				"message": "工单不存在",
				"data":    nil,
			})
		} else if err.Error() == "您没有查看此工单的权限" {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    http.StatusForbidden,
				"message": "您没有查看此工单的权限",
				"data":    nil,
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    http.StatusInternalServerError,
				"message": fmt.Sprintf("获取工单详情失败: %s", err.Error()),
				"data":    nil,
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "获取工单详情成功",
		"data":    workOrder,
	})
}

// AssignWorkOrder 分配工单
// @Summary 分配工单
// @Description 管理员分配工单给指定用户
// @Tags 工单管理
// @Accept json
// @Produce json
// @Param id path int true "工单ID"
// @Param request body dto.AssignWorkOrderRequest true "分配工单请求"
// @Success 200 {object} response.Response "分配成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 403 {object} response.Response "权限不足"
// @Failure 404 {object} response.Response "工单不存在"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /work-orders/{id}/assign [put]
func (h *WorkOrderHandler) AssignWorkOrder(c *gin.Context) {
	idStr := c.Param("id")
	workOrderID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "无效的工单ID",
			"data":    nil,
		})
		return
	}

	var req dto.AssignWorkOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("绑定分配工单请求参数失败",
			zap.Error(err),
			zap.String("request_id", c.GetString("request_id")))
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "参数格式错误",
			"data":    nil,
		})
		return
	}

	// 参数验证
	if req.AssigneeID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "分配目标用户不能为空",
			"data":    nil,
		})
		return
	}

	// 获取当前用户信息
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    http.StatusUnauthorized,
			"message": "用户未认证",
			"data":    nil,
		})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    http.StatusUnauthorized,
			"message": "用户权限信息缺失",
			"data":    nil,
		})
		return
	}

	// 权限检查：只有管理员可以分配工单
	if userRole.(string) == "user" {
		c.JSON(http.StatusForbidden, gin.H{
			"code":    http.StatusForbidden,
			"message": "权限不足，只有管理员可以分配工单",
			"data":    nil,
		})
		return
	}

	err = h.workOrderService.AssignWorkOrder(uint(workOrderID), &req, userID.(uint))
	if err != nil {
		h.logger.Error("分配工单失败",
			zap.Error(err),
			zap.Uint("work_order_id", uint(workOrderID)),
			zap.Uint("assignee_id", req.AssigneeID),
			zap.Uint("assigner_id", userID.(uint)),
			zap.String("request_id", c.GetString("request_id")))

		if err.Error() == "工单不存在" {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    http.StatusNotFound,
				"message": "工单不存在",
				"data":    nil,
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    http.StatusInternalServerError,
				"message": fmt.Sprintf("分配工单失败: %s", err.Error()),
				"data":    nil,
			})
		}
		return
	}

	h.logger.Info("工单分配成功",
		zap.Uint("work_order_id", uint(workOrderID)),
		zap.Uint("assignee_id", req.AssigneeID),
		zap.Uint("assigner_id", userID.(uint)),
		zap.String("request_id", c.GetString("request_id")))

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "工单分配成功",
		"data":    nil,
	})
}

// UpdateWorkOrderStatus 更新工单状态
// @Summary 更新工单状态
// @Description 更新工单状态
// @Tags 工单管理
// @Accept json
// @Produce json
// @Param id path int true "工单ID"
// @Param request body dto.UpdateWorkOrderStatusRequest true "更新状态请求"
// @Success 200 {object} response.Response "更新成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 403 {object} response.Response "权限不足"
// @Failure 404 {object} response.Response "工单不存在"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /work-orders/{id}/status [put]
func (h *WorkOrderHandler) UpdateWorkOrderStatus(c *gin.Context) {
	idStr := c.Param("id")
	workOrderID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "无效的工单ID",
			"data":    nil,
		})
		return
	}

	var req dto.UpdateWorkOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("绑定更新工单状态请求参数失败",
			zap.Error(err),
			zap.String("request_id", c.GetString("request_id")))
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "参数格式错误",
			"data":    nil,
		})
		return
	}

	// 参数验证
	if req.Status == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "状态不能为空",
			"data":    nil,
		})
		return
	}

	// 验证状态值
	validStatuses := []string{"pending", "processing", "completed", "rejected", "closed"}
	validStatus := false
	for _, status := range validStatuses {
		if req.Status == status {
			validStatus = true
			break
		}
	}
	if !validStatus {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "无效的状态值",
			"data":    nil,
		})
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    http.StatusUnauthorized,
			"message": "用户未认证",
			"data":    nil,
		})
		return
	}

	err = h.workOrderService.UpdateWorkOrderStatus(uint(workOrderID), &req, userID.(uint))
	if err != nil {
		h.logger.Error("更新工单状态失败",
			zap.Error(err),
			zap.Uint("work_order_id", uint(workOrderID)),
			zap.String("new_status", req.Status),
			zap.Uint("user_id", userID.(uint)),
			zap.String("request_id", c.GetString("request_id")))

		if err.Error() == "工单不存在" {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    http.StatusNotFound,
				"message": "工单不存在",
				"data":    nil,
			})
		} else if err.Error() == "您没有修改此工单的权限" {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    http.StatusForbidden,
				"message": "您没有修改此工单的权限",
				"data":    nil,
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    http.StatusInternalServerError,
				"message": fmt.Sprintf("更新工单状态失败: %s", err.Error()),
				"data":    nil,
			})
		}
		return
	}

	h.logger.Info("工单状态更新成功",
		zap.Uint("work_order_id", uint(workOrderID)),
		zap.String("new_status", req.Status),
		zap.Uint("user_id", userID.(uint)),
		zap.String("request_id", c.GetString("request_id")))

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "工单状态更新成功",
		"data":    nil,
	})
}

// CreateWorkOrderComment 创建工单评论
// @Summary 创建工单评论
// @Description 在工单下添加评论
// @Tags 工单管理
// @Accept json
// @Produce json
// @Param id path int true "工单ID"
// @Param request body dto.CreateWorkOrderCommentRequest true "创建评论请求"
// @Success 200 {object} response.Response{data=dto.WorkOrderCommentResponse} "创建成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 403 {object} response.Response "权限不足"
// @Failure 404 {object} response.Response "工单不存在"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /work-orders/{id}/comments [post]
func (h *WorkOrderHandler) CreateWorkOrderComment(c *gin.Context) {
	idStr := c.Param("id")
	workOrderID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "无效的工单ID",
			"data":    nil,
		})
		return
	}

	var req dto.CreateWorkOrderCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("绑定创建评论请求参数失败",
			zap.Error(err),
			zap.String("request_id", c.GetString("request_id")))
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "参数格式错误",
			"data":    nil,
		})
		return
	}

	// 参数验证
	if req.Content == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "评论内容不能为空",
			"data":    nil,
		})
		return
	}

	// 设置默认评论类型
	if req.CommentType == "" {
		req.CommentType = "comment"
	}

	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    http.StatusUnauthorized,
			"message": "用户未认证",
			"data":    nil,
		})
		return
	}

	comment, err := h.workOrderService.CreateWorkOrderComment(uint(workOrderID), &req, userID.(uint))
	if err != nil {
		h.logger.Error("创建工单评论失败",
			zap.Error(err),
			zap.Uint("work_order_id", uint(workOrderID)),
			zap.Uint("user_id", userID.(uint)),
			zap.String("request_id", c.GetString("request_id")))

		if err.Error() == "工单不存在" {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    http.StatusNotFound,
				"message": "工单不存在",
				"data":    nil,
			})
		} else if err.Error() == "您没有评论此工单的权限" {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    http.StatusForbidden,
				"message": "您没有评论此工单的权限",
				"data":    nil,
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    http.StatusInternalServerError,
				"message": fmt.Sprintf("创建工单评论失败: %s", err.Error()),
				"data":    nil,
			})
		}
		return
	}

	h.logger.Info("工单评论创建成功",
		zap.Uint("work_order_id", uint(workOrderID)),
		zap.Uint("comment_id", comment.ID),
		zap.Uint("user_id", userID.(uint)),
		zap.String("request_id", c.GetString("request_id")))

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "评论创建成功",
		"data":    comment,
	})
}

// GetWorkOrderStats 获取工单统计
// @Summary 获取工单统计
// @Description 获取工单统计数据
// @Tags 工单管理
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=dto.WorkOrderStatsResponse} "获取成功"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /work-orders/stats [get]
func (h *WorkOrderHandler) GetWorkOrderStats(c *gin.Context) {
	// 获取当前用户信息
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    http.StatusUnauthorized,
			"message": "用户未认证",
			"data":    nil,
		})
		return
	}

	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    http.StatusUnauthorized,
			"message": "用户权限信息缺失",
			"data":    nil,
		})
		return
	}

	stats, err := h.workOrderService.GetWorkOrderStats(userID.(uint), userRole.(string))
	if err != nil {
		h.logger.Error("获取工单统计失败",
			zap.Error(err),
			zap.Uint("user_id", userID.(uint)),
			zap.String("request_id", c.GetString("request_id")))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"message": fmt.Sprintf("获取工单统计失败: %s", err.Error()),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "获取工单统计成功",
		"data":    stats,
	})
}

// GetWorkOrderNotifications 获取工单通知
// @Summary 获取工单通知
// @Description 获取用户的工单相关通知
// @Tags 工单管理
// @Accept json
// @Produce json
// @Param unread_only query bool false "仅未读通知" default(false)
// @Success 200 {object} response.Response{data=[]dto.WorkOrderNotificationResponse} "获取成功"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /work-orders/notifications [get]
func (h *WorkOrderHandler) GetWorkOrderNotifications(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    http.StatusUnauthorized,
			"message": "用户未认证",
			"data":    nil,
		})
		return
	}

	unreadOnly := c.Query("unread_only") == "true"

	notifications, err := h.workOrderService.GetWorkOrderNotifications(userID.(uint), unreadOnly)
	if err != nil {
		h.logger.Error("获取工单通知失败",
			zap.Error(err),
			zap.Uint("user_id", userID.(uint)),
			zap.String("request_id", c.GetString("request_id")))
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"message": fmt.Sprintf("获取工单通知失败: %s", err.Error()),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "获取工单通知成功",
		"data":    notifications,
	})
}

// MarkNotificationAsRead 标记通知为已读
// @Summary 标记通知为已读
// @Description 将指定通知标记为已读状态
// @Tags 工单管理
// @Accept json
// @Produce json
// @Param id path int true "通知ID"
// @Success 200 {object} response.Response "标记成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "通知不存在"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /work-orders/notifications/{id}/read [put]
func (h *WorkOrderHandler) MarkNotificationAsRead(c *gin.Context) {
	idStr := c.Param("id")
	notificationID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": "无效的通知ID",
			"data":    nil,
		})
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    http.StatusUnauthorized,
			"message": "用户未认证",
			"data":    nil,
		})
		return
	}

	err = h.workOrderService.MarkNotificationAsRead(uint(notificationID), userID.(uint))
	if err != nil {
		h.logger.Error("标记通知已读失败",
			zap.Error(err),
			zap.Uint("notification_id", uint(notificationID)),
			zap.Uint("user_id", userID.(uint)),
			zap.String("request_id", c.GetString("request_id")))

		if err.Error() == "通知不存在或无权操作" {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    http.StatusNotFound,
				"message": "通知不存在或无权操作",
				"data":    nil,
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    http.StatusInternalServerError,
				"message": fmt.Sprintf("标记通知已读失败: %s", err.Error()),
				"data":    nil,
			})
		}
		return
	}

	h.logger.Info("通知标记已读成功",
		zap.Uint("notification_id", uint(notificationID)),
		zap.Uint("user_id", userID.(uint)),
		zap.String("request_id", c.GetString("request_id")))

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "通知已标记为已读",
		"data":    nil,
	})
}
