package api

import (
	"tips-jira/internal/middleware"
	"tips-jira/internal/service"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, taskService *service.TaskService, tagService *service.TagService, userService *service.UserService, dayTaskService *service.DayTaskService, statisticsService *service.StatisticsService, emailService *service.EmailService) {
	// 初始化 handlers
	userHandler := NewUserHandler(userService)
	taskHandler := NewTaskHandler(taskService)
	taskHandler.SetDayTaskService(dayTaskService)
	tagHandler := NewTagHandler(tagService)
	dayTaskHandler := NewDayTaskHandler(dayTaskService)
	homeHandler := NewHomeHandler(dayTaskService, taskService)
	statisticsHandler := NewStatisticsHandler(statisticsService)
	emailHandler := NewEmailHandler(emailService, userService)

	// 公开路由（无需认证）
	api := r.Group("/api/v1")
	api.POST("/auth/register", userHandler.Register)
	api.POST("/auth/login", userHandler.Login)
	api.POST("/auth/send-code", emailHandler.SendVerificationCode)
	api.POST("/auth/register-with-code", emailHandler.RegisterWithEmailCode)
	api.POST("/auth/login-with-code", emailHandler.LoginWithEmailCode)

	// 需要认证的路由
	authenticated := r.Group("/api/v1")
	authenticated.Use(middleware.AuthMiddleware(userService))
	{
		// 首页路由
		authenticated.GET("/home", homeHandler.GetHome)

		// 用户路由
		authenticated.GET("/profile", userHandler.GetProfile)

		// 任务路由
		authenticated.POST("/tasks", taskHandler.Create)
		authenticated.GET("/tasks", taskHandler.List)
		authenticated.GET("/tasks/:id", taskHandler.Get)
		authenticated.GET("/tasks/:id/children", taskHandler.GetChildTasks)
		authenticated.PUT("/tasks/:id", taskHandler.Update)
		authenticated.DELETE("/tasks/:id", taskHandler.Delete)
		authenticated.PATCH("/tasks/:id/status", taskHandler.UpdateStatus)
		authenticated.POST("/tasks/update-expired", taskHandler.UpdateExpiredTasks)

		// 标签路由
		authenticated.POST("/tags", tagHandler.Create)
		authenticated.GET("/tags", tagHandler.List)
		authenticated.DELETE("/tags/:id", tagHandler.Delete)

		// 统计路由
		authenticated.GET("/stats", taskHandler.Stats)

		// 每日任务路由（新增）
		authenticated.GET("/day_tasks/today", dayTaskHandler.GetToday)
		authenticated.GET("/day_tasks", dayTaskHandler.GetByDate) // ?date=yyyy-mm-dd
		authenticated.POST("/day_tasks/:id/start", dayTaskHandler.Start)
		authenticated.POST("/day_tasks/:id/complete", dayTaskHandler.Complete)
		authenticated.POST("/day_tasks/:id/abandon", dayTaskHandler.Abandon)
		authenticated.GET("/day_tasks/stats", dayTaskHandler.Stats)

		// 统计路由
		authenticated.GET("/statistics/daily", statisticsHandler.GetDailyStats)
		authenticated.GET("/statistics/monthly", statisticsHandler.GetMonthlyStats)
		authenticated.GET("/statistics/overview", statisticsHandler.GetOverviewStats)
		authenticated.GET("/statistics/category", statisticsHandler.GetCategoryStats)
		authenticated.GET("/statistics/priority", statisticsHandler.GetPriorityStats)
	}

	// 健康检查（无需认证）
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}