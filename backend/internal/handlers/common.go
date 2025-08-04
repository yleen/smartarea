package handlers

import (
	"net/http"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
	
	"smart-property-backend/internal/config"
	"smart-property-backend/pkg/response"
)

// HealthCheck 健康检查
func HealthCheck(c *gin.Context) {
	data := gin.H{
		"status":    "ok",
		"timestamp": time.Now().Unix(),
		"version":   config.AppConfig.App.Version,
		"service":   config.AppConfig.App.Name,
	}
	
	response.Success(c, data)
}

// Ping 简单的ping接口
func Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
		"time":    time.Now().Unix(),
	})
}

// GetSystemInfo 获取系统信息
func GetSystemInfo(c *gin.Context) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	data := gin.H{
		"app": gin.H{
			"name":    config.AppConfig.App.Name,
			"version": config.AppConfig.App.Version,
			"mode":    config.AppConfig.App.Mode,
		},
		"system": gin.H{
			"go_version":     runtime.Version(),
			"go_routines":    runtime.NumGoroutine(),
			"memory_alloc":   m.Alloc,
			"memory_total":   m.TotalAlloc,
			"memory_sys":     m.Sys,
			"gc_num":         m.NumGC,
		},
		"timestamp": time.Now().Unix(),
	}

	response.Success(c, data)
}

// TestEndpoint 测试接口
func TestEndpoint(c *gin.Context) {
	data := gin.H{
		"message":   "这是一个测试接口",
		"timestamp": time.Now().Unix(),
		"client_ip": c.ClientIP(),
		"user_agent": c.Request.UserAgent(),
	}

	response.Success(c, data)
}
