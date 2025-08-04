package service

import (
	"errors"
	"fmt"
	"math"
	"time"

	"gorm.io/gorm"

	"smart-property-backend/internal/database"
	"smart-property-backend/internal/dto"
	"smart-property-backend/internal/models"
)

type ChatService struct {
	db *gorm.DB
}

func NewChatService() *ChatService {
	return &ChatService{
		db: database.DB,
	}
}

// CreateGroup 创建群聊（管理员权限）
func (s *ChatService) CreateGroup(req *dto.CreateChatGroupRequest, creatorID uint) (*dto.ChatGroupResponse, error) {
	// 检查创建者权限
	var creator models.User
	if err := s.db.First(&creator, creatorID).Error; err != nil {
		return nil, errors.New("用户不存在")
	}
	
	if creator.Role != "admin" && creator.Role != "manager" {
		return nil, errors.New("只有管理员可以创建群聊")
	}

	// 检查群聊名称是否重复
	var existingGroup models.ChatGroup
	if err := s.db.Where("name = ? AND status = 1", req.Name).First(&existingGroup).Error; err == nil {
		return nil, errors.New("群聊名称已存在")
	}

	// 创建群聊
	group := models.ChatGroup{
		Name:        req.Name,
		Description: req.Description,
		Avatar:      req.Avatar,
		Type:        req.Type,
		MaxMembers:  req.MaxMembers,
		CreatorID:   creatorID,
		CommunityID: req.CommunityID,
		IsPublic:    req.IsPublic,
		Status:      1,
	}

	tx := s.db.Begin()
	if err := tx.Create(&group).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建群聊失败: %w", err)
	}

	// 创建者自动加入群聊并设为管理员
	member := models.ChatGroupMember{
		GroupID:  group.ID,
		UserID:   creatorID,
		Role:     "admin",
		Status:   1,
		JoinedAt: time.Now(),
	}

	if err := tx.Create(&member).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建者加入群聊失败: %w", err)
	}

	// 发送系统消息
	systemMessage := models.ChatMessage{
		GroupID:     group.ID,
		SenderID:    creatorID,
		Content:     fmt.Sprintf("群聊 \"%s\" 创建成功！", group.Name),
		MessageType: "system",
		Status:      1,
	}
	tx.Create(&systemMessage)

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("事务提交失败: %w", err)
	}

	// 返回群聊信息
	return s.GetGroupByID(group.ID, creatorID)
}

// GetGroupList 获取群聊列表
func (s *ChatService) GetGroupList(req *dto.ChatGroupQueryRequest, userID uint, isAdmin bool) (*dto.PaginatedChatGroupResponse, error) {
	var groups []models.ChatGroup
	var total int64

	query := s.db.Model(&models.ChatGroup{}).Where("status = 1")

	// 关键词搜索
	if req.Keyword != "" {
		query = query.Where("name LIKE ? OR description LIKE ?", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}

	// 类型筛选
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}

	// 社区筛选
	if req.CommunityID > 0 {
		query = query.Where("community_id = ?", req.CommunityID)
	}

	// 公开性筛选
	if req.IsPublic != nil {
		query = query.Where("is_public = ?", *req.IsPublic)
	}

	// 我的群聊筛选
	if req.MyGroups {
		query = query.Joins("JOIN chat_group_members ON chat_groups.id = chat_group_members.group_id").
			Where("chat_group_members.user_id = ? AND chat_group_members.status = 1", userID)
	} else if !isAdmin {
		// 普通用户只能看到公开群聊或自己加入的群聊
		query = query.Where("is_public = true OR id IN (?)",
			s.db.Model(&models.ChatGroupMember{}).Select("group_id").Where("user_id = ? AND status = 1", userID))
	}

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("获取群聊总数失败: %w", err)
	}

	// 分页查询
	offset := (req.Page - 1) * req.PageSize
	if err := query.Preload("Creator").
		Preload("Members", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = 1").Preload("User")
		}).
		Offset(offset).Limit(req.PageSize).
		Order("created_at DESC").
		Find(&groups).Error; err != nil {
		return nil, fmt.Errorf("获取群聊列表失败: %w", err)
	}

	// 转换响应
	var groupResponses []dto.ChatGroupResponse
	for _, group := range groups {
		groupResp := s.convertToGroupResponse(&group, userID)
		groupResponses = append(groupResponses, *groupResp)
	}

	totalPages := int(math.Ceil(float64(total) / float64(req.PageSize)))

	return &dto.PaginatedChatGroupResponse{
		Data:       groupResponses,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// GetGroupByID 获取群聊详情
func (s *ChatService) GetGroupByID(groupID, userID uint) (*dto.ChatGroupResponse, error) {
	var group models.ChatGroup
	if err := s.db.Where("id = ? AND status = 1", groupID).
		Preload("Creator").
		Preload("Members", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = 1").Preload("User").Preload("Inviter")
		}).
		First(&group).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("群聊不存在")
		}
		return nil, fmt.Errorf("获取群聊失败: %w", err)
	}

	// 检查用户是否有查看权限
	if !group.IsPublic && userID > 0 {
		var member models.ChatGroupMember
		if err := s.db.Where("group_id = ? AND user_id = ? AND status = 1", groupID, userID).
			First(&member).Error; err != nil {
			return nil, errors.New("您没有查看此群聊的权限")
		}
	}

	return s.convertToGroupResponse(&group, userID), nil
}

