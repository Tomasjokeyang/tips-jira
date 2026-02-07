package service

import (
	"time"
	"tips-jira/internal/model"
	"tips-jira/internal/repository"
)

type StatisticsService struct {
	taskRepo    *repository.TaskRepository
	dayTaskRepo *repository.DayTaskRepository
}

func NewStatisticsService(taskRepo *repository.TaskRepository, dayTaskRepo *repository.DayTaskRepository) *StatisticsService {
	return &StatisticsService{
		taskRepo:    taskRepo,
		dayTaskRepo: dayTaskRepo,
	}
}

// DailyStats 每日统计
type DailyStats struct {
	Date      string `json:"date"`
	Completed int    `json:"completed"`
	Failed    int    `json:"failed"`
	Cancelled int    `json:"cancelled"`
	Started   int    `json:"started"`
	Total     int    `json:"total"`
}

// MonthlyStats 月度统计
type MonthlyStats struct {
	Month     string `json:"month"`
	Total     int    `json:"total"`
	Completed int    `json:"completed"`
	Failed    int    `json:"failed"`
	Cancelled int    `json:"cancelled"`
	Started   int    `json:"started"`
}

// OverviewStats 概览统计
type OverviewStats struct {
	TotalTasks      int     `json:"total_tasks"`
	CompletedTasks  int     `json:"completed_tasks"`
	InProgressTasks int     `json:"in_progress_tasks"`
	FailedTasks     int     `json:"failed_tasks"`
	CancelledTasks  int     `json:"cancelled_tasks"`
	CompletionRate  float64 `json:"completion_rate"`
}

// CategoryStats 类别统计
type CategoryStats struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

// PriorityStats 优先级统计
type PriorityStats struct {
	Priority string `json:"priority"`
	Count    int    `json:"count"`
}

// GetDailyStats 获取每日统计
func (s *StatisticsService) GetDailyStats(userID uint, startDate, endDate time.Time, taskType string) ([]DailyStats, error) {
	var stats []DailyStats

	// 确定查询的表和失败判断逻辑
	var tableName string
	var failedCondition string
	var dateField string
	if taskType == "child" {
		tableName = "day_tasks"
		// 子任务：todo 状态且 date < 今天
		failedCondition = `status = 'todo' AND date < CURDATE()`
		// 对于子任务，使用日期字段
		dateField = "date"
	} else {
		tableName = "tasks"
		// 父任务：todo 状态且 has_started = true 且过期
		failedCondition = `status = 'todo' AND has_started = 1 AND due_date < NOW()`
		// 对于父任务，使用完成时间(如果有)，否则用截止日期，否则用创建时间
		dateField = "COALESCE(completed_at, due_date, COALESCE(started_at, created_at))"
	}

	// 按天统计
	query := `
		SELECT
			DATE(` + dateField + `) as date,
			SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) as completed,
			SUM(CASE WHEN ` + failedCondition + ` THEN 1 ELSE 0 END) as failed,
			SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) as cancelled,
			SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) as started,
			COUNT(*) as total
		FROM ` + tableName + `
		WHERE user_id = ? AND DATE(` + dateField + `) BETWEEN ? AND ?
		GROUP BY DATE(` + dateField + `)
		ORDER BY date ASC
	`

	rows, err := s.taskRepo.GetDB().Raw(
		query,
		model.StatusDone,
		model.StatusCancelled,
		model.StatusInProgress,
		userID,
		startDate.Format("2006-01-02"),
		endDate.Format("2006-01-02"),
	).Rows()

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var stat DailyStats
		var date time.Time
		err := rows.Scan(
			&date,
			&stat.Completed,
			&stat.Failed,
			&stat.Cancelled,
			&stat.Started,
			&stat.Total,
		)
		if err != nil {
			return nil, err
		}
		stat.Date = date.Format("2006-01-02")
		stats = append(stats, stat)
	}

	return stats, nil
}

