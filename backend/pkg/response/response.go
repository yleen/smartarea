package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	
	"smart-property-backend/internal/middleware"
)

// Response 统一响应结构
type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	TraceID   string      `json:"trace_id,omitempty"`
	RequestID string      `json:"request_id,omitempty"`
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	response := Response{
		Code:      http.StatusOK,
		Message:   "success",
		Data:      data,
		TraceID:   middleware.GetTraceID(c),
		RequestID: middleware.GetRequestID(c),
	}
	
	c.JSON(http.StatusOK, response)
}

// Error 错误响应
func Error(c *gin.Context, code int, message string, data interface{}) {
	response := Response{
		Code:      code,
		Message:   message,
		Data:      data,
		TraceID:   middleware.GetTraceID(c),
		RequestID: middleware.GetRequestID(c),
	}
	
	c.JSON(code, response)
}

// BadRequest 400错误
func BadRequest(c *gin.Context, message string, data interface{}) {
	Error(c, http.StatusBadRequest, message, data)
}

// Unauthorized 401错误
func Unauthorized(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, message, nil)
}

// Forbidden 403错误
func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, message, nil)
}

// NotFound 404错误
func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, message, nil)
}

// InternalServerError 500错误
func InternalServerError(c *gin.Context, message string, data interface{}) {
	Error(c, http.StatusInternalServerError, message, data)
}

// Created 201响应
func Created(c *gin.Context, data interface{}) {
	response := Response{
		Code:      http.StatusCreated,
		Message:   "created",
		Data:      data,
		TraceID:   middleware.GetTraceID(c),
		RequestID: middleware.GetRequestID(c),
	}
	
	c.JSON(http.StatusCreated, response)
}

// NoContent 204响应
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}
