package router

import (
	"github.com/gin-gonic/gin"
	
	"smart-property-backend/internal/config"
	"smart-property-backend/internal/middleware"
	"smart-property-backend/internal/handlers"
)

// SetupRouter 设置路由
func SetupRouter() *gin.Engine {
	// 设置Gin模式
	if config.AppConfig.App.Mode == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// 创建Gin实例
	r := gin.New()

	// 添加全局中间件
	r.Use(middleware.RequestTracing())  // 请求追踪
	r.Use(middleware.CORS())           // 跨域处理
	r.Use(middleware.ZapLogger())      // 日志记录
	r.Use(middleware.Recovery())       // 错误恢复
	r.Use(middleware.ErrorHandler())   // 错误处理

	// 健康检查
	r.GET("/health", handlers.HealthCheck)
	r.GET("/ping", handlers.Ping)

	// API版本分组
	v1 := r.Group("/api/v1")
	{
		// 公开路由（无需认证）
		setupPublicRoutes(v1)
		
		// 设置认证路由
		setupAuthRoutes(v1)
		
		// 设置用户管理路由
		setupUserRoutes(v1)
		
		// 设置公告路由
		setupAnnouncementRoutes(v1)
		
		// 设置聊天路由
		setupChatRoutes(v1)
		
		// 设置工单路由
		setupWorkOrderRoutes(v1)
		
		// 示例路由组
		setupExampleRoutes(v1)
	}

	return r
}

// setupPublicRoutes 设置公开路由
func setupPublicRoutes(rg *gin.RouterGroup) {
	announcementHandler := handlers.NewAnnouncementHandler()
	
	// 公开的公告接口
	public := rg.Group("/public")
	{
		public.GET("/announcements", announcementHandler.GetPublicAnnouncementList)
		public.GET("/announcements/:id", announcementHandler.GetPublicAnnouncementByID)
	}
}

// setupAuthRoutes 设置认证路由
func setupAuthRoutes(rg *gin.RouterGroup) {
	authHandler := handlers.NewAuthHandler()
	
	auth := rg.Group("/auth")
	{
		// 公开路由
		auth.POST("/login", authHandler.Login)
		auth.POST("/register", authHandler.Register)
		
		// 需要认证的路由
		authProtected := auth.Group("")
		authProtected.Use(middleware.JWTAuth())
		{
			authProtected.GET("/profile", authHandler.GetProfile)
			authProtected.PUT("/profile", authHandler.UpdateProfile)
			authProtected.POST("/change-password", authHandler.ChangePassword)
			authProtected.POST("/logout", authHandler.Logout)
		}
	}
}

// setupUserRoutes 设置用户管理路由
func setupUserRoutes(rg *gin.RouterGroup) {
	authHandler := handlers.NewAuthHandler()
	
	users := rg.Group("/users")
	users.Use(middleware.JWTAuth()) // 需要认证
	{
		// 管理员权限
		users.GET("", middleware.RequireAdmin(), authHandler.GetUserList)
		users.GET("/:id", middleware.RequireAdmin(), authHandler.GetUserInfo)
		users.PUT("/:id/status", middleware.RequireAdmin(), authHandler.UpdateUserStatus)
	}
}

// setupAnnouncementRoutes 设置公告路由
func setupAnnouncementRoutes(rg *gin.RouterGroup) {
	announcementHandler := handlers.NewAnnouncementHandler()
	
	announcements := rg.Group("/announcements")
	{
		// 需要认证的用户接口
		announcements.Use(middleware.JWTAuth())
		announcements.GET("", announcementHandler.GetAnnouncementList)
		announcements.GET("/:id", announcementHandler.GetAnnouncementByID)
		
		// 管理员权限接口
		admin := announcements.Group("")
		admin.Use(middleware.RequireManagerOrAdmin())
		{
			admin.POST("", announcementHandler.CreateAnnouncement)
			admin.PUT("/:id", announcementHandler.UpdateAnnouncement)
			admin.DELETE("/:id", announcementHandler.DeleteAnnouncement)
			admin.PUT("/:id/status", announcementHandler.UpdateAnnouncementStatus)
			admin.GET("/stats", announcementHandler.GetAnnouncementStats)
		}
	}
}

// setupChatRoutes 设置聊天路由
func setupChatRoutes(rg *gin.RouterGroup) {
	chatHandler := handlers.NewChatHandler()
	
	// 群聊管理
	groups := rg.Group("/groups")
	{
		// 需要认证的接口
		groups.Use(middleware.JWTAuth())
		groups.GET("", chatHandler.GetGroupList)               // 获取群聊列表
		groups.GET("/:id", chatHandler.GetGroupByID)           // 获取群聊详情
		groups.GET("/stats", chatHandler.GetChatStats)         // 获取聊天统计
		
		// 管理员权限接口（创建群聊）
		adminGroup := groups.Group("")
		adminGroup.Use(middleware.RequireManagerOrAdmin())
		{
			adminGroup.POST("", chatHandler.CreateGroup)                    // 创建群聊
			adminGroup.POST("/:id/invite", chatHandler.InviteToGroup)       // 邀请用户
		}
		
		// 群聊消息相关
		groups.GET("/:id/messages", chatHandler.GetMessageList)    // 获取消息列表
		groups.POST("/:id/messages", chatHandler.SendMessage)      // 发送消息
	}
	
	// 消息相关
	messages := rg.Group("/messages")
	messages.Use(middleware.JWTAuth())
	{
		messages.POST("/:id/read", chatHandler.MarkMessageAsRead)   // 标记消息已读
	}
	
	// 邀请相关
	invitations := rg.Group("/invitations")
	invitations.Use(middleware.JWTAuth())
	{
		invitations.GET("", chatHandler.GetMyInvitations)              // 获取我的邀请
		invitations.POST("/:id/respond", chatHandler.RespondToInvitation) // 响应邀请
	}
}

// setupWorkOrderRoutes 设置工单路由
func setupWorkOrderRoutes(rg *gin.RouterGroup) {
	workOrderHandler := handlers.NewWorkOrderHandler()
	
	workOrders := rg.Group("/work-orders")
	workOrders.Use(middleware.JWTAuth()) // 需要认证
	{
		// 通用接口（所有认证用户）
		workOrders.POST("", workOrderHandler.CreateWorkOrder)               // 创建工单
		workOrders.GET("", workOrderHandler.GetWorkOrderList)               // 获取工单列表
		workOrders.GET("/:id", workOrderHandler.GetWorkOrderByID)           // 获取工单详情
		workOrders.POST("/:id/comments", workOrderHandler.CreateWorkOrderComment) // 添加评论
		workOrders.PUT("/:id/status", workOrderHandler.UpdateWorkOrderStatus)     // 更新工单状态
		workOrders.GET("/stats", workOrderHandler.GetWorkOrderStats)             // 获取工单统计
		workOrders.GET("/notifications", workOrderHandler.GetWorkOrderNotifications) // 获取通知
		workOrders.PUT("/notifications/:id/read", workOrderHandler.MarkNotificationAsRead) // 标记通知已读
		
		// 管理员权限接口
		admin := workOrders.Group("")
		admin.Use(middleware.RequireManagerOrAdmin())
		{
			admin.PUT("/:id/assign", workOrderHandler.AssignWorkOrder)      // 分配工单
		}
	}
}

// setupExampleRoutes 设置示例路由
func setupExampleRoutes(rg *gin.RouterGroup) {
	example := rg.Group("/example")
	{
		example.GET("/info", handlers.GetSystemInfo)
		example.GET("/test", handlers.TestEndpoint)
	}
}