// InviteToGroup 邀请用户加入群聊（管理员权限）
func (s *ChatService) InviteToGroup(groupID uint, req *dto.InviteToGroupRequest, inviterID uint) error {
	// 检查群聊是否存在
	var group models.ChatGroup
	if err := s.db.First(&group, groupID).Error; err != nil {
		return errors.New("群聊不存在")
	}

	// 检查邀请者权限
	var inviterMember models.ChatGroupMember
	if err := s.db.Where("group_id = ? AND user_id = ? AND status = 1", groupID, inviterID).
		First(&inviterMember).Error; err != nil {
		return errors.New("您不是群成员，无法邀请他人")
	}

	if inviterMember.Role != "admin" {
		return errors.New("只有群管理员可以邀请他人")
	}

	// 检查群成员数量限制
	var memberCount int64
	s.db.Model(&models.ChatGroupMember{}).Where("group_id = ? AND status = 1", groupID).Count(&memberCount)
	if int(memberCount)+len(req.UserIDs) > group.MaxMembers {
		return errors.New("邀请人数超过群聊最大成员限制")
	}

	tx := s.db.Begin()

	for _, userID := range req.UserIDs {
		// 检查用户是否存在
		var user models.User
		if err := tx.First(&user, userID).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("用户ID %d 不存在", userID)
		}

		// 检查用户是否已在群中
		var existingMember models.ChatGroupMember
		if err := tx.Where("group_id = ? AND user_id = ?", groupID, userID).First(&existingMember).Error; err == nil {
			if existingMember.Status == 1 {
				continue // 用户已在群中，跳过
			}
		}

		// 检查是否已有待处理的邀请
		var existingInvitation models.ChatInvitation
		if err := tx.Where("group_id = ? AND invitee_id = ? AND status = 'pending'", groupID, userID).
			First(&existingInvitation).Error; err == nil {
			continue // 已有待处理邀请，跳过
		}

		// 创建邀请
		invitation := models.ChatInvitation{
			GroupID:   groupID,
			InviterID: inviterID,
			InviteeID: userID,
			Status:    "pending",
			Message:   req.Message,
			ExpiresAt: time.Now().Add(7 * 24 * time.Hour), // 7天后过期
		}

		if err := tx.Create(&invitation).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("创建邀请失败: %w", err)
		}
	}

	return tx.Commit().Error
}

