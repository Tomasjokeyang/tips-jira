package repository

import (
	"time"
	"tips-jira/internal/model"

	"gorm.io/gorm"
)

type DayTaskRepository struct {
	db *gorm.DB
}

func NewDayTaskRepository(db *gorm.DB) *DayTaskRepository {
	return &DayTaskRepository{db: db}
}

// Create 创建每日任务
func (r *DayTaskRepository) Create(dayTask *model.DayTask) error {
	return r.db.Create(dayTask).Error
}

// FindByID 根据ID查找每日任务
func (r *DayTaskRepository) FindByID(id uint) (*model.DayTask, error) {
	var dayTask model.DayTask
	err := r.db.Preload("ParentTask").Preload("User").First(&dayTask, id).Error
	if err != nil {
		return nil, err
	}
	return &dayTask, nil
}

// FindByDateAndUser 根据日期和用户查找每日任务
func (r *DayTaskRepository) FindByDateAndUser(date time.Time, userID uint) ([]model.DayTask, error) {
	var dayTasks []model.DayTask
	err := r.db.Preload("ParentTask").Where("date = ? AND user_id = ?", date.Format("2006-01-02"), userID).Find(&dayTasks).Error
	return dayTasks, err
}

// FindByDateRange 根据日期范围查找每日任务
func (r *DayTaskRepository) FindByDateRange(startDate, endDate time.Time, userID uint) ([]model.DayTask, error) {
	var dayTasks []model.DayTask
	err := r.db.Preload("ParentTask").Where("date BETWEEN ? AND ? AND user_id = ?", 
		startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), userID).Find(&dayTasks).Error
	return dayTasks, err
}

// Update 更新每日任务
func (r *DayTaskRepository) Update(dayTask *model.DayTask) error {
	return r.db.Save(dayTask).Error
}

// Delete 删除每日任务
func (r *DayTaskRepository) Delete(id uint) error {
	return r.db.Delete(&model.DayTask{}, id).Error
}

// GetTodayTasks 获取今日任务（包括周期任务生成的子任务和普通任务）
func (r *DayTaskRepository) GetTodayTasks(userID uint) ([]model.DayTask, error) {
	today := time.Now().Format("2006-01-02")
	var dayTasks []model.DayTask
	
	// 获取今天的每日任务
	err := r.db.Preload("ParentTask").Where("date = ? AND user_id = ?", today, userID).Find(&dayTasks).Error
	if err != nil {
		return nil, err
	}

	return dayTasks, nil
}

// CheckIfExists 检查指定日期的父任务是否已存在每日任务
func (r *DayTaskRepository) CheckIfExists(date time.Time, parentTaskID, userID uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.DayTask{}).Where("date = ? AND parent_task_id = ? AND user_id = ?", 
		date.Format("2006-01-02"), parentTaskID, userID).Count(&count).Error
	return count > 0, err
}

// CompleteTask 完成每日任务
func (r *DayTaskRepository) CompleteTask(id uint) error {
	now := time.Now()
	return r.db.Model(&model.DayTask{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":        model.StatusDone,
		"completed_at":  &now,
		"updated_at":    now,
	}).Error
}

// GetTaskStats 获取任务统计
func (r *DayTaskRepository) GetTaskStats(userID uint, date time.Time) (map[string]int, error) {
	stats := make(map[string]int)
	
	// 统计各种状态的任务数量
	var counts []struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
	}
	
	err := r.db.Model(&model.DayTask{}).
		Select("status, COUNT(*) as count").
		Where("date = ? AND user_id = ?", date.Format("2006-01-02"), userID).
		Group("status").
		Scan(&counts).Error
	
	if err != nil {
		return nil, err
	}
	
	for _, c := range counts {
		stats[c.Status] = c.Count
	}
	
	return stats, nil
}