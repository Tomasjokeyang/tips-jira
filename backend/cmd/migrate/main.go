package main

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 从环境变量或默认值获取数据库配置
	dbUser := getEnv("DB_USER", "root")
	dbPassword := getEnv("DB_PASSWORD", "123456")
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "3306")
	dbName := getEnv("DB_NAME", "tips_jira")

	// 初始化数据库
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser,
		dbPassword,
		dbHost,
		dbPort,
		dbName,
	)
	
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	fmt.Println("开始迁移周期任务字段...")

	// 手动迁移现有数据
	if err := migrateCycleTaskFields(db); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	fmt.Println("迁移完成！")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func migrateCycleTaskFields(db *gorm.DB) error {
	// 检查是否已经有新的字段
	var columns []struct {
		Field string
		Type  string
	}

	if err := db.Raw("SHOW COLUMNS FROM tasks").Scan(&columns).Error; err != nil {
		return err
	}

	hasIsCycleTask := false
	hasCycleTimeType := false
	hasCycleTotal := false
	hasCycleDone := false
	hasCycleFailed := false
	hasHasStarted := false

	for _, col := range columns {
		if col.Field == "is_cycle_task" {
			hasIsCycleTask = true
		}
		if col.Field == "cycle_time_type" {
			hasCycleTimeType = true
		}
		if col.Field == "cycle_total" {
			hasCycleTotal = true
		}
		if col.Field == "cycle_done" {
			hasCycleDone = true
		}
		if col.Field == "cycle_failed" {
			hasCycleFailed = true
		}
		if col.Field == "has_started" {
			hasHasStarted = true
		}
	}

	// 如果新字段不存在，则添加它们
	if !hasIsCycleTask {
		if err := db.Exec("ALTER TABLE tasks ADD COLUMN is_cycle_task BOOLEAN DEFAULT FALSE").Error; err != nil {
			return fmt.Errorf("添加 is_cycle_task 字段失败: %v", err)
		}
		fmt.Println("已添加 is_cycle_task 字段")
	}

	if !hasCycleTimeType {
		if err := db.Exec("ALTER TABLE tasks ADD COLUMN cycle_time_type VARCHAR(20)").Error; err != nil {
			return fmt.Errorf("添加 cycle_time_type 字段失败: %v", err)
		}
		fmt.Println("已添加 cycle_time_type 字段")
	}

	if !hasCycleTotal {
		if err := db.Exec("ALTER TABLE tasks ADD COLUMN cycle_total INT DEFAULT 0").Error; err != nil {
			return fmt.Errorf("添加 cycle_total 字段失败: %v", err)
		}
		fmt.Println("已添加 cycle_total 字段")
	}

	if !hasCycleDone {
		if err := db.Exec("ALTER TABLE tasks ADD COLUMN cycle_done INT DEFAULT 0").Error; err != nil {
			return fmt.Errorf("添加 cycle_done 字段失败: %v", err)
		}
		fmt.Println("已添加 cycle_done 字段")
	}

	if !hasCycleFailed {
		if err := db.Exec("ALTER TABLE tasks ADD COLUMN cycle_failed INT DEFAULT 0").Error; err != nil {
			return fmt.Errorf("添加 cycle_failed 字段失败: %v", err)
		}
		fmt.Println("已添加 cycle_failed 字段")
	}

	if !hasHasStarted {
		if err := db.Exec("ALTER TABLE tasks ADD COLUMN has_started BOOLEAN DEFAULT FALSE").Error; err != nil {
			return fmt.Errorf("添加 has_started 字段失败: %v", err)
		}
		fmt.Println("已添加 has_started 字段")

		// 迁移旧数据：如果任务有 started_at 字段，说明曾经开始过
		if err := db.Exec("UPDATE tasks SET has_started = TRUE WHERE started_at IS NOT NULL").Error; err != nil {
			return fmt.Errorf("迁移旧数据失败: %v", err)
		}
		fmt.Println("已迁移旧的 started_at 数据到 has_started")
	}

	// 迁移旧数据：如果 cycle_task 不为 0，则设置 is_cycle_task 为 true
	if !hasIsCycleTask {
		if err := db.Exec("UPDATE tasks SET is_cycle_task = TRUE WHERE cycle_task > 0").Error; err != nil {
			return fmt.Errorf("迁移旧数据失败: %v", err)
		}
		fmt.Println("已迁移旧的 cycle_task 数据")
	}

	// 迁移旧的 cycle_time_type 数据
	if !hasCycleTimeType {
		if err := db.Exec(`
			UPDATE tasks SET cycle_time_type = CASE 
				WHEN cycle_time_type = 1 THEN 'daily'
				WHEN cycle_time_type = 2 THEN 'weekly' 
				WHEN cycle_time_type = 3 THEN 'monthly'
				ELSE NULL
			END WHERE cycle_time_type > 0
		`).Error; err != nil {
			return fmt.Errorf("迁移 cycle_time_type 数据失败: %v", err)
		}
		fmt.Println("已迁移旧的 cycle_time_type 数据")
	}

	return nil
}