// RespondToInvitation 响应群聊邀请
func (s *ChatService) RespondToInvitation(invitationID uint, req *dto.RespondToInvitationRequest, userID uint) error {
	var invitation models.ChatInvitation
	if err := s.db.Where("id = ? AND invitee_id = ?", invitationID, userID).
		Preload("Group").First(&invitation).Error; err != nil {
		return errors.New("邀请不存在或无权操作")
	}

	if invitation.Status != "pending" {
		return errors.New("邀请已处理")
	}

	if time.Now().After(invitation.ExpiresAt) {
		return errors.New("邀请已过期")
	}

	tx := s.db.Begin()

	// 更新邀请状态
	invitation.Status = req.Action + "ed" // accepted 或 rejected
	if err := tx.Save(&invitation).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("更新邀请状态失败: %w", err)
	}

	if req.Action == "accept" {
		// 检查群成员数量限制
		var memberCount int64
		tx.Model(&models.ChatGroupMember{}).Where("group_id = ? AND status = 1", invitation.GroupID).Count(&memberCount)
		if int(memberCount) >= invitation.Group.MaxMembers {
			tx.Rollback()
			return errors.New("群聊已满，无法加入")
		}

		// 加入群聊
		member := models.ChatGroupMember{
			GroupID:   invitation.GroupID,
			UserID:    userID,
			Role:      "member",
			Status:    1,
			JoinedAt:  time.Now(),
			InviterID: invitation.InviterID,
		}

		if err := tx.Create(&member).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("加入群聊失败: %w", err)
		}

		// 发送系统消息
		var user models.User
		tx.First(&user, userID)
		systemMessage := models.ChatMessage{
			GroupID:     invitation.GroupID,
			SenderID:    userID,
			Content:     fmt.Sprintf("%s 加入了群聊", user.RealName),
			MessageType: "system",
			Status:      1,
		}
		tx.Create(&systemMessage)
	}

	return tx.Commit().Error
}

// SendMessage 发送消息
func (s *ChatService) SendMessage(groupID uint, req *dto.SendMessageRequest, senderID uint) (*dto.ChatMessageResponse, error) {
	// 检查用户是否是群成员
	var member models.ChatGroupMember
	if err := s.db.Where("group_id = ? AND user_id = ? AND status = 1", groupID, senderID).
		First(&member).Error; err != nil {
		return nil, errors.New("您不是群成员，无法发送消息")
	}

	// 检查是否被禁言
	if member.MuteUntil != nil && time.Now().Before(*member.MuteUntil) {
		return nil, errors.New("您已被禁言，无法发送消息")
	}

	// 创建消息
	message := models.ChatMessage{
		GroupID:     groupID,
		SenderID:    senderID,
		Content:     req.Content,
		MessageType: req.MessageType,
		FileURL:     req.FileURL,
		FileName:    req.FileName,
		FileSize:    req.FileSize,
		ReplyToID:   req.ReplyToID,
		Status:      1,
	}

	if err := s.db.Create(&message).Error; err != nil {
		return nil, fmt.Errorf("发送消息失败: %w", err)
	}

	// 获取完整消息信息
	return s.GetMessageByID(message.ID, senderID)
}

// GetMessageList 获取消息列表
func (s *ChatService) GetMessageList(groupID uint, req *dto.MessageQueryRequest, userID uint) (*dto.PaginatedChatMessageResponse, error) {
	// 检查用户权限
	var member models.ChatGroupMember
	if err := s.db.Where("group_id = ? AND user_id = ? AND status = 1", groupID, userID).
		First(&member).Error; err != nil {
		return nil, errors.New("您不是群成员，无法查看消息")
	}

	var messages []models.ChatMessage
	var total int64

	query := s.db.Model(&models.ChatMessage{}).Where("group_id = ? AND status = 1", groupID)

	// 时间筛选
	if req.BeforeTime != "" {
		if beforeTime, err := time.Parse(time.RFC3339, req.BeforeTime); err == nil {
			query = query.Where("created_at < ?", beforeTime)
		}
	}

	// 关键词搜索
	if req.Keyword != "" {
		query = query.Where("content LIKE ?", "%"+req.Keyword+"%")
	}

	// 计算总数
	query.Count(&total)

	// 分页查询（按时间倒序）
	offset := (req.Page - 1) * req.PageSize
	if err := query.Preload("Sender").
		Preload("ReplyTo").
		Preload("ReplyTo.Sender").
		Offset(offset).Limit(req.PageSize).
		Order("created_at DESC").
		Find(&messages).Error; err != nil {
		return nil, fmt.Errorf("获取消息列表失败: %w", err)
	}

	// 转换响应
	var messageResponses []dto.ChatMessageResponse
	for _, message := range messages {
		messageResp := s.convertToMessageResponse(&message, userID)
		messageResponses = append(messageResponses, *messageResp)
	}

	totalPages := int(math.Ceil(float64(total) / float64(req.PageSize)))
	hasMore := req.Page < totalPages

	return &dto.PaginatedChatMessageResponse{
		Data:       messageResponses,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
		HasMore:    hasMore,
	}, nil
}

