package repository

import (
	"time"
	"tips-jira/internal/model"

	"gorm.io/gorm"
)

type TaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) *TaskRepository {
	repo := &TaskRepository{db: db}
	repo.ensureHasStartedColumn()
	return repo
}

func (r *TaskRepository) ensureHasStartedColumn() {
	// 检查 has_started 字段是否存在,不存在则添加
	var columnExists bool
	r.db.Raw("SELECT COUNT(*) > 0 FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'tasks' AND COLUMN_NAME = 'has_started'").Scan(&columnExists)

	if !columnExists {
		r.db.Exec("ALTER TABLE tasks ADD COLUMN has_started BOOLEAN DEFAULT FALSE")
		// 迁移旧数据:如果任务有 started_at 字段,说明曾经开始过
		r.db.Exec("UPDATE tasks SET has_started = TRUE WHERE started_at IS NOT NULL")
	}
}

func (r *TaskRepository) Create(task *model.Task) error {
	return r.db.Create(task).Error
}

func (r *TaskRepository) FindByID(id uint) (*model.Task, error) {
	var task model.Task
	err := r.db.Preload("Tags").First(&task, id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepository) FindAll(category, status string, userID uint) ([]model.Task, error) {
	var tasks []model.Task
	query := r.db.Preload("Tags").Where("user_id = ?", userID)

	if category != "" {
		query = query.Where("category = ?", category)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Order("created_at DESC").Find(&tasks).Error
	return tasks, err
}

func (r *TaskRepository) Update(task *model.Task) error {
	return r.db.Model(&model.Task{}).Where("id = ?", task.ID).Updates(task).Error
}

func (r *TaskRepository) Delete(id uint) error {
	return r.db.Delete(&model.Task{}, id).Error
}

func (r *TaskRepository) GetStats(userID uint) (map[string]interface{}, error) {
	var total, completed int64
	r.db.Model(&model.Task{}).Where("user_id = ?", userID).Count(&total)
	r.db.Model(&model.Task{}).Where("user_id = ? AND status = ?", userID, model.StatusDone).Count(&completed)

	stats := map[string]interface{}{
		"total":     total,
		"completed": completed,
		"pending":   total - completed,
	}
	return stats, nil
}

func (r *TaskRepository) GetActiveCycleTasks(userID uint) ([]model.Task, error) {
	var tasks []model.Task
	query := r.db.Preload("Tags").Where("user_id = ? and is_cycle_task = 1 AND status != ? AND status != ?",
		userID, model.StatusDone, model.StatusCancelled)

	err := query.Order("created_at DESC").Find(&tasks).Error
	return tasks, err
}

func (r *TaskRepository) GetActiveRegularTasks(userID uint, date time.Time) ([]model.Task, error) {
	var tasks []model.Task
	// 获取所有未完成的非周期任务（包括已过期的），排除已作废的任务
	query := r.db.Preload("Tags").Where("user_id = ? AND is_cycle_task = ? AND status != ? AND status != ?",
		userID,
		false,
		model.StatusDone,
		model.StatusCancelled)

	err := query.Order("created_at DESC").Find(&tasks).Error
	return tasks, err
}

// UpdateTaskStatus 更新任务状态
func (r *TaskRepository) UpdateTaskStatus(id uint, status model.TaskStatus) error {
	return r.db.Model(&model.Task{}).Where("id = ?", id).Update("status", status).Error
}

// CompleteTask 完成任务
func (r *TaskRepository) CompleteTask(id uint) error {
	now := time.Now()
	return r.db.Model(&model.Task{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":       model.StatusDone,
		"completed_at": &now,
		"finished_at":  &now,
	}).Error
}

// GetDB 获取数据库连接
func (r *TaskRepository) GetDB() *gorm.DB {
	return r.db
}
