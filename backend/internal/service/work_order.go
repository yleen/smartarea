package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"gorm.io/gorm"

	"smart-property-backend/internal/database"
	"smart-property-backend/internal/dto"
	"smart-property-backend/internal/models"
)

type WorkOrderService struct {
	db *gorm.DB
}

func NewWorkOrderService() *WorkOrderService {
	return &WorkOrderService{
		db: database.DB,
	}
}

// CreateWorkOrder 创建工单
func (s *WorkOrderService) CreateWorkOrder(req *dto.CreateWorkOrderRequest, creatorID uint) (*dto.WorkOrderResponse, error) {
	// 检查创建者是否存在
	var creator models.User
	if err := s.db.First(&creator, creatorID).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	// 序列化附件和标签
	attachmentsJSON, _ := json.Marshal(req.Attachments)
	tagsJSON, _ := json.Marshal(req.Tags)

	// 根据工单类型自动分配处理人员
	assigneeID := s.getDefaultAssignee(req.Type, req.Category)

	// 创建工单
	workOrder := models.WorkOrder{
		Title:          req.Title,
		Description:    req.Description,
		Type:           req.Type,
		Priority:       req.Priority,
		Status:         "pending",
		Category:       req.Category,
		Location:       req.Location,
		ContactPhone:   req.ContactPhone,
		ExpectedTime:   req.ExpectedTime,
		CreatorID:      creatorID,
		AssigneeID:     assigneeID,
		CommunityID:    req.CommunityID,
		Attachments:    string(attachmentsJSON),
		Tags:           string(tagsJSON),
		UrgentLevel:    req.UrgentLevel,
		EstimatedHours: req.EstimatedHours,
	}

	tx := s.db.Begin()
	if err := tx.Create(&workOrder).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建工单失败: %w", err)
	}

	// 记录创建日志
	log := models.WorkOrderLog{
		WorkOrderID: workOrder.ID,
		UserID:      creatorID,
		Action:      "create",
		Description: "创建了工单",
	}
	tx.Create(&log)

	// 如果有分配人员，记录分配日志和发送通知
	if assigneeID > 0 {
		// 记录分配
		assignment := models.WorkOrderAssignment{
			WorkOrderID: workOrder.ID,
			AssigneeID:  assigneeID,
			AssignerID:  creatorID, // 系统自动分配
			AssignedAt:  time.Now(),
			IsActive:    true,
			Note:        "系统自动分配",
		}
		tx.Create(&assignment)

		// 记录分配日志
		assignLog := models.WorkOrderLog{
			WorkOrderID: workOrder.ID,
			UserID:      creatorID,
			Action:      "assign",
			NewValue:    fmt.Sprintf("%d", assigneeID),
			Description: "系统自动分配工单",
		}
		tx.Create(&assignLog)

		// 发送通知给分配人员
		if err := s.sendNotificationWithTx(tx, workOrder.ID, assigneeID, "assigned", 
			"新工单分配", fmt.Sprintf("您有新的工单需要处理：%s", workOrder.Title)); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("发送通知失败: %w", err)
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("事务提交失败: %w", err)
	}

	// 返回完整工单信息
	return s.GetWorkOrderByID(workOrder.ID, creatorID)
}

