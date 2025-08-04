package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	
	"smart-property-backend/internal/config"
)

// CORS 跨域中间件
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		corsConfig := config.AppConfig.CORS

		origin := c.Request.Header.Get("Origin")
		
		// 检查是否允许该来源
		if isOriginAllowed(origin, corsConfig.AllowOrigins) {
			c.Header("Access-Control-Allow-Origin", origin)
		}

		// 设置允许的方法
		c.Header("Access-Control-Allow-Methods", strings.Join(corsConfig.AllowMethods, ", "))
		
		// 设置允许的头部
		c.Header("Access-Control-Allow-Headers", strings.Join(corsConfig.AllowHeaders, ", "))
		
		// 设置暴露的头部
		if len(corsConfig.ExposeHeaders) > 0 {
			c.Header("Access-Control-Expose-Headers", strings.Join(corsConfig.ExposeHeaders, ", "))
		}
		
		// 设置是否允许凭证
		if corsConfig.AllowCredentials {
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		
		// 设置预检请求的缓存时间
		if corsConfig.MaxAge > 0 {
			c.Header("Access-Control-Max-Age", string(rune(corsConfig.MaxAge)))
		}

		// 处理预检请求
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// isOriginAllowed 检查来源是否被允许
func isOriginAllowed(origin string, allowedOrigins []string) bool {
	for _, allowed := range allowedOrigins {
		if allowed == "*" || allowed == origin {
			return true
		}
	}
	return false
}
