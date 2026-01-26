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
	return &TaskRepository{db: db}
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
	query := r.db.Preload("Tags").Where("user_id = ? and is_cycle_task = 1 AND status != ?", userID, model.StatusDone)

	err := query.Order("created_at DESC").Find(&tasks).Error
	return tasks, err
}

func (r *TaskRepository) GetActiveRegularTasks(userID uint, date time.Time) ([]model.Task, error) {
	var tasks []model.Task
	query := r.db.Preload("Tags").Where("user_id = ? AND is_cycle_task = ? AND status != ? AND (due_date IS NULL OR due_date >= ?)",
		userID,
		false,
		model.StatusDone,
		date)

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
