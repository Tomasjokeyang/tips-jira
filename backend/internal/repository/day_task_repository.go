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

// GetDB 获取数据库连接
func (r *DayTaskRepository) GetDB() *gorm.DB {
	return r.db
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
	err := r.db.Preload("ParentTask").
		Joins("LEFT JOIN tasks ON day_tasks.parent_task_id = tasks.id").
		Where("day_tasks.date = ? AND day_tasks.user_id = ? AND (tasks.id IS NULL OR tasks.deleted_at IS NULL)", date.Format("2006-01-02"), userID).
		Find(&dayTasks).Error
	return dayTasks, err
}

// FindByDateRange 根据日期范围查找每日任务
func (r *DayTaskRepository) FindByDateRange(startDate, endDate time.Time, userID uint) ([]model.DayTask, error) {
	var dayTasks []model.DayTask
	err := r.db.Preload("ParentTask").
		Joins("LEFT JOIN tasks ON day_tasks.parent_task_id = tasks.id").
		Where("day_tasks.date BETWEEN ? AND ? AND day_tasks.user_id = ? AND (tasks.id IS NULL OR tasks.deleted_at IS NULL)",
			startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), userID).
		Find(&dayTasks).Error
	return dayTasks, err
}

// FindByParentTaskID 根据父任务ID查找所有子任务
func (r *DayTaskRepository) FindByParentTaskID(parentTaskID, userID uint) ([]model.DayTask, error) {
	var dayTasks []model.DayTask
	err := r.db.Preload("ParentTask").
		Joins("LEFT JOIN tasks ON day_tasks.parent_task_id = tasks.id").
		Where("day_tasks.parent_task_id = ? AND day_tasks.user_id = ? AND (tasks.id IS NULL OR tasks.deleted_at IS NULL)",
			parentTaskID, userID).
		Order("day_tasks.date ASC").
		Find(&dayTasks).Error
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
	today := time.Now()
	todayStr := today.Format("2006-01-02")
	todayWeekStart := getWeekStart(&today)

	// 获取今天的每日任务（包括所有状态），并且父任务未删除
	var todayTasks []model.DayTask
	err := r.db.Preload("ParentTask").
		Joins("LEFT JOIN tasks ON day_tasks.parent_task_id = tasks.id").
		Where("day_tasks.date = ? AND day_tasks.user_id = ? AND (tasks.id IS NULL OR tasks.deleted_at IS NULL)", todayStr, userID).
		Find(&todayTasks).Error
	if err != nil {
		return nil, err
	}

	// 获取所有周期任务的子任务
	var cycleTasks []model.DayTask
	err = r.db.Preload("ParentTask").
		Joins("LEFT JOIN tasks ON day_tasks.parent_task_id = tasks.id").
		Where("day_tasks.user_id = ? AND tasks.is_cycle_task = 1 AND (tasks.deleted_at IS NULL)", userID).
		Find(&cycleTasks).Error
	if err != nil {
		return nil, err
	}

	// 合并任务，去重（今天任务优先）
	taskMap := make(map[uint]model.DayTask)

	// 先添加今天的任务
	for _, dt := range todayTasks {
		taskMap[dt.ID] = dt
	}

	// 添加周期任务（与今天在同一周期内的，且未放弃的）
	for _, ct := range cycleTasks {
		// 跳过已放弃的任务
		if ct.Status == model.StatusAbandoned {
			continue
		}

		taskWeekStart := getWeekStart(&ct.Date)

		switch ct.ParentTask.CycleTimeType {
		case "weekly":
			// 周任务：检查是否在同一周
			if taskWeekStart.Equal(todayWeekStart) {
				taskMap[ct.ID] = ct
			}
		case "daily":
			// 日任务：只显示今天的
			if ct.Date.Format("2006-01-02") == todayStr {
				taskMap[ct.ID] = ct
			}
		case "monthly":
			// 月任务：检查是否在同一月
			if ct.Date.Year() == today.Year() && ct.Date.Month() == today.Month() {
				taskMap[ct.ID] = ct
			}
		case "yearly":
			// 年任务：检查是否在同一年
			if ct.Date.Year() == today.Year() {
				taskMap[ct.ID] = ct
			}
		}
	}

	// 转换为切片
	result := make([]model.DayTask, 0, len(taskMap))
	for _, dt := range taskMap {
		result = append(result, dt)
	}

	return result, nil
}

