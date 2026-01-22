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
	return s.GenerateDayTasks(userID, time.Now())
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
		if s.shouldGenerateTask(&task, date) {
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
		// 检查是否已经存在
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

	switch task.CycleTimeType {
	case "daily":
		return true
	case "weekly":
		// 假设周任务从创建时间的星期几开始
		if task.StartedAt != nil {
			return date.Weekday() == task.StartedAt.Weekday()
		}
		// 如果没有开始时间，默认每周一生成
		return date.Weekday() == time.Monday
	case "monthly":
		// 假设月任务在每月的同一天生成
		if task.StartedAt != nil {
			return date.Day() == task.StartedAt.Day()
		}
		// 如果没有开始时间，默认每月1号生成
		return date.Day() == 1
	default:
		return false
	}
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

	// 如果是周期任务，检查是否所有子任务都完成了
	if parentTask.IsCycleTask {
		return s.checkAndCompleteCycleTask(userID, parentTask)
	}

	// 如果是普通任务，直接完成父任务
	return s.taskRepo.UpdateTaskStatus(parentTask.ID, model.StatusDone)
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

	// 更新每日任务状态
	dayTask.Status = model.StatusInProgress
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
		return s.taskRepo.UpdateTaskStatus(parentTask.ID, model.StatusInProgress)
	}

	return nil
}

// checkAndCompleteCycleTask 检查并完成周期任务
func (s *DayTaskService) checkAndCompleteCycleTask(userID uint, parentTask *model.Task) error {
	// 获取该周期任务的所有未完成的每日任务
	uncompletedCount, err := s.dayTaskRepo.GetUncompletedCount(parentTask.ID, userID)
	if err != nil {
		return err
	}

	// 如果没有未完成的任务，完成周期任务
	if uncompletedCount == 0 {
		// 使用原有的完成逻辑（会自动创建下一个周期任务）
		return s.taskRepo.CompleteTask(parentTask.ID)
	}

	return nil
}

// GetTodayStats 获取今日统计
func (s *DayTaskService) GetTodayStats(userID uint) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	
	today := time.Now()
	dayTaskStats, err := s.dayTaskRepo.GetTaskStats(userID, today)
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