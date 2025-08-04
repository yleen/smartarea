package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"smart-property-backend/internal/logger"
	"smart-property-backend/pkg/jwt"
	"smart-property-backend/pkg/response"
)

const (
	AuthUserKey = "auth_user"
)

// JWTAuth JWT认证中间件
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := getTokenFromHeader(c)
		if token == "" {
			response.Unauthorized(c, "未提供认证token")
			c.Abort()
			return
		}

		claims, err := jwt.ParseToken(token)
		if err != nil {
			logger.Logger.Warn("JWT token解析失败",
				zap.String("token", token),
				zap.String("error", err.Error()),
				zap.String("trace_id", GetTraceID(c)),
			)
			response.Unauthorized(c, "无效的token")
			c.Abort()
			return
		}

		// 将用户信息存储到上下文
		c.Set(AuthUserKey, claims)
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("user_role", claims.Role)

		c.Next()
	}
}

// OptionalJWTAuth 可选的JWT认证中间件
func OptionalJWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := getTokenFromHeader(c)
		if token != "" {
			claims, err := jwt.ParseToken(token)
			if err == nil {
				c.Set(AuthUserKey, claims)
				c.Set("user_id", claims.UserID)
				c.Set("username", claims.Username)
				c.Set("user_role", claims.Role)
			}
		}
		c.Next()
	}
}

// RequireRole 角色权限中间件
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := GetUserRole(c)
		if userRole == "" {
			response.Unauthorized(c, "未认证用户")
			c.Abort()
			return
		}

		// 检查角色权限
		hasPermission := false
		for _, role := range roles {
			if userRole == role {
				hasPermission = true
				break
			}
		}

		if !hasPermission {
			logger.Logger.Warn("用户权限不足",
				zap.String("user_role", userRole),
				zap.Strings("required_roles", roles),
				zap.String("trace_id", GetTraceID(c)),
			)
			response.Forbidden(c, "权限不足")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAdmin 需要管理员权限
func RequireAdmin() gin.HandlerFunc {
	return RequireRole("admin")
}

// RequireManagerOrAdmin 需要管理员或经理权限
func RequireManagerOrAdmin() gin.HandlerFunc {
	return RequireRole("admin", "manager")
}

// getTokenFromHeader 从请求头获取token
func getTokenFromHeader(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}

	// 支持 "Bearer token" 格式
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) == 2 && parts[0] == "Bearer" {
		return parts[1]
	}

	// 直接使用token
	return authHeader
}

// GetCurrentUser 获取当前登录用户信息
func GetCurrentUser(c *gin.Context) (*jwt.Claims, bool) {
	if claims, exists := c.Get(AuthUserKey); exists {
		if userClaims, ok := claims.(*jwt.Claims); ok {
			return userClaims, true
		}
	}
	return nil, false
}

// GetUserID 获取当前用户ID
func GetUserID(c *gin.Context) uint {
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(uint); ok {
			return id
		}
	}
	return 0
}

// GetUsername 获取当前用户名
func GetUsername(c *gin.Context) string {
	if username, exists := c.Get("username"); exists {
		if name, ok := username.(string); ok {
			return name
		}
	}
	return ""
}

// GetUserRole 获取当前用户角色
func GetUserRole(c *gin.Context) string {
	if role, exists := c.Get("user_role"); exists {
		if userRole, ok := role.(string); ok {
			return userRole
		}
	}
	return ""
}

// IsAdmin 判断是否为管理员
func IsAdmin(c *gin.Context) bool {
	return GetUserRole(c) == "admin"
}

// IsManager 判断是否为经理
func IsManager(c *gin.Context) bool {
	role := GetUserRole(c)
	return role == "admin" || role == "manager"
}
