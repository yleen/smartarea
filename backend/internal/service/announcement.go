package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"smart-property-backend/internal/database"
	"smart-property-backend/internal/dto"
	"smart-property-backend/internal/models"
)

type AnnouncementService struct {
	db *gorm.DB
}

func NewAnnouncementService() *AnnouncementService {
	return &AnnouncementService{
		db: database.GetDB(),
	}
}

// CreateAnnouncement 创建公告
func (s *AnnouncementService) CreateAnnouncement(req *dto.CreateAnnouncementRequest, authorID uint) (*dto.AnnouncementInfo, error) {
	// 转换tags和attachments为JSON字符串
	tagsJSON, _ := json.Marshal(req.Tags)
	attachmentsJSON, _ := json.Marshal(req.Attachments)

	// 如果没有设置发布时间，默认为当前时间
	publishAt := req.PublishAt
	if publishAt == nil {
		now := time.Now()
		publishAt = &now
	}

	announcement := models.Announcement{
		Title:       req.Title,
		Content:     req.Content,
		Summary:     req.Summary,
		Type:        req.Type,
		Status:      1, // 默认发布状态
		Priority:    req.Priority,
		PublishAt:   publishAt,
		ExpireAt:    req.ExpireAt,
		IsTop:       req.IsTop,
		AuthorID:    authorID,
		CommunityID: req.CommunityID,
		Tags:        string(tagsJSON),
		Attachments: string(attachmentsJSON),
	}

	// 如果Type为空，设置默认值
	if announcement.Type == "" {
		announcement.Type = "normal"
	}

	if err := s.db.Create(&announcement).Error; err != nil {
		return nil, fmt.Errorf("创建公告失败: %w", err)
	}

	// 预加载关联数据
	if err := s.db.Preload("Author").Preload("Community").First(&announcement, announcement.ID).Error; err != nil {
		return nil, fmt.Errorf("获取公告信息失败: %w", err)
	}

	return s.modelToAnnouncementInfo(&announcement, 0), nil
}

// GetAnnouncementList 获取公告列表
func (s *AnnouncementService) GetAnnouncementList(req *dto.AnnouncementQueryRequest, userID uint, isAdmin bool) (*dto.PageResponse, error) {
	var announcements []models.Announcement
	var total int64

	db := s.db.Model(&models.Announcement{})

	// 如果不是管理员，只能看到已发布的公告
	if !isAdmin {
		db = db.Where("status = ?", 1)
		// 还要检查发布时间和过期时间
		now := time.Now()
		db = db.Where("(publish_at IS NULL OR publish_at <= ?) AND (expire_at IS NULL OR expire_at > ?)", now, now)
	}

	// 类型筛选
	if req.Type != "" {
		db = db.Where("type = ?", req.Type)
	}

	// 优先级筛选
	if req.Priority != nil {
		db = db.Where("priority = ?", *req.Priority)
	}

	// 置顶筛选
	if req.IsTop != nil {
		db = db.Where("is_top = ?", *req.IsTop)
	}

	// 小区筛选
	if req.CommunityID != nil {
		db = db.Where("community_id = ? OR community_id IS NULL", *req.CommunityID)
	}

	// 作者筛选
	if req.AuthorID != nil {
		db = db.Where("author_id = ?", *req.AuthorID)
	}

	// 标签筛选
	if req.Tag != "" {
		db = db.Where("tags LIKE ?", "%\""+req.Tag+"\"%")
	}

	// 关键词搜索
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		db = db.Where("title LIKE ? OR content LIKE ? OR summary LIKE ?", keyword, keyword, keyword)
	}

	// 日期范围筛选
	if req.StartDate != "" {
		db = db.Where("created_at >= ?", req.StartDate+" 00:00:00")
	}
	if req.EndDate != "" {
		db = db.Where("created_at <= ?", req.EndDate+" 23:59:59")
	}

	// 状态筛选（仅管理员）
	if isAdmin && req.Status != nil {
		db = db.Where("status = ?", *req.Status)
	}

	// 获取总数
	if err := db.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("获取公告总数失败: %w", err)
	}

	// 分页查询，置顶的排在前面，然后按发布时间倒序
	offset := (req.Page - 1) * req.PageSize
	if err := db.Preload("Author").Preload("Community").
		Offset(offset).Limit(req.PageSize).
		Order("is_top DESC, publish_at DESC, created_at DESC").
		Find(&announcements).Error; err != nil {
		return nil, fmt.Errorf("查询公告列表失败: %w", err)
	}

	// 转换为DTO，并获取用户查看状态
	items := make([]*dto.AnnouncementListItem, 0, len(announcements))
	for _, announcement := range announcements {
		item := s.modelToAnnouncementListItem(&announcement, userID)
		items = append(items, item)
	}

	// 计算总页数
	pages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		pages++
	}

	return &dto.PageResponse{
		List:     items,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Pages:    pages,
	}, nil
}

