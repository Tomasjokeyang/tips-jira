package repository

import (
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
