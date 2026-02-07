package model

import (
	"time"

	"gorm.io/gorm"
)

type TaskCategory string
type TaskStatus string
type TaskPriority string

const (
	CategoryWork     TaskCategory = "work"
	CategoryStudy    TaskCategory = "study"
	CategoryExercise TaskCategory = "exercise"

	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
	StatusAbandoned  TaskStatus = "abandoned"
	StatusCancelled  TaskStatus = "cancelled"

	PriorityLow    TaskPriority = "low"
	PriorityMedium TaskPriority = "medium"
	PriorityHigh   TaskPriority = "high"
)

type Task struct {
	ID            uint           `gorm:"primarykey" json:"id"`
	Title         string         `gorm:"not null" json:"title"`
	Description   string         `json:"description"`
	Category      TaskCategory   `gorm:"type:varchar(20);not null" json:"category"`
	Status        TaskStatus     `gorm:"type:varchar(20);default:todo" json:"status"`
	Priority      TaskPriority   `gorm:"type:varchar(20);default:medium" json:"priority"`
	IsCycleTask   bool           `gorm:"default:false" json:"is_cycle_task"`
	CycleTimeType string         `gorm:"type:varchar(20)" json:"cycle_time_type"`
	CycleTotal    int            `gorm:"default:0" json:"cycle_total"`      // 周期任务总次数，0表示无限次
	CycleDone     int            `gorm:"default:0" json:"cycle_done"`       // 已完成的次数
	CycleFailed   int            `gorm:"default:0" json:"cycle_failed"`     // 失败的次数（超过周期未完成）
	CycleProgress float64        `gorm:"-" json:"cycle_progress"`          // 进度百分比 (0-100), 不存储到数据库
	HasStarted    bool           `gorm:"default:false" json:"has_started"`  // 是否曾经开始过(用于区分未开始和未完成)
	DueDate       *time.Time     `json:"due_date,omitempty"`
	StartedAt     *time.Time     `json:"started_at,omitempty"`
	FinishedAt    *time.Time     `json:"finished_at,omitempty"`
	CompletedAt   *time.Time     `json:"completed_at,omitempty"`
	UserID        uint           `gorm:"not null;index" json:"user_id"` // 关联用户ID
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	Tags          []Tag          `gorm:"many2many:task_tags;" json:"tags,omitempty"`
}

type Tag struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	Name      string         `gorm:"unique;not null" json:"name"`
	Color     string         `gorm:"default:#1890ff" json:"color"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
