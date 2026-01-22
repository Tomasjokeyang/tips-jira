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
	return s.repo.Create(task)
}

func (s *TaskService) GetTask(id uint) (*model.Task, error) {
	return s.repo.FindByID(id)
}

func (s *TaskService) GetTasks(category, status string, userID uint) ([]model.Task, error) {
	return s.repo.FindAll(category, status, userID)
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
