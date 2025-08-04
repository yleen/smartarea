package service

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"smart-property-backend/internal/database"
	"smart-property-backend/internal/dto"
	"smart-property-backend/internal/models"
	"smart-property-backend/pkg/crypto"
	"smart-property-backend/pkg/jwt"
)

type UserService struct {
	db *gorm.DB
}

func NewUserService() *UserService {
	return &UserService{
		db: database.GetDB(),
	}
}

// Register 用户注册
func (s *UserService) Register(req *dto.RegisterRequest) (*dto.UserInfo, error) {
	// 检查用户名是否存在
	var existUser models.User
	if err := s.db.Where("username = ? OR email = ?", req.Username, req.Email).First(&existUser).Error; err == nil {
		if existUser.Username == req.Username {
			return nil, errors.New("用户名已存在")
		}
		if existUser.Email == req.Email {
			return nil, errors.New("邮箱已存在")
		}
	}

	// 检查手机号是否存在
	if req.Phone != "" {
		if err := s.db.Where("phone = ?", req.Phone).First(&existUser).Error; err == nil {
			return nil, errors.New("手机号已存在")
		}
	}

	// 加密密码
	hashedPassword, err := crypto.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	// 创建用户
	user := models.User{
		Username: req.Username,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: hashedPassword,
		RealName: req.RealName,
		Role:     "user",
		Status:   1,
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}

	return s.modelToUserInfo(&user), nil
}

// Login 用户登录
func (s *UserService) Login(req *dto.LoginRequest) (*dto.LoginResponse, error) {
	var user models.User
	
	// 查找用户（支持用户名、邮箱、手机号登录）
	if err := s.db.Where("username = ? OR email = ? OR phone = ?", 
		req.Username, req.Username, req.Username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 检查用户状态
	if user.Status != 1 {
		return nil, errors.New("用户已被禁用")
	}

	// 验证密码
	if !crypto.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("密码错误")
	}

	// 生成JWT token
	token, err := jwt.GenerateToken(user.ID, user.Username, user.Email, user.Role)
	if err != nil {
		return nil, fmt.Errorf("生成token失败: %w", err)
	}

	// 更新登录信息
	now := time.Now()
	if err := s.db.Model(&user).Updates(map[string]interface{}{
		"last_login_at": &now,
		"login_count":   gorm.Expr("login_count + 1"),
	}).Error; err != nil {
		// 记录日志但不影响登录
		// logger.Logger.Warn("更新登录信息失败", zap.Error(err))
	}

	// 重新查询用户信息（获取更新后的登录次数）
	s.db.First(&user, user.ID)

	return &dto.LoginResponse{
		Token:     token,
		ExpiresIn: 86400, // 24小时
		User:      *s.modelToUserInfo(&user),
	}, nil
}

// GetUserByID 根据ID获取用户信息
func (s *UserService) GetUserByID(userID uint) (*dto.UserInfo, error) {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	return s.modelToUserInfo(&user), nil
}

// UpdateProfile 更新用户信息
func (s *UserService) UpdateProfile(userID uint, req *dto.UpdateProfileRequest) (*dto.UserInfo, error) {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	// 检查邮箱唯一性
	if req.Email != "" && req.Email != user.Email {
		var count int64
		s.db.Model(&models.User{}).Where("email = ? AND id != ?", req.Email, userID).Count(&count)
		if count > 0 {
			return nil, errors.New("邮箱已存在")
		}
		user.Email = req.Email
	}

	// 检查手机号唯一性
	if req.Phone != "" && req.Phone != user.Phone {
		var count int64
		s.db.Model(&models.User{}).Where("phone = ? AND id != ?", req.Phone, userID).Count(&count)
		if count > 0 {
			return nil, errors.New("手机号已存在")
		}
		user.Phone = req.Phone
	}

	// 更新其他字段
	if req.RealName != "" {
		user.RealName = req.RealName
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	if err := s.db.Save(&user).Error; err != nil {
		return nil, fmt.Errorf("更新用户信息失败: %w", err)
	}

	return s.modelToUserInfo(&user), nil
}

// ChangePassword 修改密码
func (s *UserService) ChangePassword(userID uint, req *dto.ChangePasswordRequest) error {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("用户不存在")
	}

	// 验证旧密码
	if !crypto.CheckPassword(req.OldPassword, user.Password) {
		return errors.New("旧密码错误")
	}

	// 加密新密码
	hashedPassword, err := crypto.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	// 更新密码
	if err := s.db.Model(&user).Update("password", hashedPassword).Error; err != nil {
		return fmt.Errorf("修改密码失败: %w", err)
	}

	return nil
}

// GetUserList 获取用户列表
func (s *UserService) GetUserList(req *dto.PageRequest) (*dto.PageResponse, error) {
	var users []models.User
	var total int64

	db := s.db.Model(&models.User{})

	// 关键词搜索
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		db = db.Where("username LIKE ? OR email LIKE ? OR real_name LIKE ?", keyword, keyword, keyword)
	}

	// 状态筛选
	if req.Status != nil {
		db = db.Where("status = ?", *req.Status)
	}

	// 获取总数
	if err := db.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("获取用户总数失败: %w", err)
	}

	// 分页查询
	offset := (req.Page - 1) * req.PageSize
	if err := db.Offset(offset).Limit(req.PageSize).Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, fmt.Errorf("查询用户列表失败: %w", err)
	}

	// 转换为DTO
	userInfos := make([]*dto.UserInfo, 0, len(users))
	for _, user := range users {
		userInfos = append(userInfos, s.modelToUserInfo(&user))
	}

	// 计算总页数
	pages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		pages++
	}

	return &dto.PageResponse{
		List:     userInfos,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Pages:    pages,
	}, nil
}

// UpdateUserStatus 更新用户状态
func (s *UserService) UpdateUserStatus(userID uint, status int) error {
	if err := s.db.Model(&models.User{}).Where("id = ?", userID).Update("status", status).Error; err != nil {
		return fmt.Errorf("更新用户状态失败: %w", err)
	}
	return nil
}

// modelToUserInfo 将模型转换为DTO
func (s *UserService) modelToUserInfo(user *models.User) *dto.UserInfo {
	return &dto.UserInfo{
		ID:          user.ID,
		Username:    user.Username,
		Email:       user.Email,
		Phone:       user.Phone,
		Avatar:      user.Avatar,
		RealName:    user.RealName,
		Role:        user.Role,
		Status:      user.Status,
		LastLoginAt: user.LastLoginAt,
		LoginCount:  user.LoginCount,
		CreatedAt:   user.CreatedAt,
	}
}
