package api

import (
	"net/http"
	"time"

	"tips-jira/internal/service"

	"github.com/gin-gonic/gin"
)

type HomeHandler struct {
	dayTaskService *service.DayTaskService
	taskService    *service.TaskService
}

func NewHomeHandler(dayTaskService *service.DayTaskService, taskService *service.TaskService) *HomeHandler {
	return &HomeHandler{
		dayTaskService: dayTaskService,
		taskService:    taskService,
	}
}

// HomeResponse 首页响应结构
type HomeResponse struct {
	Date          string                 `json:"date"`
	TodayTasks    []TaskWithParentInfo   `json:"today_tasks"`
	Stats         map[string]interface{} `json:"stats"`
	UpcomingTasks []TaskWithParentInfo   `json:"upcoming_tasks"`
}

// TaskWithParentInfo 包含父任务信息的任务
type TaskWithParentInfo struct {
	ID            uint                  `json:"id"`
	Date          string                `json:"date"`
	Status        string                `json:"status"`
	CompletedAt   *time.Time            `json:"completed_at,omitempty"`
	ParentTask    ParentTaskInfo        `json:"parent_task"`
}

// ParentTaskInfo 父任务信息
type ParentTaskInfo struct {
	ID            uint       `json:"id"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	Category      string     `json:"category"`
	Priority      string     `json:"priority"`
	IsCycleTask   bool       `json:"is_cycle_task"`
	CycleTimeType string     `json:"cycle_time_type,omitempty"`
	CycleTotal    int        `json:"cycle_total"`
	CycleDone     int        `json:"cycle_done"`
	DueDate       *time.Time `json:"due_date,omitempty"`
	StartedAt     *time.Time `json:"started_at,omitempty"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	Status        string     `json:"status"`
}

// GetHome 获取首页数据
// GET /api/v1/home
func (h *HomeHandler) GetHome(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// 获取今日日期
	today := time.Now()

	// 获取今日任务
	dayTasks, err := h.dayTaskService.GetTodayTasks(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为带父任务信息的格式
	todayTasks := make([]TaskWithParentInfo, 0, len(dayTasks))
	for _, dt := range dayTasks {
		todayTasks = append(todayTasks, TaskWithParentInfo{
			ID:          dt.ID,
			Date:        dt.Date.Format("2006-01-02"),
			Status:      string(dt.Status),
			CompletedAt: dt.CompletedAt,
		ParentTask: ParentTaskInfo{
			ID:            dt.ParentTask.ID,
			Title:         dt.ParentTask.Title,
			Description:   dt.ParentTask.Description,
			Category:      string(dt.ParentTask.Category),
			Priority:      string(dt.ParentTask.Priority),
			IsCycleTask:   dt.ParentTask.IsCycleTask,
			CycleTimeType: dt.ParentTask.CycleTimeType,
			CycleTotal:    dt.ParentTask.CycleTotal,
			CycleDone:     dt.ParentTask.CycleDone,
			DueDate:       dt.ParentTask.DueDate,
			StartedAt:     dt.ParentTask.StartedAt,
			CompletedAt:   dt.ParentTask.CompletedAt,
			Status:        string(dt.ParentTask.Status),
		},
		})
	}

	// 获取今日统计
	stats, err := h.dayTaskService.GetTodayStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 获取即将到期的任务（未来3天内到期的任务）
	upcomingTasks, err := h.getUpcomingTasks(userID, today)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := HomeResponse{
		Date:          today.Format("2006-01-02"),
		TodayTasks:    todayTasks,
		Stats:         stats,
		UpcomingTasks: upcomingTasks,
	}

	c.JSON(http.StatusOK, response)
}

// getUpcomingTasks 获取即将到期的任务
func (h *HomeHandler) getUpcomingTasks(userID uint, today time.Time) ([]TaskWithParentInfo, error) {
	// 获取未来7天的每日任务
	tasks, err := h.dayTaskService.GetDayTasksByDate(userID, today.AddDate(0, 0, 1).Format("2006-01-02"))
	if err != nil {
		return nil, err
	}

	result := make([]TaskWithParentInfo, 0, len(tasks))
	for _, dt := range tasks {
		result = append(result, TaskWithParentInfo{
			ID:          dt.ID,
			Date:        dt.Date.Format("2006-01-02"),
			Status:      string(dt.Status),
			CompletedAt: dt.CompletedAt,
		ParentTask: ParentTaskInfo{
			ID:            dt.ParentTask.ID,
			Title:         dt.ParentTask.Title,
			Description:   dt.ParentTask.Description,
			Category:      string(dt.ParentTask.Category),
			Priority:      string(dt.ParentTask.Priority),
			IsCycleTask:   dt.ParentTask.IsCycleTask,
			CycleTimeType: dt.ParentTask.CycleTimeType,
			CycleTotal:    dt.ParentTask.CycleTotal,
			CycleDone:     dt.ParentTask.CycleDone,
			DueDate:       dt.ParentTask.DueDate,
			StartedAt:     dt.ParentTask.StartedAt,
			CompletedAt:   dt.ParentTask.CompletedAt,
			Status:        string(dt.ParentTask.Status),
		},
		})
	}

	return result, nil
}