// GetWorkOrderList 获取工单列表
func (s *WorkOrderService) GetWorkOrderList(req *dto.WorkOrderQueryRequest, userID uint, userRole string) (*dto.PaginatedWorkOrderResponse, error) {
	var workOrders []models.WorkOrder
	var total int64

	query := s.db.Model(&models.WorkOrder{})

	// 权限过滤
	if userRole == "user" {
		// 普通用户只能看到自己创建的工单或分配给自己的工单
		query = query.Where("creator_id = ? OR assignee_id = ?", userID, userID)
	}

	// 我的工单筛选
	if req.MyWorkOrders {
		query = query.Where("creator_id = ?", userID)
	}

	// 分配给我的工单筛选
	if req.AssignedToMe {
		query = query.Where("assignee_id = ?", userID)
	}

	// 关键词搜索
	if req.Keyword != "" {
		query = query.Where("title LIKE ? OR description LIKE ?", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}

	// 类型筛选
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}

	// 状态筛选
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	// 分类筛选
	if req.Category != "" {
		query = query.Where("category = ?", req.Category)
	}

	// 优先级筛选
	if req.Priority > 0 {
		query = query.Where("priority = ?", req.Priority)
	}

	// 创建者筛选
	if req.CreatorID > 0 {
		query = query.Where("creator_id = ?", req.CreatorID)
	}

	// 分配人筛选
	if req.AssigneeID > 0 {
		query = query.Where("assignee_id = ?", req.AssigneeID)
	}

	// 社区筛选
	if req.CommunityID > 0 {
		query = query.Where("community_id = ?", req.CommunityID)
	}

	// 紧急程度筛选
	if req.UrgentLevel > 0 {
		query = query.Where("urgent_level = ?", req.UrgentLevel)
	}

	// 时间范围筛选
	if req.StartDate != "" {
		if startTime, err := time.Parse("2006-01-02", req.StartDate); err == nil {
			query = query.Where("created_at >= ?", startTime)
		}
	}
	if req.EndDate != "" {
		if endTime, err := time.Parse("2006-01-02", req.EndDate); err == nil {
			endTime = endTime.Add(24 * time.Hour) // 包含当天
			query = query.Where("created_at < ?", endTime)
		}
	}

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("获取工单总数失败: %w", err)
	}

	// 分页查询
	offset := (req.Page - 1) * req.PageSize
	if err := query.Preload("Creator").
		Preload("Assignee").
		Offset(offset).Limit(req.PageSize).
		Order("urgent_level DESC, priority DESC, created_at DESC").
		Find(&workOrders).Error; err != nil {
		return nil, fmt.Errorf("获取工单列表失败: %w", err)
	}

	// 转换响应
	var workOrderResponses []dto.WorkOrderListItemResponse
	for _, workOrder := range workOrders {
		// 获取评论数量
		var commentCount int64
		s.db.Model(&models.WorkOrderComment{}).Where("work_order_id = ?", workOrder.ID).Count(&commentCount)

		workOrderResp := s.convertToWorkOrderListItem(&workOrder, int(commentCount))
		workOrderResponses = append(workOrderResponses, *workOrderResp)
	}

	totalPages := int(math.Ceil(float64(total) / float64(req.PageSize)))

	return &dto.PaginatedWorkOrderResponse{
		Data:       workOrderResponses,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// GetWorkOrderByID 获取工单详情
func (s *WorkOrderService) GetWorkOrderByID(workOrderID, userID uint) (*dto.WorkOrderResponse, error) {
	var workOrder models.WorkOrder
	if err := s.db.Where("id = ?", workOrderID).
		Preload("Creator").
		Preload("Assignee").
		Preload("Comments", func(db *gorm.DB) *gorm.DB {
			return db.Preload("User").Order("created_at DESC").Limit(10)
		}).
		Preload("Logs", func(db *gorm.DB) *gorm.DB {
			return db.Preload("User").Order("created_at DESC").Limit(5)
		}).
		First(&workOrder).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("工单不存在")
		}
		return nil, fmt.Errorf("获取工单失败: %w", err)
	}

	// 权限检查
	if !s.hasWorkOrderAccess(&workOrder, userID) {
		return nil, errors.New("您没有查看此工单的权限")
	}

	return s.convertToWorkOrderResponse(&workOrder), nil
}

// AssignWorkOrder 分配工单
func (s *WorkOrderService) AssignWorkOrder(workOrderID uint, req *dto.AssignWorkOrderRequest, assignerID uint) error {
	// 检查工单是否存在
	var workOrder models.WorkOrder
	if err := s.db.First(&workOrder, workOrderID).Error; err != nil {
		return errors.New("工单不存在")
	}

	// 检查分配目标用户是否存在且有权限
	var assignee models.User
	if err := s.db.First(&assignee, req.AssigneeID).Error; err != nil {
		return errors.New("分配目标用户不存在")
	}

	if assignee.Role == "user" {
		return errors.New("不能分配给普通用户")
	}

	tx := s.db.Begin()

	// 将之前的分配设为非活跃
	tx.Model(&models.WorkOrderAssignment{}).
		Where("work_order_id = ? AND is_active = true", workOrderID).
		Update("is_active", false)

	// 创建新的分配记录
	assignment := models.WorkOrderAssignment{
		WorkOrderID: workOrderID,
		AssigneeID:  req.AssigneeID,
		AssignerID:  assignerID,
		AssignedAt:  time.Now(),
		IsActive:    true,
		Note:        req.Note,
	}
	if err := tx.Create(&assignment).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("创建分配记录失败: %w", err)
	}

	// 更新工单的分配人
	oldAssigneeID := workOrder.AssigneeID
	if err := tx.Model(&workOrder).Update("assignee_id", req.AssigneeID).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("更新工单分配人失败: %w", err)
	}

	// 记录操作日志
	log := models.WorkOrderLog{
		WorkOrderID: workOrderID,
		UserID:      assignerID,
		Action:      "assign",
		OldValue:    fmt.Sprintf("%d", oldAssigneeID),
		NewValue:    fmt.Sprintf("%d", req.AssigneeID),
		Description: fmt.Sprintf("分配工单给 %s，备注：%s", assignee.RealName, req.Note),
	}
	if err := tx.Create(&log).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("记录操作日志失败: %w", err)
	}

	// 发送通知给新的分配人
	if err := s.sendNotificationWithTx(tx, workOrderID, req.AssigneeID, "assigned",
		"工单分配通知", fmt.Sprintf("工单 \"%s\" 已分配给您处理", workOrder.Title)); err != nil {
		tx.Rollback()
		return fmt.Errorf("发送通知失败: %w", err)
	}

	// 如果之前有分配人且不同，通知之前的分配人
	if oldAssigneeID > 0 && oldAssigneeID != req.AssigneeID {
		s.sendNotificationWithTx(tx, workOrderID, oldAssigneeID, "reassigned",
			"工单重新分配", fmt.Sprintf("工单 \"%s\" 已重新分配给其他人员", workOrder.Title))
	}

	return tx.Commit().Error
}

