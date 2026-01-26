package api

import (
	"net/http"
	"strconv"
	"time"

	"tips-jira/internal/service"

	"github.com/gin-gonic/gin"
)

type DayTaskHandler struct {
	service *service.DayTaskService
}

func NewDayTaskHandler(s *service.DayTaskService) *DayTaskHandler {
	return &DayTaskHandler{service: s}
}

// helper: 尝试从 context 中取用户 id（根据 AuthMiddleware 可能需要调整 key）
func getUserIDFromContext(c *gin.Context) uint {
	if v, exists := c.Get("user_id"); exists {
		switch id := v.(type) {
		case uint:
			return id
		case int:
			return uint(id)
		case int64:
			return uint(id)
		case float64:
			return uint(id)
		}
	}
	// 如果 middleware 是把 user 放在其它 key，请在此处适配
	return 0
}

// GET /api/v1/day_tasks/today
func (h *DayTaskHandler) GetToday(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

tasks, err := h.service.GetTodayTasks(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tasks)
}

// GET /api/v1/day_tasks?date=2006-01-02
func (h *DayTaskHandler) GetByDate(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	date := c.Query("date") // 格式: 2006-01-02
	if date == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing date"})
		return
	}

tasks, err := h.service.GetDayTasksByDate(userID, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tasks)
}

// POST /api/v1/day_tasks/:id/start
func (h *DayTaskHandler) Start(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 64)
	if id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.service.StartDayTask(userID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// POST /api/v1/day_tasks/:id/complete
func (h *DayTaskHandler) Complete(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 64)
	if id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.service.CompleteDayTask(userID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// POST /api/v1/day_tasks/:id/abandon
func (h *DayTaskHandler) Abandon(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 64)
	if id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.service.AbandonDayTask(userID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// GET /api/v1/day_tasks/stats?date=2006-01-02
func (h *DayTaskHandler) Stats(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	dateStr := c.Query("date")
	var date time.Time
	var err error
	if dateStr == "" {
		date = time.Now()
	} else {
		date, err = time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format"})
			return
		}
	}
	// 注意：DayTaskService.GetTodayStats 当前使用 time.Now()，如需按 date 返回统计需要在服务中增加方法。
	stats, err := h.service.GetTodayStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"stats": stats, "date": date.Format("2006-01-02")})
}