// GetMonthlyStats 获取月度统计
func (s *StatisticsService) GetMonthlyStats(userID uint, year int, taskType string) ([]MonthlyStats, error) {
	var stats []MonthlyStats

	// 确定查询的表和失败判断逻辑
	var tableName string
	var failedCondition string
	var dateField string
	if taskType == "child" {
		tableName = "day_tasks"
		// 子任务：todo 状态且 date < 今天
		failedCondition = `status = 'todo' AND date < CURDATE()`
		dateField = "date"
	} else {
		tableName = "tasks"
		// 父任务：todo 状态且 has_started = true 且过期
		failedCondition = `status = 'todo' AND has_started = 1 AND due_date < NOW()`
		// 对于父任务，使用完成时间(如果有)，否则用截止日期，否则用创建时间
		dateField = "COALESCE(completed_at, due_date, COALESCE(started_at, created_at))"
	}

	query := `
		SELECT
			DATE_FORMAT(` + dateField + `, '%Y-%m') as month,
			COUNT(*) as total,
			SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) as completed,
			SUM(CASE WHEN ` + failedCondition + ` THEN 1 ELSE 0 END) as failed,
			SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) as cancelled,
			SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) as started
		FROM ` + tableName + `
		WHERE user_id = ? AND YEAR(` + dateField + `) = ?
		GROUP BY DATE_FORMAT(` + dateField + `, '%Y-%m')
		ORDER BY month DESC
		LIMIT 12
	`

	rows, err := s.taskRepo.GetDB().Raw(
		query,
		model.StatusDone,
		model.StatusCancelled,
		model.StatusInProgress,
		userID,
		year,
	).Rows()

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var stat MonthlyStats
		err := rows.Scan(
			&stat.Month,
			&stat.Total,
			&stat.Completed,
			&stat.Failed,
			&stat.Cancelled,
			&stat.Started,
		)
		if err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

// GetOverviewStats 获取概览统计
func (s *StatisticsService) GetOverviewStats(userID uint, startDate, endDate time.Time, taskType string) (OverviewStats, error) {
	var stats OverviewStats

	var tableName string
	var dateField string
	if taskType == "child" {
		tableName = "day_tasks"
		dateField = "date"
	} else {
		tableName = "tasks"
		// 对于父任务，使用完成时间(如果有)，否则用截止日期，否则用创建时间
		dateField = "COALESCE(completed_at, due_date, COALESCE(started_at, created_at))"
	}

	// 构建WHERE条件
	baseCondition := "WHERE user_id = ? AND DATE(" + dateField + ") BETWEEN ? AND ?"

	// 根据任务类型选择合适的模型
	if taskType == "child" {
		// 总任务数
		var totalTasks int64
		s.taskRepo.GetDB().Table(tableName).Where("user_id = ? AND DATE(date) BETWEEN ? AND ?", userID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).Count(&totalTasks)
		stats.TotalTasks = int(totalTasks)

		// 已完成任务数
		var completedTasks int64
		s.taskRepo.GetDB().Table(tableName).Where("user_id = ? AND status = ? AND DATE(date) BETWEEN ? AND ?", userID, model.StatusDone, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).Count(&completedTasks)
		stats.CompletedTasks = int(completedTasks)

		// 进行中任务数
		var inProgressTasks int64
		s.taskRepo.GetDB().Table(tableName).Where("user_id = ? AND status = ? AND DATE(date) BETWEEN ? AND ?", userID, model.StatusInProgress, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).Count(&inProgressTasks)
		stats.InProgressTasks = int(inProgressTasks)

		// 失败任务数 (todo 且 date < 今天)
		var failedTasks int64
		s.taskRepo.GetDB().Raw(`
			SELECT COUNT(*) FROM `+tableName+`
			`+baseCondition+` AND status = ? AND date < CURDATE()
		`, userID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), model.StatusTodo).Scan(&failedTasks)
		stats.FailedTasks = int(failedTasks)

		// 作废任务数
		var cancelledTasks int64
		s.taskRepo.GetDB().Table(tableName).Where("user_id = ? AND status = ? AND DATE(date) BETWEEN ? AND ?", userID, model.StatusCancelled, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).Count(&cancelledTasks)
		stats.CancelledTasks = int(cancelledTasks)
	} else {
		// 总任务数
		var totalTasks int64
		s.taskRepo.GetDB().Model(&model.Task{}).Where("user_id = ? AND DATE(COALESCE(completed_at, due_date, COALESCE(started_at, created_at))) BETWEEN ? AND ?", userID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).Count(&totalTasks)
		stats.TotalTasks = int(totalTasks)

		// 已完成任务数
		var completedTasks int64
		s.taskRepo.GetDB().Model(&model.Task{}).Where("user_id = ? AND status = ? AND DATE(COALESCE(completed_at, due_date, COALESCE(started_at, created_at))) BETWEEN ? AND ?", userID, model.StatusDone, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).Count(&completedTasks)
		stats.CompletedTasks = int(completedTasks)

		// 进行中任务数
		var inProgressTasks int64
		s.taskRepo.GetDB().Model(&model.Task{}).Where("user_id = ? AND status = ? AND DATE(COALESCE(completed_at, due_date, COALESCE(started_at, created_at))) BETWEEN ? AND ?", userID, model.StatusInProgress, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).Count(&inProgressTasks)
		stats.InProgressTasks = int(inProgressTasks)

		// 失败任务数 (未开始 + 未完成)
		var failedTasks int64
		s.taskRepo.GetDB().Raw(`
			SELECT COUNT(*) FROM `+tableName+`
			`+baseCondition+` AND status = ? AND has_started = 0 AND due_date < NOW()
		`, userID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), model.StatusTodo).Scan(&failedTasks)
		stats.FailedTasks = int(failedTasks)

		var failedStarted int64
		s.taskRepo.GetDB().Raw(`
			SELECT COUNT(*) FROM `+tableName+`
			`+baseCondition+` AND status = ? AND has_started = 1 AND due_date < NOW()
		`, userID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), model.StatusTodo).Scan(&failedStarted)
		stats.FailedTasks += int(failedStarted)

		// 作废任务数
		var cancelledTasks int64
		s.taskRepo.GetDB().Model(&model.Task{}).Where("user_id = ? AND status = ? AND DATE(COALESCE(completed_at, due_date, COALESCE(started_at, created_at))) BETWEEN ? AND ?", userID, model.StatusCancelled, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).Count(&cancelledTasks)
		stats.CancelledTasks = int(cancelledTasks)
	}

	// 计算完成率
	if stats.TotalTasks > 0 {
		stats.CompletionRate = float64(stats.CompletedTasks) / float64(stats.TotalTasks) * 100
	}

	return stats, nil
}

