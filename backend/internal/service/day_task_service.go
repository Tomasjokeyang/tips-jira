package service

import (
	"time"
	"tips-jira/internal/model"
	"tips-jira/internal/repository"

	"gorm.io/gorm"
)

type DayTaskService struct {
	dayTaskRepo *repository.DayTaskRepository
	taskRepo    *repository.TaskRepository
}

func NewDayTaskService(dayTaskRepo *repository.DayTaskRepository, taskRepo *repository.TaskRepository) *DayTaskService {
	return &DayTaskService{
		dayTaskRepo: dayTaskRepo,
		taskRepo:    taskRepo,
	}
}

// GetTodayTasks 获取今日任务
func (s *DayTaskService) GetTodayTasks(userID uint) ([]model.DayTask, error) {
	// 首先生成今日的每日任务
	if err := s.GenerateTodayTasks(userID); err != nil {
		// 生成失败不影响返回现有任务
		// 可以在这里记录日志
	}

	// 获取今日任务
	tasks, err := s.dayTaskRepo.GetTodayTasks(userID)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

// GetDayTasksByDate 根据日期获取每日任务
func (s *DayTaskService) GetDayTasksByDate(userID uint, dateStr string) ([]model.DayTask, error) {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, err
	}

	// 生成该日期的每日任务
	if err := s.GenerateDayTasks(userID, date); err != nil {
		// 生成失败不影响返回现有任务
	}

	// 获取该日期的任务
	tasks, err := s.dayTaskRepo.FindByDateAndUser(date, userID)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

// GenerateTodayTasks 生成今日的每日任务
func (s *DayTaskService) GenerateTodayTasks(userID uint) error {
	today := time.Now()
	todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())

	// 获取该用户的所有活跃周期任务
	cycleTasks, err := s.taskRepo.GetActiveCycleTasks(userID)
	if err != nil {
		return err
	}

	// 为周期任务生成：从创建时间到今天，确保当前周期有任务
	for _, task := range cycleTasks {
		refTime := task.StartedAt
		if refTime == nil {
			refTime = &task.CreatedAt
		}

		// 从创建时间到今天遍历，生成缺失的周期任务
		currentDate := time.Date(refTime.Year(), refTime.Month(), refTime.Day(), 0, 0, 0, 0, refTime.Location())
		for currentDate.Before(todayDate) || currentDate.Equal(todayDate) {
			shouldGenerate := s.shouldGenerateTask(&task, currentDate)

			if shouldGenerate {
				// 检查是否已经存在（确保不会重复生成）
				exists, err := s.dayTaskRepo.CheckIfExists(currentDate, task.ID, userID)
				if err == nil && !exists {
					dayTask := &model.DayTask{
						Date:         currentDate,
						ParentTaskID: task.ID,
						Status:       model.StatusTodo,
						UserID:       userID,
					}
					s.dayTaskRepo.Create(dayTask)
				}
			}

			// 前进到下一个周期
			switch task.CycleTimeType {
			case "daily":
				currentDate = currentDate.AddDate(0, 0, 1)
			case "weekly":
				currentDate = getWeekStart(&currentDate).AddDate(0, 0, 7)
			case "monthly":
				currentDate = currentDate.AddDate(0, 1, 0)
			case "yearly":
				currentDate = currentDate.AddDate(1, 0, 0)
			}
		}
	}

	// 生成非周期任务
	return s.GenerateDayTasksForRegular(userID, todayDate)
}

// GenerateDayTasksForRegular 为非周期任务生成每日任务
func (s *DayTaskService) GenerateDayTasksForRegular(userID uint, date time.Time) error {
	// 获取该用户的非周期任务（未完成且在截止日期内的）
	regularTasks, err := s.taskRepo.GetActiveRegularTasks(userID, date)
	if err != nil {
		return err
	}

	// 处理非周期任务
	for _, task := range regularTasks {
		// 检查任务是否已过期
		isExpired := task.DueDate != nil && date.After(*task.DueDate)

		// 如果已过期且已经存在 day_task，则不再生成新的
		if isExpired {
			// 检查是否已经存在（任何日期的 day_task）
			var count int64
			s.dayTaskRepo.GetDB().Model(&model.DayTask{}).
				Where("parent_task_id = ? AND user_id = ?", task.ID, userID).
				Count(&count)
			if count > 0 {
				continue // 已过期且已存在 day_task，跳过
			}
		}

		// 检查是否已经存在今天的 day_task
		exists, err := s.dayTaskRepo.CheckIfExists(date, task.ID, userID)
		if err != nil {
			continue
		}
		if !exists {
			dayTask := &model.DayTask{
				Date:         date,
				ParentTaskID: task.ID,
				Status:       task.Status,
				UserID:       userID,
			}
			if err := s.dayTaskRepo.Create(dayTask); err != nil {
				continue
			}
		}
	}

	return nil
}