// UpdateWorkOrderStatus 更新工单状态
func (s *WorkOrderService) UpdateWorkOrderStatus(workOrderID uint, req *dto.UpdateWorkOrderStatusRequest, userID uint) error {
	var workOrder models.WorkOrder
	if err := s.db.First(&workOrder, workOrderID).Error; err != nil {
		return errors.New("工单不存在")
	}

	// 权限检查
	if !s.hasWorkOrderWriteAccess(&workOrder, userID) {
		return errors.New("您没有修改此工单的权限")
	}

	tx := s.db.Begin()

	oldStatus := workOrder.Status
	updates := map[string]interface{}{
		"status": req.Status,
	}

	// 根据状态更新相关字段
	switch req.Status {
	case "completed":
		now := time.Now()
		updates["completed_at"] = &now
		if req.ActualHours > 0 {
			updates["actual_hours"] = req.ActualHours
		}
	case "closed":
		now := time.Now()
		updates["closed_at"] = &now
		if req.ActualHours > 0 {
			updates["actual_hours"] = req.ActualHours
		}
	}

	if err := tx.Model(&workOrder).Updates(updates).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("更新工单状态失败: %w", err)
	}

	// 记录状态变更日志
	log := models.WorkOrderLog{
		WorkOrderID: workOrderID,
		UserID:      userID,
		Action:      "status_change",
		OldValue:    oldStatus,
		NewValue:    req.Status,
		Description: fmt.Sprintf("工单状态从 %s 变更为 %s，备注：%s", oldStatus, req.Status, req.Note),
	}
	if err := tx.Create(&log).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("记录操作日志失败: %w", err)
	}

	// 如果有备注，添加评论
	if req.Note != "" {
		comment := models.WorkOrderComment{
			WorkOrderID: workOrderID,
			UserID:      userID,
			Content:     req.Note,
			CommentType: "comment",
			IsInternal:  false,
		}
		tx.Create(&comment)
	}

	// 发送状态变更通知
	var notificationType, notificationTitle string
	switch req.Status {
	case "processing":
		notificationType = "processing"
		notificationTitle = "工单处理中"
	case "completed":
		notificationType = "completed"
		notificationTitle = "工单已完成"
	case "rejected":
		notificationType = "rejected"
		notificationTitle = "工单已拒绝"
	case "closed":
		notificationType = "closed"
		notificationTitle = "工单已关闭"
	}

	if notificationType != "" {
		// 通知工单创建者
		s.sendNotificationWithTx(tx, workOrderID, workOrder.CreatorID, notificationType,
			notificationTitle, fmt.Sprintf("您的工单 \"%s\" 状态已更新为：%s", workOrder.Title, req.Status))
	}

	return tx.Commit().Error
}

