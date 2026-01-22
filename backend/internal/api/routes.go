package api

import (
	"tips-jira/internal/middleware"
	"tips-jira/internal/service"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, taskService *service.TaskService, tagService *service.TagService, userService *service.UserService) {
	// 初始化 handlers
	userHandler := NewUserHandler(userService)
	taskHandler := NewTaskHandler(taskService)
	tagHandler := NewTagHandler(tagService)

	// 公开路由（无需认证）
	api := r.Group("/api/v1")
	api.POST("/auth/register", userHandler.Register)
	api.POST("/auth/login", userHandler.Login)

	// 需要认证的路由
	authenticated := r.Group("/api/v1")
	authenticated.Use(middleware.AuthMiddleware(userService))
	{
		// 用户路由
		authenticated.GET("/profile", userHandler.GetProfile)

		// 任务路由
		authenticated.POST("/tasks", taskHandler.Create)
		authenticated.GET("/tasks", taskHandler.List)
		authenticated.GET("/tasks/:id", taskHandler.Get)
		authenticated.PUT("/tasks/:id", taskHandler.Update)
		authenticated.DELETE("/tasks/:id", taskHandler.Delete)

		// 标签路由
		authenticated.POST("/tags", tagHandler.Create)
		authenticated.GET("/tags", tagHandler.List)
		authenticated.DELETE("/tags/:id", tagHandler.Delete)

		// 统计路由
		authenticated.GET("/stats", taskHandler.Stats)
	}

	// 健康检查（无需认证）
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}