// GenerateDayTasks 为指定日期生成每日任务
func (s *DayTaskService) GenerateDayTasks(userID uint, date time.Time) error {
	// 获取该用户的所有活跃周期任务
	cycleTasks, err := s.taskRepo.GetActiveCycleTasks(userID)
	if err != nil {
		return err
	}

	// 获取该用户的非周期任务（未完成且在截止日期内的）
	regularTasks, err := s.taskRepo.GetActiveRegularTasks(userID, date)
	if err != nil {
		return err
	}

	// 处理周期任务
	for _, task := range cycleTasks {
		shouldGenerate := s.shouldGenerateTask(&task, date)

		if shouldGenerate {
			// 检查是否已经存在
			exists, err := s.dayTaskRepo.CheckIfExists(date, task.ID, userID)
			if err != nil {
				continue
			}
			if !exists {
				dayTask := &model.DayTask{
					Date:         date,
					ParentTaskID: task.ID,
					Status:       model.StatusTodo,
					UserID:       userID,
				}
				if err := s.dayTaskRepo.Create(dayTask); err != nil {
					// 记录错误但继续处理其他任务
					continue
				}
			}
		}
	}

	// 处理非周期任务
	for _, task := range regularTasks {
		// 检查任务是否已过期
		isExpired := task.DueDate != nil && date.After(*task.DueDate)

		// 如果已过期且已经存在 day_task，则不再生成新的
		if isExpired {
			// 检查是否已经存在（任何日期的 day_task）
			var count int64
			s.dayTaskRepo.GetDB().Model(&model.DayTask{}).
				Where("parent_task_id = ? AND user_id = ?", task.ID, userID).
				Count(&count)
			if count > 0 {
				continue // 已过期且已存在 day_task，跳过
			}
		}

		// 检查是否已经存在今天的 day_task
		exists, err := s.dayTaskRepo.CheckIfExists(date, task.ID, userID)
		if err != nil {
			continue
		}
		if !exists {
			dayTask := &model.DayTask{
				Date:         date,
				ParentTaskID: task.ID,
				Status:       task.Status, // 继承原任务状态
				UserID:       userID,
			}
			if err := s.dayTaskRepo.Create(dayTask); err != nil {
				// 记录错误但继续处理其他任务
				continue
			}
		}
	}

	return nil
}

// shouldGenerateTask 判断是否需要为指定日期生成任务
func (s *DayTaskService) shouldGenerateTask(task *model.Task, date time.Time) bool {
	// 检查是否在截止日期之前
	if task.DueDate != nil && date.After(*task.DueDate) {
		return false
	}

	// 如果任务已经开始，使用开始时间；否则使用创建时间
	refTime := task.StartedAt
	if refTime == nil {
		refTime = &task.CreatedAt
	}

	// 只能生成从开始时间之后（含当天）的任务
	if date.Before(time.Date(refTime.Year(), refTime.Month(), refTime.Day(), 0, 0, 0, 0, refTime.Location())) {
		return false
	}

	// 检查当前周期是否已经放弃过（只针对周期任务）
	if task.IsCycleTask {
		abandoned := s.checkIfAbandonedInCycle(task, date)
		if abandoned {
			return false
		}
	}

	switch task.CycleTimeType {
	case "daily":
		return true
	case "weekly":
		// 每周任务：只在本周的周一生成一条每日任务
		dateWeekStart := getWeekStart(&date)
		return date.Equal(dateWeekStart)
	case "monthly":
		// 每月任务：只在本月的1号生成
		return date.Day() == 1
	case "yearly":
		// 每年任务：只在本年的1月1号生成
		return date.Month() == 1 && date.Day() == 1
	default:
		return false
	}
}