// CreateWorkOrderComment 创建工单评论
func (s *WorkOrderService) CreateWorkOrderComment(workOrderID uint, req *dto.CreateWorkOrderCommentRequest, userID uint) (*dto.WorkOrderCommentResponse, error) {
	// 检查工单是否存在
	var workOrder models.WorkOrder
	if err := s.db.First(&workOrder, workOrderID).Error; err != nil {
		return nil, errors.New("工单不存在")
	}

	// 权限检查
	if !s.hasWorkOrderAccess(&workOrder, userID) {
		return nil, errors.New("您没有评论此工单的权限")
	}

	// 序列化附件
	attachmentsJSON, _ := json.Marshal(req.Attachments)

	// 创建评论
	comment := models.WorkOrderComment{
		WorkOrderID: workOrderID,
		UserID:      userID,
		Content:     req.Content,
		CommentType: req.CommentType,
		IsInternal:  req.IsInternal,
		Attachments: string(attachmentsJSON),
	}

	tx := s.db.Begin()
	if err := tx.Create(&comment).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建评论失败: %w", err)
	}

	// 记录评论日志
	log := models.WorkOrderLog{
		WorkOrderID: workOrderID,
		UserID:      userID,
		Action:      "comment",
		Description: fmt.Sprintf("添加了评论：%s", req.Content[:min(50, len(req.Content))]),
	}
	tx.Create(&log)

	// 发送评论通知（通知相关人员）
	var notifyUserIDs []uint
	if userID != workOrder.CreatorID {
		notifyUserIDs = append(notifyUserIDs, workOrder.CreatorID)
	}
	if workOrder.AssigneeID > 0 && userID != workOrder.AssigneeID {
		notifyUserIDs = append(notifyUserIDs, workOrder.AssigneeID)
	}

	for _, notifyUserID := range notifyUserIDs {
		s.sendNotificationWithTx(tx, workOrderID, notifyUserID, "comment",
			"工单新评论", fmt.Sprintf("工单 \"%s\" 有新的评论", workOrder.Title))
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("事务提交失败: %w", err)
	}

	// 获取完整评论信息
	if err := s.db.Preload("User").First(&comment, comment.ID).Error; err != nil {
		return nil, fmt.Errorf("获取评论信息失败: %w", err)
	}

	return s.convertToCommentResponse(&comment), nil
}

// GetWorkOrderStats 获取工单统计
func (s *WorkOrderService) GetWorkOrderStats(userID uint, userRole string) (*dto.WorkOrderStatsResponse, error) {
	var stats dto.WorkOrderStatsResponse

	baseQuery := s.db.Model(&models.WorkOrder{})
	
	// 权限过滤
	if userRole == "user" {
		baseQuery = baseQuery.Where("creator_id = ? OR assignee_id = ?", userID, userID)
	}

	// 总数统计
	baseQuery.Count(&stats.TotalCount)

	// 各状态统计
	baseQuery.Where("status = ?", "pending").Count(&stats.PendingCount)
	baseQuery.Where("status = ?", "processing").Count(&stats.ProcessingCount)
	baseQuery.Where("status = ?", "completed").Count(&stats.CompletedCount)
	baseQuery.Where("status = ?", "rejected").Count(&stats.RejectedCount)
	baseQuery.Where("status = ?", "closed").Count(&stats.ClosedCount)

	// 我创建的工单数
	s.db.Model(&models.WorkOrder{}).Where("creator_id = ?", userID).Count(&stats.MyCreatedCount)

	// 分配给我的工单数
	s.db.Model(&models.WorkOrder{}).Where("assignee_id = ?", userID).Count(&stats.AssignedToMe)

	// 计算平均处理时间和完成率
	var avgHours float64
	s.db.Model(&models.WorkOrder{}).
		Where("status IN ? AND actual_hours > 0", []string{"completed", "closed"}).
		Select("AVG(actual_hours)").Scan(&avgHours)
	stats.AvgProcessTime = float32(avgHours)

	// 完成率
	completedTotal := stats.CompletedCount + stats.ClosedCount
	if stats.TotalCount > 0 {
		stats.CompletionRate = float32(completedTotal) / float32(stats.TotalCount) * 100
	}

	return &stats, nil
}

// GetWorkOrderNotifications 获取工单通知
func (s *WorkOrderService) GetWorkOrderNotifications(userID uint, unreadOnly bool) ([]dto.WorkOrderNotificationResponse, error) {
	var notifications []models.WorkOrderNotification

	query := s.db.Where("user_id = ?", userID)
	if unreadOnly {
		query = query.Where("is_read = false")
	}

	if err := query.Preload("WorkOrder").
		Order("created_at DESC").
		Limit(50).
		Find(&notifications).Error; err != nil {
		return nil, fmt.Errorf("获取通知失败: %w", err)
	}

	var responses []dto.WorkOrderNotificationResponse
	for _, notification := range notifications {
		responses = append(responses, s.convertToNotificationResponse(&notification))
	}

	return responses, nil
}

