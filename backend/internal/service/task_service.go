package service

import (
	"time"
	"tips-jira/internal/model"
	"tips-jira/internal/repository"
)

type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) CreateTask(task *model.Task) error {
	// 计算周期任务的总次数
	if task.IsCycleTask && task.DueDate != nil {
		task.CycleTotal = s.calculateCycleTotal(task)
		task.CycleDone = 0
	}
	return s.repo.Create(task)
}

// calculateCycleTotal 计算周期任务的总次数
func (s *TaskService) calculateCycleTotal(task *model.Task) int {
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
		// 日任务：天数差
		return int(dueDate.Sub(startDate).Hours()/24) + 1
	case "weekly":
		// 周任务：周数差
		days := int(dueDate.Sub(startDate).Hours() / 24)
		return days/7 + 1
	case "monthly":
		// 月任务：月数差
		years := dueDate.Year() - startDate.Year()
		months := int(dueDate.Month()) - int(startDate.Month())
		totalMonths := years*12 + months
		return totalMonths + 1
	case "yearly":
		// 年任务：年数差
		return dueDate.Year() - startDate.Year() + 1
	default:
		return 0
	}
}

func (s *TaskService) GetTask(id uint) (*model.Task, error) {
	return s.repo.FindByID(id)
}

func (s *TaskService) GetTasks(category, status string, userID uint) ([]model.Task, error) {
	tasks, err := s.repo.FindAll(category, status, userID)
	if err != nil {
		return nil, err
	}

	// 为周期任务计算失败数
	dayTaskRepo := repository.NewDayTaskRepository(s.repo.GetDB())
	for i := range tasks {
		if tasks[i].IsCycleTask {
			successCount, failedCount := dayTaskRepo.GetCycleTaskStats(
				tasks[i].ID,
				tasks[i].CycleTimeType,
				tasks[i].CycleTotal,
				tasks[i].DueDate,
			)
			tasks[i].CycleDone = successCount
			tasks[i].CycleFailed = failedCount
		}
	}

	return tasks, nil
}

func (s *TaskService) UpdateTask(task *model.Task) error {
	now := time.Now()
	var wasInProgress bool

	// 检查之前的状态是否为进行中
	if existingTask, err := s.repo.FindByID(task.ID); err == nil {
		wasInProgress = existingTask.Status == model.StatusInProgress
	}

	// 任务开始执行
	if task.Status == model.StatusInProgress && task.StartedAt == nil {
		task.StartedAt = &now
	}
	// 任务完成
	if task.Status == model.StatusDone {
		if task.FinishedAt == nil {
			task.FinishedAt = &now
		}
		if task.CompletedAt == nil {
			task.CompletedAt = &now
		}

		// 如果是周期任务且刚从进行中变为完成，创建下一个周期的任务
		if wasInProgress && task.IsCycleTask && task.CycleTimeType != "" {
			if err := s.createNextCycleTask(task); err != nil {
				// 记录错误但不影响当前任务的完成
				// 这里可以添加日志记录
			}
		}
	}
	return s.repo.Update(task)
}

func (s *TaskService) DeleteTask(id uint) error {
	return s.repo.Delete(id)
}

func (s *TaskService) GetStats(userID uint) (map[string]interface{}, error) {
	return s.repo.GetStats(userID)
}

// createNextCycleTask 创建下一个周期的任务
func (s *TaskService) createNextCycleTask(completedTask *model.Task) error {
	var nextDueDate time.Time
	now := time.Now()

	switch completedTask.CycleTimeType {
	case "daily":
		nextDueDate = now.AddDate(0, 0, 1) // 明天
	case "weekly":
		nextDueDate = now.AddDate(0, 0, 7) // 7天后
	case "monthly":
		nextDueDate = now.AddDate(0, 1, 0) // 一个月后
	case "yearly":
		nextDueDate = now.AddDate(1, 0, 0) // 一年后
	default:
		return nil // 不支持的周期类型，直接返回
	}

	// 创建新的周期任务
	nextTask := &model.Task{
		Title:         completedTask.Title,
		Description:   completedTask.Description,
		Category:      completedTask.Category,
		Status:        model.StatusTodo,
		Priority:      completedTask.Priority,
		IsCycleTask:   true,
		CycleTimeType: completedTask.CycleTimeType,
		DueDate:       &nextDueDate,
		UserID:        completedTask.UserID,
		Tags:          completedTask.Tags,
	}

	return s.repo.Create(nextTask)
}