// checkIfAbandonedInCycle 检查指定周期是否已放弃
func (s *DayTaskService) checkIfAbandonedInCycle(task *model.Task, date time.Time) bool {
	var count int64

	switch task.CycleTimeType {
	case "daily":
		// 日任务：检查同一天是否有已放弃的任务
		s.dayTaskRepo.GetDB().Model(&model.DayTask{}).
			Where("parent_task_id = ? AND date = ? AND status = ?", task.ID, date.Format("2006-01-02"), model.StatusAbandoned).
			Count(&count)
		return count > 0
	case "weekly":
		// 周任务：检查同一周是否有已放弃的任务
		weekStart := getWeekStart(&date)
		weekEnd := weekStart.AddDate(0, 0, 6)
		s.dayTaskRepo.GetDB().Model(&model.DayTask{}).
			Where("parent_task_id = ? AND date BETWEEN ? AND ? AND status = ?",
				task.ID, weekStart.Format("2006-01-02"), weekEnd.Format("2006-01-02"), model.StatusAbandoned).
			Count(&count)
		return count > 0
	case "monthly":
		// 月任务：检查同一月是否有已放弃的任务
		s.dayTaskRepo.GetDB().Model(&model.DayTask{}).
			Where("parent_task_id = ? AND YEAR(date) = ? AND MONTH(date) = ? AND status = ?",
				task.ID, date.Year(), int(date.Month()), model.StatusAbandoned).
			Count(&count)
		return count > 0
	case "yearly":
		// 年任务：检查同一年是否有已放弃的任务
		s.dayTaskRepo.GetDB().Model(&model.DayTask{}).
			Where("parent_task_id = ? AND YEAR(date) = ? AND status = ?",
				task.ID, date.Year(), model.StatusAbandoned).
			Count(&count)
		return count > 0
	default:
		return false
	}
}

// getWeekStart 获取参考日期所在周的周一
func getWeekStart(refTime *time.Time) time.Time {
	weekday := refTime.Weekday()
	daysFromMonday := int(weekday - time.Monday)
	return time.Date(refTime.Year(), refTime.Month(), refTime.Day()-daysFromMonday, 0, 0, 0, 0, refTime.Location())
}

// CompleteDayTask 完成每日任务
func (s *DayTaskService) CompleteDayTask(userID uint, dayTaskID uint) error {
	// 获取每日任务
	dayTask, err := s.dayTaskRepo.FindByID(dayTaskID)
	if err != nil {
		return err
	}

	// 检查权限
	if dayTask.UserID != userID {
		return gorm.ErrRecordNotFound // 使用这个错误表示无权限
	}

	// 完成每日任务
	if err := s.dayTaskRepo.CompleteTask(dayTaskID); err != nil {
		return err
	}

	// 获取父任务
	parentTask, err := s.taskRepo.FindByID(dayTask.ParentTaskID)
	if err != nil {
		return err
	}

	// 如果是周期任务，检查是否所有子任务都完成了（包括成功和失败）
	if parentTask.IsCycleTask {
		return s.checkAndCompleteCycleTask(userID, parentTask)
	}

	// 如果是普通任务（非周期任务），直接完成父任务
	return s.taskRepo.CompleteTask(parentTask.ID)
}

// StartDayTask 开始每日任务
func (s *DayTaskService) StartDayTask(userID uint, dayTaskID uint) error {
	// 获取每日任务
	dayTask, err := s.dayTaskRepo.FindByID(dayTaskID)
	if err != nil {
		return err
	}

	// 检查权限
	if dayTask.UserID != userID {
		return gorm.ErrRecordNotFound
	}

	// 更新每日任务状态和开始时间
	now := time.Now()
	dayTask.Status = model.StatusInProgress
	dayTask.StartedAt = &now
	if err := s.dayTaskRepo.Update(dayTask); err != nil {
		return err
	}

	// 获取父任务
	parentTask, err := s.taskRepo.FindByID(dayTask.ParentTaskID)
	if err != nil {
		return err
	}

	// 如果父任务还未开始，开始父任务
	if parentTask.Status == model.StatusTodo {
		now := time.Now()
		parentTask.Status = model.StatusInProgress
		parentTask.StartedAt = &now
		return s.taskRepo.Update(parentTask)
	}

	return nil
}

// AbandonDayTask 放弃每日任务
func (s *DayTaskService) AbandonDayTask(userID uint, dayTaskID uint) error {
	// 获取每日任务
	dayTask, err := s.dayTaskRepo.FindByID(dayTaskID)
	if err != nil {
		return err
	}

	// 检查权限
	if dayTask.UserID != userID {
		return gorm.ErrRecordNotFound
	}

	// 更新每日任务状态为放弃
	dayTask.Status = model.StatusAbandoned
	if err := s.dayTaskRepo.Update(dayTask); err != nil {
		return err
	}

	// 获取父任务
	parentTask, err := s.taskRepo.FindByID(dayTask.ParentTaskID)
	if err != nil {
		return err
	}

	// 如果是周期任务，检查是否所有子任务都完成了（包括成功和失败）
	if parentTask.IsCycleTask {
		return s.checkAndCompleteCycleTask(userID, parentTask)
	}

	return nil
}

