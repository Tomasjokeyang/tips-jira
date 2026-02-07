package model

import (
	"time"

	"gorm.io/gorm"
)

// DayTask 每日任务表
type DayTask struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	Date         time.Time      `gorm:"type:date;not null;index" json:"date"`
	ParentTaskID uint           `gorm:"not null;index" json:"parent_task_id"`
	Status       TaskStatus     `gorm:"type:varchar(20);default:todo" json:"status"`
	StartedAt    *time.Time     `json:"started_at,omitempty"`
	CompletedAt  *time.Time     `json:"completed_at,omitempty"`
	UserID       uint           `gorm:"not null;index" json:"user_id"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	ParentTask   Task           `gorm:"foreignKey:ParentTaskID" json:"parent_task,omitempty"`
	User         User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 指定表名
func (DayTask) TableName() string {
	return "day_tasks"
}