// GetAnnouncementByID 根据ID获取公告详情
func (s *AnnouncementService) GetAnnouncementByID(id uint, userID uint, isAdmin bool) (*dto.AnnouncementInfo, error) {
	var announcement models.Announcement

	db := s.db.Preload("Author").Preload("Community")

	// 如果不是管理员，只能查看已发布的公告
	if !isAdmin {
		now := time.Now()
		db = db.Where("status = ? AND (publish_at IS NULL OR publish_at <= ?) AND (expire_at IS NULL OR expire_at > ?)", 1, now, now)
	}

	if err := db.First(&announcement, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("公告不存在或无权限查看")
		}
		return nil, fmt.Errorf("查询公告失败: %w", err)
	}

	// 如果是普通用户查看，增加浏览次数并记录查看记录
	if !isAdmin && userID > 0 {
		s.recordView(id, userID)
	}

	return s.modelToAnnouncementInfo(&announcement, userID), nil
}

// UpdateAnnouncement 更新公告
func (s *AnnouncementService) UpdateAnnouncement(id uint, req *dto.UpdateAnnouncementRequest, userID uint) (*dto.AnnouncementInfo, error) {
	var announcement models.Announcement
	if err := s.db.First(&announcement, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("公告不存在")
		}
		return nil, fmt.Errorf("查询公告失败: %w", err)
	}

	// 更新字段
	updates := make(map[string]interface{})

	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.Summary != "" {
		updates["summary"] = req.Summary
	}
	if req.Type != "" {
		updates["type"] = req.Type
	}
	if req.Priority >= 0 {
		updates["priority"] = req.Priority
	}
	if req.PublishAt != nil {
		updates["publish_at"] = req.PublishAt
	}
	if req.ExpireAt != nil {
		updates["expire_at"] = req.ExpireAt
	}
	updates["is_top"] = req.IsTop

	if req.CommunityID != nil {
		updates["community_id"] = req.CommunityID
	}

	if req.Tags != nil {
		tagsJSON, _ := json.Marshal(req.Tags)
		updates["tags"] = string(tagsJSON)
	}
	if req.Attachments != nil {
		attachmentsJSON, _ := json.Marshal(req.Attachments)
		updates["attachments"] = string(attachmentsJSON)
	}

	if err := s.db.Model(&announcement).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("更新公告失败: %w", err)
	}

	// 重新获取更新后的数据
	if err := s.db.Preload("Author").Preload("Community").First(&announcement, id).Error; err != nil {
		return nil, fmt.Errorf("获取更新后的公告信息失败: %w", err)
	}

	return s.modelToAnnouncementInfo(&announcement, userID), nil
}