// GetMessageByID 获取消息详情
func (s *ChatService) GetMessageByID(messageID, userID uint) (*dto.ChatMessageResponse, error) {
	var message models.ChatMessage
	if err := s.db.Where("id = ? AND status = 1", messageID).
		Preload("Sender").
		Preload("ReplyTo").
		Preload("ReplyTo.Sender").
		First(&message).Error; err != nil {
		return nil, errors.New("消息不存在")
	}

	return s.convertToMessageResponse(&message, userID), nil
}

// MarkMessageAsRead 标记消息为已读
func (s *ChatService) MarkMessageAsRead(messageID, userID uint) error {
	// 检查消息是否存在
	var message models.ChatMessage
	if err := s.db.First(&message, messageID).Error; err != nil {
		return errors.New("消息不存在")
	}

	// 检查是否已读
	var readRecord models.ChatMessageRead
	if err := s.db.Where("message_id = ? AND user_id = ?", messageID, userID).
		First(&readRecord).Error; err == nil {
		return nil // 已读，直接返回
	}

	// 创建已读记录
	readRecord = models.ChatMessageRead{
		MessageID: messageID,
		UserID:    userID,
		ReadAt:    time.Now(),
	}

	if err := s.db.Create(&readRecord).Error; err != nil {
		return fmt.Errorf("标记已读失败: %w", err)
	}

	// 更新消息已读数
	s.db.Model(&message).Update("read_count", gorm.Expr("read_count + 1"))

	return nil
}

// GetMyInvitations 获取我的邀请列表
func (s *ChatService) GetMyInvitations(userID uint, status string) ([]dto.ChatInvitationResponse, error) {
	var invitations []models.ChatInvitation

	query := s.db.Where("invitee_id = ?", userID)
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Preload("Group").
		Preload("Inviter").
		Order("created_at DESC").
		Find(&invitations).Error; err != nil {
		return nil, fmt.Errorf("获取邀请列表失败: %w", err)
	}

	var responses []dto.ChatInvitationResponse
	for _, invitation := range invitations {
		responses = append(responses, s.convertToInvitationResponse(&invitation))
	}

	return responses, nil
}

// GetChatStats 获取聊天统计
func (s *ChatService) GetChatStats(userID uint) (*dto.ChatStatsResponse, error) {
	var stats dto.ChatStatsResponse

	// 总群聊数
	s.db.Model(&models.ChatGroup{}).Where("status = 1").Count(&stats.TotalGroups)

	// 我的群聊数
	s.db.Model(&models.ChatGroup{}).
		Joins("JOIN chat_group_members ON chat_groups.id = chat_group_members.group_id").
		Where("chat_group_members.user_id = ? AND chat_group_members.status = 1", userID).
		Count(&stats.MyGroups)

	// 未读消息数（简化计算）
	var myGroupIDs []uint
	s.db.Model(&models.ChatGroupMember{}).
		Where("user_id = ? AND status = 1", userID).
		Pluck("group_id", &myGroupIDs)

	if len(myGroupIDs) > 0 {
		// 获取最后阅读时间后的消息数
		s.db.Model(&models.ChatMessage{}).
			Where("group_id IN ? AND sender_id != ? AND status = 1", myGroupIDs, userID).
			Count(&stats.UnreadMessages)
	}

	// 待处理邀请数
	s.db.Model(&models.ChatInvitation{}).
		Where("invitee_id = ? AND status = 'pending'", userID).
		Count(&stats.PendingInvitations)

	return &stats, nil
}

