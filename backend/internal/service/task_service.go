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
	// 计算周期任务的总次数（忽略前端传递的 cycle_total）
	if task.IsCycleTask && task.DueDate != nil {
		task.CycleTotal = s.calculateCycleTotal(task)
		task.CycleDone = 0
		task.CycleFailed = 0
		task.CycleProgress = 0
	} else {
		// 非周期任务，清除周期相关字段
		task.CycleTotal = 0
		task.CycleDone = 0
		task.CycleFailed = 0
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

func (s *TaskService) GetTask(id uint) (*model.Task, error) {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// 为周期任务计算进度
	if task.IsCycleTask {
		dayTaskRepo := repository.NewDayTaskRepository(s.repo.GetDB())
		successCount, failedCount := dayTaskRepo.GetCycleTaskStats(
			task.ID,
			task.CycleTimeType,
			task.CycleTotal,
		task.DueDate,
	)
	task.CycleDone = successCount
	task.CycleFailed = failedCount

	// 计算进度百分比（成功+失败都算作进度）
	totalCompleted := successCount + failedCount
	if task.CycleTotal > 0 {
		// 有设定总次数
		task.CycleProgress = float64(totalCompleted) / float64(task.CycleTotal) * 100
	} else if task.DueDate != nil {
		// 无限次但有截止日期，计算实际总次数
		actualTotal := s.calculateCycleTotal(task)
		if actualTotal > 0 {
			task.CycleProgress = float64(totalCompleted) / float64(actualTotal) * 100
		}
	}
	}

	return task, nil
}

func (s *TaskService) GetTasks(category, status string, userID uint) ([]model.Task, error) {
	tasks, err := s.repo.FindAll(category, status, userID)
	if err != nil {
		return nil, err
	}

	// 为周期任务计算失败数和进度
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

			// 计算进度百分比（成功+失败都算作进度）
			totalCompleted := successCount + failedCount
			if tasks[i].CycleTotal > 0 {
				// 有设定总次数
				tasks[i].CycleProgress = float64(totalCompleted) / float64(tasks[i].CycleTotal) * 100
			} else if tasks[i].DueDate != nil {
				// 无限次但有截止日期，计算实际总次数
				actualTotal := s.calculateCycleTotal(&tasks[i])
				if actualTotal > 0 {
					tasks[i].CycleProgress = float64(totalCompleted) / float64(actualTotal) * 100
				}
			}
		}
	}

	return tasks, nil
}

func (s *TaskService) UpdateTask(task *model.Task) error {
	now := time.Now()
	var wasInProgress bool
	var wasTodo bool

	// 检查之前的状态是否为进行中或待办
	if existingTask, err := s.repo.FindByID(task.ID); err == nil {
		wasInProgress = existingTask.Status == model.StatusInProgress
		wasTodo = existingTask.Status == model.StatusTodo
	}

	// 任务开始执行: 从 todo 变为 in_progress 时,设置 has_started = true
	if task.Status == model.StatusInProgress && wasTodo {
		task.StartedAt = &now
		task.HasStarted = true
	}
	// 任务开始执行: 如果之前就是 in_progress,但没有 StartedAt,设置它
	if task.Status == model.StatusInProgress && task.StartedAt == nil {
		task.StartedAt = &now
		task.HasStarted = true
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

func (s *TaskService) GetStats(userID uint) (map[string]any, error) {
	return s.repo.GetStats(userID)
}

func (s *TaskService) UpdateTaskStatus(id uint, status model.TaskStatus) error {
	return s.repo.UpdateTaskStatus(id, status)
}

func (s *TaskService) UpdateExpiredTasks(userID uint) (int, error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// 获取用户的所有未完成任务
	tasks, err := s.repo.FindAll("", "", userID)
	if err != nil {
		return 0, err
	}

	dayTaskRepo := repository.NewDayTaskRepository(s.repo.GetDB())
	count := 0

	for _, task := range tasks {
		// 跳过已完成、已放弃、已作废的任务
		if task.Status == model.StatusDone || task.Status == model.StatusAbandoned || task.Status == model.StatusCancelled {
			continue
		}

		// 只处理有截止日期的任务
		if task.DueDate == nil {
			continue
		}

		// 判断是否过期: 截止日期的下一天已经过了今天
		dueDateNextDay := task.DueDate.AddDate(0, 0, 1)
		if dueDateNextDay.Before(today) || dueDateNextDay.Equal(today) {
			// 根据当前状态更新父任务
			switch task.Status {
			case model.StatusInProgress:
				// 进行中 -> 未完成
				if err := s.repo.UpdateTaskStatus(task.ID, model.StatusTodo); err == nil {
					count++
				}
			case model.StatusTodo:
				// 未开始 -> 保持 todo 状态，但记录已处理
				count++
			}

			// 更新所有相关的子任务(day_task)状态
			// 查找该父任务的所有子任务
			var dayTasks []model.DayTask
			dayTaskRepo.GetDB().Where("parent_task_id = ?", task.ID).Find(&dayTasks)

			for _, dayTask := range dayTasks {
				// 跳过已完成、已放弃、已作废的子任务
				if dayTask.Status == model.StatusDone || dayTask.Status == model.StatusAbandoned {
					continue
				}

				// 判断子任务日期是否过期
				dayTaskDateNextDay := dayTask.Date.AddDate(0, 0, 1)
				if dayTaskDateNextDay.Before(today) || dayTaskDateNextDay.Equal(today) {
					// 更新子任务状态
					dayTask.Status = model.StatusTodo
					dayTaskRepo.Update(&dayTask)
				}
			}
		}
	}

	return count, nil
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