// checkAndCompleteCycleTask 检查并完成周期任务
func (s *DayTaskService) checkAndCompleteCycleTask(_ uint, parentTask *model.Task) error {
	// 计算统计数据（包括成功和失败）
	successCount, failedCount := s.dayTaskRepo.GetCycleTaskStats(
		parentTask.ID,
		parentTask.CycleTimeType,
		parentTask.CycleTotal,
		parentTask.DueDate,
	)

	// 更新父任务的统计数据
	parentTask.CycleDone = successCount
	parentTask.CycleFailed = failedCount

	// 计算进度百分比（成功+失败都算作进度，显示给用户看实际完成了多少周期）
	totalCompleted := successCount + failedCount
	if parentTask.CycleTotal > 0 {
		parentTask.CycleProgress = float64(totalCompleted) / float64(parentTask.CycleTotal) * 100
	} else if parentTask.DueDate != nil {
		// 无限次但有截止日期，计算实际总次数
		actualTotal := s.calculateCycleTotalForTask(parentTask)
		if actualTotal > 0 {
			parentTask.CycleProgress = float64(totalCompleted) / float64(actualTotal) * 100
		}
	}

	if err := s.taskRepo.Update(parentTask); err != nil {
		return err
	}

	// 只有当所有子任务都成功完成时，才将父任务标记为完成
	// 失败的任务不计入完成条件
	if parentTask.CycleTotal > 0 && successCount >= parentTask.CycleTotal {
		return s.taskRepo.CompleteTask(parentTask.ID)
	}

	return nil
}

// GetTodayStats 获取今日统计
func (s *DayTaskService) GetTodayStats(userID uint) (map[string]any, error) {
	stats := make(map[string]any)

	today := time.Now()
	dayTaskStats, err := s.dayTaskRepo.GetTodayTaskStats(userID, today)
	if err != nil {
		return nil, err
	}

	total := dayTaskStats["todo"] + dayTaskStats["in_progress"] + dayTaskStats["done"]

	stats["total"] = total
	stats["completed"] = dayTaskStats["done"]
	stats["pending"] = dayTaskStats["todo"] + dayTaskStats["in_progress"]
	stats["completion_rate"] = 0
	if total > 0 {
		stats["completion_rate"] = float64(dayTaskStats["done"]) / float64(total) * 100
	}

	return stats, nil
}

// GetChildTasksByParentID 根据父任务ID获取所有子任务
func (s *DayTaskService) GetChildTasksByParentID(parentTaskID, userID uint) ([]model.DayTask, error) {
	return s.dayTaskRepo.FindByParentTaskID(parentTaskID, userID)
}

// calculateCycleTotalForTask 计算周期任务的总次数
func (s *DayTaskService) calculateCycleTotalForTask(task *model.Task) int {
	if task.DueDate == nil || task.CycleTimeType == "" {
		return 0
	}

	// 获取开始时间
	refTime := task.StartedAt
	if refTime == nil {
		refTime = &task.CreatedAt
	}

	// 计算开始日期（只取日期部分）
	startDate := time.Date(refTime.Year(), refTime.Month(), refTime.Day(), 0, 0, 0, 0, refTime.Location())
	dueDate := time.Date(task.DueDate.Year(), task.DueDate.Month(), task.DueDate.Day(), 0, 0, 0, 0, task.DueDate.Location())

	// 如果截止日期早于开始日期，返回0
	if dueDate.Before(startDate) {
		return 0
	}

	switch task.CycleTimeType {
	case "daily":
		// 日任务：天数差 + 1
		days := int(dueDate.Sub(startDate).Hours()/24)
		return days + 1
	case "weekly":
		// 周任务：周数差
		days := int(dueDate.Sub(startDate).Hours() / 24)
		weeks := days / 7
		// 如果剩余天数大于0，说明还有额外的一周
		if days%7 > 0 {
			return weeks + 1
		}
		return weeks + 1 // 至少包含开始周
	case "monthly":
		// 月任务：月数差
		years := dueDate.Year() - startDate.Year()
		months := int(dueDate.Month()) - int(startDate.Month())
		totalMonths := years*12 + months
		// 如果dueDate的日大于等于startDate的日，或者跨月不足完整月，也算一个
		if dueDate.Day() >= startDate.Day() {
			return totalMonths + 1
		}
		return totalMonths + 1 // 至少包含开始月
	case "yearly":
		// 年任务：年数差
		years := dueDate.Year() - startDate.Year()
		return years + 1 // 至少包含开始年
	default:
		return 0
	}
}