// getWeekStart 获取参考日期所在周的周一
func getWeekStart(refTime *time.Time) time.Time {
	weekday := refTime.Weekday()
	daysFromMonday := int(weekday - time.Monday)
	return time.Date(refTime.Year(), refTime.Month(), refTime.Day()-daysFromMonday, 0, 0, 0, 0, refTime.Location())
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
	return r.db.Model(&model.DayTask{}).Where("id = ?", id).Updates(map[string]any{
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

// GetTodayTaskStats 获取今日任务统计（包括周期任务）
func (r *DayTaskRepository) GetTodayTaskStats(userID uint, date time.Time) (map[string]int, error) {
	stats := make(map[string]int)

	// 获取所有周期任务的子任务
	var cycleTasks []model.DayTask
	err := r.db.Preload("ParentTask").
		Where("user_id = ? AND EXISTS (SELECT 1 FROM tasks WHERE tasks.id = day_tasks.parent_task_id AND tasks.is_cycle_task = 1)", userID).
		Find(&cycleTasks).Error
	if err != nil {
		return nil, err
	}

	todayStr := date.Format("2006-01-02")
	todayWeekStart := getWeekStart(&date)

	// 统计今天日期的非周期任务
	var todayCounts []struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
	}
	err = r.db.Model(&model.DayTask{}).
		Select("status, COUNT(*) as count").
		Where("date = ? AND user_id = ? AND NOT EXISTS (SELECT 1 FROM tasks WHERE tasks.id = day_tasks.parent_task_id AND tasks.is_cycle_task = 1)",
			todayStr, userID).
		Group("status").
		Scan(&todayCounts).Error

	if err != nil {
		return nil, err
	}

	for _, c := range todayCounts {
		stats[c.Status] += c.Count
	}

	// 统计周期任务（与今天在同一周期内的所有任务，包括已完成的，但不包括已放弃的）
	for _, ct := range cycleTasks {
		// 跳过已放弃的任务
		if ct.Status == model.StatusAbandoned {
			continue
		}

		taskWeekStart := getWeekStart(&ct.Date)

		switch ct.ParentTask.CycleTimeType {
		case "weekly":
			if taskWeekStart.Equal(todayWeekStart) {
				stats[string(ct.Status)]++
			}
		case "daily":
			if ct.Date.Format("2006-01-02") == todayStr {
				stats[string(ct.Status)]++
			}
		case "monthly":
			if ct.Date.Year() == date.Year() && ct.Date.Month() == date.Month() {
				stats[string(ct.Status)]++
			}
		case "yearly":
			if ct.Date.Year() == date.Year() {
				stats[string(ct.Status)]++
			}
		}
	}

	return stats, nil
}

// GetUncompletedCount 获取指定父任务的未完成每日任务数量
func (r *DayTaskRepository) GetUncompletedCount(parentTaskID, userID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.DayTask{}).
		Where("parent_task_id = ? AND user_id = ? AND status != ?", parentTaskID, userID, model.StatusDone).
		Count(&count).Error
	return count, err
}

// HasCompletedInWeek 检查指定父任务在本周是否已完成
func (r *DayTaskRepository) HasCompletedInWeek(parentTaskID, userID uint, weekStart time.Time) (bool, error) {
	weekEnd := weekStart.AddDate(0, 0, 6)
	weekEnd = time.Date(weekEnd.Year(), weekEnd.Month(), weekEnd.Day(), 23, 59, 59, 0, weekEnd.Location())

	var count int64
	err := r.db.Model(&model.DayTask{}).
		Where("parent_task_id = ? AND user_id = ? AND status = ? AND date BETWEEN ? AND ?",
			parentTaskID, userID, model.StatusDone,
			weekStart.Format("2006-01-02"), weekEnd.Format("2006-01-02")).
		Count(&count).Error
	return count > 0, err
}

// GetCycleTaskStats 获取周期任务的统计（成功、失败、总数）
func (r *DayTaskRepository) GetCycleTaskStats(parentTaskID uint, cycleType string, cycleTotal int, dueDate *time.Time) (successCount int, failedCount int) {
	// 统计已完成的子任务
	var success int64
	r.db.Model(&model.DayTask{}).
		Where("parent_task_id = ? AND status = ?", parentTaskID, model.StatusDone).
		Count(&success)
	successCount = int(success)

	// 统计已完全过去的周期中未完成的子任务（即失败的任务）
	now := time.Now()
	var failed int64

	// 根据周期类型确定如何判断"周期已结束"
	switch cycleType {
	case "daily":
		// 日任务：所有在今天的任务才算失败
		r.db.Model(&model.DayTask{}).
			Where("parent_task_id = ? AND date < ? AND status != ? AND status != ? AND status != ?",
				parentTaskID, now.Format("2006-01-02"), model.StatusDone, model.StatusAbandoned, model.StatusCancelled).
			Count(&failed)
	case "weekly":
		// 周任务：所有在上一周或更早的未完成任务都算失败
		// 通过比较周的起始日期来判断，而不是直接比较任务日期
		currentWeekStart := getWeekStart(&now)
		lastWeekStart := currentWeekStart.AddDate(0, 0, -7)
		// 获取所有未完成任务的日期，然后计算它们所属的周
		var dayTasks []model.DayTask
		r.db.Where("parent_task_id = ? AND status != ? AND status != ? AND status != ?",
			parentTaskID, model.StatusDone, model.StatusAbandoned, model.StatusCancelled).
			Find(&dayTasks)
		failedCount := 0
		for _, dt := range dayTasks {
			taskWeekStart := getWeekStart(&dt.Date)
			if taskWeekStart.Before(lastWeekStart) || taskWeekStart.Equal(lastWeekStart) {
				failedCount++
			}
		}
		failed = int64(failedCount)
	case "monthly":
		// 月任务：所有在本月之前的未完成任务都算失败
		currentMonthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		r.db.Model(&model.DayTask{}).
			Where("parent_task_id = ? AND date < ? AND status != ? AND status != ? AND status != ?",
				parentTaskID, currentMonthStart.Format("2006-01-02"), model.StatusDone, model.StatusAbandoned, model.StatusCancelled).
			Count(&failed)
	case "yearly":
		// 年任务：所有在本年之前的未完成任务都算失败
		currentYearStart := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
		r.db.Model(&model.DayTask{}).
			Where("parent_task_id = ? AND date < ? AND status != ? AND status != ? AND status != ?",
				parentTaskID, currentYearStart.Format("2006-01-02"), model.StatusDone, model.StatusAbandoned, model.StatusCancelled).
			Count(&failed)
	default:
		// 默认按天计算
		r.db.Model(&model.DayTask{}).
			Where("parent_task_id = ? AND date < ? AND status != ? AND status != ? AND status != ?",
				parentTaskID, now.Format("2006-01-02"), model.StatusDone, model.StatusAbandoned, model.StatusCancelled).
			Count(&failed)
	}

	failedCount = int(failed)
	return
}

// getTaskCreatedTime 获取任务的创建时间
func (r *DayTaskRepository) getTaskCreatedTime(parentTaskID uint) *time.Time {
	var task model.Task
	err := r.db.Where("id = ?", parentTaskID).First(&task).Error
	if err != nil {
		return nil
	}
	return &task.CreatedAt
}

// calculateExpectedCount 计算应该已经生成的子任务数量
func (r *DayTaskRepository) calculateExpectedCount(createdAt, now time.Time, cycleType string, _ int, dueDate time.Time) int {
	if now.After(dueDate) {
		now = dueDate
	}

	// 根据周期类型计算期望完成数
	switch cycleType {
	case "daily":
		// 日任务：每天一个，计算天数差（包含当天）
		days := int(now.Sub(createdAt).Hours() / 24)
		return days + 1
	case "weekly":
		// 周任务：每周一个，只计算已完整结束的周
		// 周任务在每周一生成，当前周还没结束不应该计入
		weekStart := getWeekStart(&createdAt)
		currentWeekStart := getWeekStart(&now)

		// 如果当前日期还没到这周的结束（周日），减去当前周
		if now.Weekday() != time.Sunday {
			currentWeekStart = currentWeekStart.AddDate(0, 0, -7)
		}

		weeks := int(currentWeekStart.Sub(weekStart).Hours()/24) / 7
		if weeks < 0 {
			return 0
		}
		return weeks
	case "monthly":
		// 月任务：每月一个
		years := now.Year() - createdAt.Year()
		months := int(now.Month()) - int(createdAt.Month())
		totalMonths := years*12 + months
		return totalMonths + 1
	case "yearly":
		// 年任务：每年一个
		return now.Year() - createdAt.Year() + 1
	default:
		// 默认按日计算
		days := int(now.Sub(createdAt).Hours() / 24)
		return days + 1
	}
}