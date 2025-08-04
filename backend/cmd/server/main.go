package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"smart-property-backend/internal/config"
	"smart-property-backend/internal/database"
	"smart-property-backend/internal/logger"
	"smart-property-backend/internal/router"
)

func main() {
	// 加载配置
	if err := config.LoadConfig("./config"); err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化日志
	if err := logger.InitLogger(&config.AppConfig.Log); err != nil {
		log.Fatalf("初始化日志失败: %v", err)
	}
	defer logger.Sync()

	logger.Logger.Info("应用启动中...",
		zap.String("name", config.AppConfig.App.Name),
		zap.String("version", config.AppConfig.App.Version),
		zap.String("mode", config.AppConfig.App.Mode),
	)

	// 初始化数据库
	if err := database.InitDatabase(&config.AppConfig.Database); err != nil {
		logger.Logger.Fatal("初始化数据库失败", zap.Error(err))
	}
	defer database.CloseDatabase()

	// 设置路由
	r := router.SetupRouter()

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:    config.AppConfig.App.Port,
		Handler: r,
	}

	// 启动服务器
	go func() {
		logger.Logger.Info("服务器启动",
			zap.String("addr", srv.Addr),
			zap.String("mode", config.AppConfig.App.Mode),
		)
		
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Logger.Fatal("服务器启动失败", zap.Error(err))
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Logger.Info("服务器正在关闭...")

	// 优雅关闭服务器
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Logger.Fatal("服务器强制关闭", zap.Error(err))
	}

	logger.Logger.Info("服务器已关闭")
}
