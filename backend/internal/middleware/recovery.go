package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"smart-property-backend/internal/logger"
	"smart-property-backend/pkg/response"
)

// Recovery 错误恢复中间件
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		// 获取追踪信息
		traceID := GetTraceID(c)
		requestID := GetRequestID(c)

		// 记录panic信息
		logger.Logger.Error("Panic recovered",
			zap.Any("error", recovered),
			zap.String("trace_id", traceID),
			zap.String("request_id", requestID),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("client_ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
			zap.String("stack", string(debug.Stack())),
		)

		// 返回错误响应
		response.Error(c, http.StatusInternalServerError, "服务器内部错误", nil)
	})
}

// ErrorHandler 错误处理中间件
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 处理错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			
			// 获取追踪信息
			traceID := GetTraceID(c)
			requestID := GetRequestID(c)

			// 记录错误
			logger.Logger.Error("Request error",
				zap.Error(err),
				zap.String("trace_id", traceID),
				zap.String("request_id", requestID),
				zap.String("method", c.Request.Method),
				zap.String("path", c.Request.URL.Path),
				zap.String("client_ip", c.ClientIP()),
			)

			// 如果还没有响应，返回错误响应
			if !c.Writer.Written() {
				response.Error(c, http.StatusInternalServerError, err.Error(), nil)
			}
		}
	}
}
