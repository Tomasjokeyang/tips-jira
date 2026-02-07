package main

import (
	"fmt"
	"log"
	"tips-jira/internal/api"
	"tips-jira/internal/config"
	"tips-jira/internal/model"
	"tips-jira/internal/repository"
	"tips-jira/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化数据库
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	// 自动迁移数据库
	if err := db.AutoMigrate(&model.User{}, &model.Task{}, &model.Tag{}, &model.DayTask{}, &model.VerificationCode{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// 初始化 Repository
	dayTaskRepo := repository.NewDayTaskRepository(db)
	userRepo := repository.NewUserRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	tagRepo := repository.NewTagRepository(db)
	verificationCodeRepo := repository.NewVerificationCodeRepository(db)

	// 初始化 Service
	emailService := service.NewEmailService(verificationCodeRepo, cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPFrom)
	dayTaskService := service.NewDayTaskService(dayTaskRepo, taskRepo)
	userService := service.NewUserService(userRepo, emailService, cfg.JWTSecret)
	taskService := service.NewTaskService(taskRepo)
	tagService := service.NewTagService(tagRepo)
	statisticsService := service.NewStatisticsService(taskRepo, dayTaskRepo)

	// 初始化 Gin
	r := gin.Default()

	// 调试中间件 - 打印所有请求
	r.Use(func(c *gin.Context) {
		log.Printf("🔍 [%s] %s - Headers: %v", c.Request.Method, c.Request.URL.Path, c.Request.Header)
		c.Next()
		log.Printf("📤 Status: %d", c.Writer.Status())
	})

	// 配置 CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

	// 注册路由
	api.RegisterRoutes(r, taskService, tagService, userService, dayTaskService, statisticsService, emailService)

	// 启动服务器
	log.Printf("🚀 Server starting on %s", cfg.ServerAddr)
	log.Printf("📊 Database: MySQL %s:%s/%s", cfg.DBHost, cfg.DBPort, cfg.DBName)
	if err := r.Run(cfg.ServerAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