// 辅助方法：转换群聊响应
func (s *ChatService) convertToGroupResponse(group *models.ChatGroup, userID uint) *dto.ChatGroupResponse {
	resp := &dto.ChatGroupResponse{
		ID:          group.ID,
		Name:        group.Name,
		Description: group.Description,
		Avatar:      group.Avatar,
		Type:        group.Type,
		Status:      group.Status,
		MaxMembers:  group.MaxMembers,
		CreatorID:   group.CreatorID,
		CommunityID: group.CommunityID,
		IsPublic:    group.IsPublic,
		MemberCount: len(group.Members),
		CreatedAt:   group.CreatedAt,
		UpdatedAt:   group.UpdatedAt,
		Creator: dto.UserSimpleResponse{
			ID:       group.Creator.ID,
			Username: group.Creator.Username,
			RealName: group.Creator.RealName,
			Avatar:   group.Creator.Avatar,
			Role:     group.Creator.Role,
		},
	}

	// 获取当前用户在群中的角色
	for _, member := range group.Members {
		if member.UserID == userID {
			resp.MyRole = member.Role
			break
		}
	}

	// 转换成员信息
	for _, member := range group.Members {
		memberResp := dto.ChatGroupMemberResponse{
			ID:        member.ID,
			GroupID:   member.GroupID,
			UserID:    member.UserID,
			Role:      member.Role,
			Status:    member.Status,
			JoinedAt:  member.JoinedAt,
			InviterID: member.InviterID,
			MuteUntil: member.MuteUntil,
			User: dto.UserSimpleResponse{
				ID:       member.User.ID,
				Username: member.User.Username,
				RealName: member.User.RealName,
				Avatar:   member.User.Avatar,
				Role:     member.User.Role,
			},
		}
		resp.Members = append(resp.Members, memberResp)
	}

	return resp
}

// 辅助方法：转换消息响应
func (s *ChatService) convertToMessageResponse(message *models.ChatMessage, userID uint) *dto.ChatMessageResponse {
	resp := &dto.ChatMessageResponse{
		ID:          message.ID,
		GroupID:     message.GroupID,
		SenderID:    message.SenderID,
		Content:     message.Content,
		MessageType: message.MessageType,
		FileURL:     message.FileURL,
		FileName:    message.FileName,
		FileSize:    message.FileSize,
		ReplyToID:   message.ReplyToID,
		Status:      message.Status,
		ReadCount:   message.ReadCount,
		CreatedAt:   message.CreatedAt,
		UpdatedAt:   message.UpdatedAt,
		Sender: dto.UserSimpleResponse{
			ID:       message.Sender.ID,
			Username: message.Sender.Username,
			RealName: message.Sender.RealName,
			Avatar:   message.Sender.Avatar,
			Role:     message.Sender.Role,
		},
	}

	// 回复消息
	if message.ReplyTo != nil {
		replyResp := &dto.ChatMessageResponse{
			ID:          message.ReplyTo.ID,
			Content:     message.ReplyTo.Content,
			MessageType: message.ReplyTo.MessageType,
			CreatedAt:   message.ReplyTo.CreatedAt,
			Sender: dto.UserSimpleResponse{
				ID:       message.ReplyTo.Sender.ID,
				Username: message.ReplyTo.Sender.Username,
				RealName: message.ReplyTo.Sender.RealName,
				Avatar:   message.ReplyTo.Sender.Avatar,
			},
		}
		resp.ReplyTo = replyResp
	}

	// 检查是否已读
	var readRecord models.ChatMessageRead
	if err := s.db.Where("message_id = ? AND user_id = ?", message.ID, userID).
		First(&readRecord).Error; err == nil {
		resp.IsRead = true
	}

	return resp
}

// 辅助方法：转换邀请响应
func (s *ChatService) convertToInvitationResponse(invitation *models.ChatInvitation) dto.ChatInvitationResponse {
	return dto.ChatInvitationResponse{
		ID:        invitation.ID,
		GroupID:   invitation.GroupID,
		InviterID: invitation.InviterID,
		InviteeID: invitation.InviteeID,
		Status:    invitation.Status,
		Message:   invitation.Message,
		ExpiresAt: invitation.ExpiresAt,
		CreatedAt: invitation.CreatedAt,
		Group: dto.ChatGroupResponse{
			ID:          invitation.Group.ID,
			Name:        invitation.Group.Name,
			Description: invitation.Group.Description,
			Avatar:      invitation.Group.Avatar,
			Type:        invitation.Group.Type,
		},
		Inviter: dto.UserSimpleResponse{
			ID:       invitation.Inviter.ID,
			Username: invitation.Inviter.Username,
			RealName: invitation.Inviter.RealName,
			Avatar:   invitation.Inviter.Avatar,
			Role:     invitation.Inviter.Role,
		},
	}
}