// MarkNotificationAsRead 标记通知为已读
func (s *WorkOrderService) MarkNotificationAsRead(notificationID, userID uint) error {
	now := time.Now()
	result := s.db.Model(&models.WorkOrderNotification{}).
		Where("id = ? AND user_id = ?", notificationID, userID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": &now,
		})

	if result.Error != nil {
		return fmt.Errorf("标记通知已读失败: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return errors.New("通知不存在或无权操作")
	}

	return nil
}

// 辅助方法

// getDefaultAssignee 根据工单类型获取默认分配人
func (s *WorkOrderService) getDefaultAssignee(workOrderType, category string) uint {
	// 这里可以根据业务规则配置默认分配人
	// 目前简单返回第一个管理员用户
	var user models.User
	if err := s.db.Where("role IN ?", []string{"admin", "manager"}).First(&user).Error; err == nil {
		return user.ID
	}
	return 0
}

// hasWorkOrderAccess 检查用户是否有工单访问权限
func (s *WorkOrderService) hasWorkOrderAccess(workOrder *models.WorkOrder, userID uint) bool {
	// 获取用户信息
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return false
	}

	// 管理员可以访问所有工单
	if user.Role == "admin" || user.Role == "manager" {
		return true
	}

	// 普通用户只能访问自己创建的或分配给自己的工单
	return workOrder.CreatorID == userID || workOrder.AssigneeID == userID
}

// hasWorkOrderWriteAccess 检查用户是否有工单写权限
func (s *WorkOrderService) hasWorkOrderWriteAccess(workOrder *models.WorkOrder, userID uint) bool {
	// 获取用户信息
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return false
	}

	// 管理员可以修改所有工单
	if user.Role == "admin" || user.Role == "manager" {
		return true
	}

	// 分配给自己的工单可以修改状态
	return workOrder.AssigneeID == userID
}

// sendNotificationWithTx 在事务中发送通知
func (s *WorkOrderService) sendNotificationWithTx(tx *gorm.DB, workOrderID, userID uint, notificationType, title, content string) error {
	notification := models.WorkOrderNotification{
		WorkOrderID: workOrderID,
		UserID:      userID,
		Type:        notificationType,
		Title:       title,
		Content:     content,
		IsRead:      false,
	}
	return tx.Create(&notification).Error
}

// min 辅助函数
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// 转换方法

func (s *WorkOrderService) convertToWorkOrderResponse(workOrder *models.WorkOrder) *dto.WorkOrderResponse {
	var attachments, tags []string
	if workOrder.Attachments != "" {
		json.Unmarshal([]byte(workOrder.Attachments), &attachments)
	}
	if workOrder.Tags != "" {
		json.Unmarshal([]byte(workOrder.Tags), &tags)
	}

	resp := &dto.WorkOrderResponse{
		ID:             workOrder.ID,
		Title:          workOrder.Title,
		Description:    workOrder.Description,
		Type:           workOrder.Type,
		Priority:       workOrder.Priority,
		Status:         workOrder.Status,
		Category:       workOrder.Category,
		Location:       workOrder.Location,
		ContactPhone:   workOrder.ContactPhone,
		ExpectedTime:   workOrder.ExpectedTime,
		CreatorID:      workOrder.CreatorID,
		AssigneeID:     workOrder.AssigneeID,
		CommunityID:    workOrder.CommunityID,
		Attachments:    attachments,
		Tags:           tags,
		UrgentLevel:    workOrder.UrgentLevel,
		EstimatedHours: workOrder.EstimatedHours,
		ActualHours:    workOrder.ActualHours,
		ClosedAt:       workOrder.ClosedAt,
		CompletedAt:    workOrder.CompletedAt,
		CreatedAt:      workOrder.CreatedAt,
		UpdatedAt:      workOrder.UpdatedAt,
		Creator: dto.UserSimpleResponse{
			ID:       workOrder.Creator.ID,
			Username: workOrder.Creator.Username,
			RealName: workOrder.Creator.RealName,
			Avatar:   workOrder.Creator.Avatar,
			Role:     workOrder.Creator.Role,
		},
	}

	if workOrder.AssigneeID > 0 && workOrder.Assignee.ID > 0 {
		resp.Assignee = &dto.UserSimpleResponse{
			ID:       workOrder.Assignee.ID,
			Username: workOrder.Assignee.Username,
			RealName: workOrder.Assignee.RealName,
			Avatar:   workOrder.Assignee.Avatar,
			Role:     workOrder.Assignee.Role,
		}
	}

	// 转换评论
	for _, comment := range workOrder.Comments {
		commentResp := s.convertToCommentResponse(&comment)
		resp.Comments = append(resp.Comments, *commentResp)
	}

	// 转换日志
	for _, log := range workOrder.Logs {
		logResp := s.convertToLogResponse(&log)
		resp.RecentLogs = append(resp.RecentLogs, *logResp)
	}

	return resp
}