// DeleteAnnouncement 删除公告
func (s *AnnouncementService) DeleteAnnouncement(id uint) error {
	result := s.db.Delete(&models.Announcement{}, id)
	if result.Error != nil {
		return fmt.Errorf("删除公告失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.New("公告不存在")
	}

	// 同时删除相关的查看记录
	s.db.Where("announcement_id = ?", id).Delete(&models.AnnouncementView{})

	return nil
}

// UpdateAnnouncementStatus 更新公告状态
func (s *AnnouncementService) UpdateAnnouncementStatus(id uint, status int) error {
	result := s.db.Model(&models.Announcement{}).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return fmt.Errorf("更新公告状态失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.New("公告不存在")
	}
	return nil
}

// GetAnnouncementStats 获取公告统计信息
func (s *AnnouncementService) GetAnnouncementStats() (*dto.AnnouncementStatsResponse, error) {
	stats := &dto.AnnouncementStatsResponse{}

	// 总公告数
	s.db.Model(&models.Announcement{}).Count(&stats.TotalCount)

	// 已发布数
	s.db.Model(&models.Announcement{}).Where("status = ?", 1).Count(&stats.PublishedCount)

	// 草稿数
	s.db.Model(&models.Announcement{}).Where("status = ?", 0).Count(&stats.DraftCount)

	// 置顶数
	s.db.Model(&models.Announcement{}).Where("is_top = ?", true).Count(&stats.TopCount)

	// 今日浏览量
	today := time.Now().Format("2006-01-02")
	s.db.Model(&models.AnnouncementView{}).Where("DATE(viewed_at) = ?", today).Count(&stats.TodayViews)

	return stats, nil
}

// recordView 记录查看记录并增加浏览次数
func (s *AnnouncementService) recordView(announcementID, userID uint) {
	// 检查用户今天是否已经查看过
	today := time.Now().Format("2006-01-02")
	var count int64
	s.db.Model(&models.AnnouncementView{}).
		Where("announcement_id = ? AND user_id = ? AND DATE(viewed_at) = ?", announcementID, userID, today).
		Count(&count)

	if count == 0 {
		// 记录查看记录
		view := models.AnnouncementView{
			AnnouncementID: announcementID,
			UserID:         userID,
			ViewedAt:       time.Now(),
		}
		s.db.Create(&view)

		// 增加浏览次数
		s.db.Model(&models.Announcement{}).Where("id = ?", announcementID).
			Update("view_count", gorm.Expr("view_count + 1"))
	}
}

// isUserViewed 检查用户是否已查看公告
func (s *AnnouncementService) isUserViewed(announcementID, userID uint) bool {
	if userID == 0 {
		return false
	}

	var count int64
	s.db.Model(&models.AnnouncementView{}).
		Where("announcement_id = ? AND user_id = ?", announcementID, userID).
		Count(&count)

	return count > 0
}

// modelToAnnouncementInfo 将模型转换为详情DTO
func (s *AnnouncementService) modelToAnnouncementInfo(announcement *models.Announcement, userID uint) *dto.AnnouncementInfo {
	// 解析tags和attachments
	var tags []string
	var attachments []string
	json.Unmarshal([]byte(announcement.Tags), &tags)
	json.Unmarshal([]byte(announcement.Attachments), &attachments)

	info := &dto.AnnouncementInfo{
		ID:          announcement.ID,
		Title:       announcement.Title,
		Content:     announcement.Content,
		Summary:     announcement.Summary,
		Type:        announcement.Type,
		Status:      announcement.Status,
		Priority:    announcement.Priority,
		PublishAt:   announcement.PublishAt,
		ExpireAt:    announcement.ExpireAt,
		ViewCount:   announcement.ViewCount,
		IsTop:       announcement.IsTop,
		AuthorID:    announcement.AuthorID,
		CommunityID: announcement.CommunityID,
		Tags:        tags,
		Attachments: attachments,
		CreatedAt:   announcement.CreatedAt,
		UpdatedAt:   announcement.UpdatedAt,
		IsViewed:    s.isUserViewed(announcement.ID, userID),
	}

	// 设置作者信息
	if announcement.Author.ID > 0 {
		info.Author = &dto.AnnouncementAuthor{
			ID:       announcement.Author.ID,
			Username: announcement.Author.Username,
			RealName: announcement.Author.RealName,
			Role:     announcement.Author.Role,
		}
	}

	// 设置小区信息
	if announcement.Community != nil && announcement.Community.ID > 0 {
		info.Community = &dto.AnnouncementCommunity{
			ID:   announcement.Community.ID,
			Name: announcement.Community.Name,
		}
	}

	return info
}

// modelToAnnouncementListItem 将模型转换为列表项DTO
func (s *AnnouncementService) modelToAnnouncementListItem(announcement *models.Announcement, userID uint) *dto.AnnouncementListItem {
	// 解析tags
	var tags []string
	json.Unmarshal([]byte(announcement.Tags), &tags)

	item := &dto.AnnouncementListItem{
		ID:        announcement.ID,
		Title:     announcement.Title,
		Summary:   announcement.Summary,
		Type:      announcement.Type,
		Status:    announcement.Status,
		Priority:  announcement.Priority,
		PublishAt: announcement.PublishAt,
		ViewCount: announcement.ViewCount,
		IsTop:     announcement.IsTop,
		Tags:      tags,
		CreatedAt: announcement.CreatedAt,
		IsViewed:  s.isUserViewed(announcement.ID, userID),
	}

	// 设置作者信息
	if announcement.Author.ID > 0 {
		item.Author = &dto.AnnouncementAuthor{
			ID:       announcement.Author.ID,
			Username: announcement.Author.Username,
			RealName: announcement.Author.RealName,
			Role:     announcement.Author.Role,
		}
	}

	// 设置小区信息
	if announcement.Community != nil && announcement.Community.ID > 0 {
		item.Community = &dto.AnnouncementCommunity{
			ID:   announcement.Community.ID,
			Name: announcement.Community.Name,
		}
	}

	return item
}