// GetCategoryStats 获取类别统计
func (s *StatisticsService) GetCategoryStats(userID uint, startDate, endDate time.Time, taskType string) ([]CategoryStats, error) {
	var stats []CategoryStats

	if taskType == "child" {
		// 子任务：通过关联父任务获取类别
		rows, err := s.taskRepo.GetDB().Raw(`
			SELECT
				COALESCE(t.category, 'work') as category,
				COUNT(*) as count
			FROM day_tasks dt
			INNER JOIN tasks t ON dt.parent_task_id = t.id
			WHERE dt.user_id = ? AND DATE(dt.date) BETWEEN ? AND ?
			GROUP BY t.category
			ORDER BY count DESC
		`, userID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).Rows()

		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var stat CategoryStats
			err := rows.Scan(&stat.Category, &stat.Count)
			if err != nil {
				return nil, err
			}
			stats = append(stats, stat)
		}
	} else {
		// 父任务：直接查询
		rows, err := s.taskRepo.GetDB().Raw(`
			SELECT
				COALESCE(category, 'work') as category,
				COUNT(*) as count
			FROM tasks
			WHERE user_id = ? AND DATE(COALESCE(completed_at, due_date, COALESCE(started_at, created_at))) BETWEEN ? AND ?
			GROUP BY category
			ORDER BY count DESC
		`, userID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).Rows()

		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var stat CategoryStats
			err := rows.Scan(&stat.Category, &stat.Count)
			if err != nil {
				return nil, err
			}
			stats = append(stats, stat)
		}
	}

	return stats, nil
}

// GetPriorityStats 获取优先级统计
func (s *StatisticsService) GetPriorityStats(userID uint, startDate, endDate time.Time, taskType string) ([]PriorityStats, error) {
	var stats []PriorityStats

	if taskType == "child" {
		// 子任务：通过关联父任务获取优先级
		rows, err := s.taskRepo.GetDB().Raw(`
			SELECT
				COALESCE(t.priority, 'medium') as priority,
				COUNT(*) as count
			FROM day_tasks dt
			INNER JOIN tasks t ON dt.parent_task_id = t.id
			WHERE dt.user_id = ? AND DATE(dt.date) BETWEEN ? AND ?
			GROUP BY t.priority
			ORDER BY count DESC
		`, userID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).Rows()

		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var stat PriorityStats
			err := rows.Scan(&stat.Priority, &stat.Count)
			if err != nil {
				return nil, err
			}
			stats = append(stats, stat)
		}
	} else {
		// 父任务：直接查询
		rows, err := s.taskRepo.GetDB().Raw(`
			SELECT
				COALESCE(priority, 'medium') as priority,
				COUNT(*) as count
			FROM tasks
			WHERE user_id = ? AND DATE(COALESCE(completed_at, due_date, COALESCE(started_at, created_at))) BETWEEN ? AND ?
			GROUP BY priority
			ORDER BY count DESC
		`, userID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).Rows()

		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var stat PriorityStats
			err := rows.Scan(&stat.Priority, &stat.Count)
			if err != nil {
				return nil, err
			}
			stats = append(stats, stat)
		}
	}

	return stats, nil
}