func (s *WorkOrderService) convertToWorkOrderListItem(workOrder *models.WorkOrder, commentCount int) *dto.WorkOrderListItemResponse {
	resp := &dto.WorkOrderListItemResponse{
		ID:             workOrder.ID,
		Title:          workOrder.Title,
		Type:           workOrder.Type,
		Priority:       workOrder.Priority,
		Status:         workOrder.Status,
		Category:       workOrder.Category,
		Location:       workOrder.Location,
		CreatorID:      workOrder.CreatorID,
		AssigneeID:     workOrder.AssigneeID,
		UrgentLevel:    workOrder.UrgentLevel,
		EstimatedHours: workOrder.EstimatedHours,
		CreatedAt:      workOrder.CreatedAt,
		UpdatedAt:      workOrder.UpdatedAt,
		Creator: dto.UserSimpleResponse{
			ID:       workOrder.Creator.ID,
			Username: workOrder.Creator.Username,
			RealName: workOrder.Creator.RealName,
			Avatar:   workOrder.Creator.Avatar,
			Role:     workOrder.Creator.Role,
		},
		CommentCount: commentCount,
	}

	if workOrder.AssigneeID > 0 && workOrder.Assignee.ID > 0 {
		resp.Assignee = &dto.UserSimpleResponse{
			ID:       workOrder.Assignee.ID,
			Username: workOrder.Assignee.Username,
			RealName: workOrder.Assignee.RealName,
			Avatar:   workOrder.Assignee.Avatar,
			Role:     workOrder.Assignee.Role,
		}
	}

	return resp
}

func (s *WorkOrderService) convertToCommentResponse(comment *models.WorkOrderComment) *dto.WorkOrderCommentResponse {
	var attachments []string
	if comment.Attachments != "" {
		json.Unmarshal([]byte(comment.Attachments), &attachments)
	}

	return &dto.WorkOrderCommentResponse{
		ID:          comment.ID,
		WorkOrderID: comment.WorkOrderID,
		UserID:      comment.UserID,
		Content:     comment.Content,
		CommentType: comment.CommentType,
		IsInternal:  comment.IsInternal,
		Attachments: attachments,
		CreatedAt:   comment.CreatedAt,
		UpdatedAt:   comment.UpdatedAt,
		User: dto.UserSimpleResponse{
			ID:       comment.User.ID,
			Username: comment.User.Username,
			RealName: comment.User.RealName,
			Avatar:   comment.User.Avatar,
			Role:     comment.User.Role,
		},
	}
}

func (s *WorkOrderService) convertToLogResponse(log *models.WorkOrderLog) *dto.WorkOrderLogResponse {
	return &dto.WorkOrderLogResponse{
		ID:          log.ID,
		WorkOrderID: log.WorkOrderID,
		UserID:      log.UserID,
		Action:      log.Action,
		OldValue:    log.OldValue,
		NewValue:    log.NewValue,
		Description: log.Description,
		CreatedAt:   log.CreatedAt,
		User: dto.UserSimpleResponse{
			ID:       log.User.ID,
			Username: log.User.Username,
			RealName: log.User.RealName,
			Avatar:   log.User.Avatar,
			Role:     log.User.Role,
		},
	}
}

func (s *WorkOrderService) convertToNotificationResponse(notification *models.WorkOrderNotification) dto.WorkOrderNotificationResponse {
	return dto.WorkOrderNotificationResponse{
		ID:          notification.ID,
		WorkOrderID: notification.WorkOrderID,
		UserID:      notification.UserID,
		Type:        notification.Type,
		Title:       notification.Title,
		Content:     notification.Content,
		IsRead:      notification.IsRead,
		ReadAt:      notification.ReadAt,
		CreatedAt:   notification.CreatedAt,
		WorkOrder: dto.WorkOrderSimpleResponse{
			ID:       notification.WorkOrder.ID,
			Title:    notification.WorkOrder.Title,
			Type:     notification.WorkOrder.Type,
			Status:   notification.WorkOrder.Status,
			Priority: notification.WorkOrder.Priority,
		},
	}
}
