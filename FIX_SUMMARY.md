# 代码修复说明

## 问题描述

1. **完成按钮点击卡顿** - 连续点击导致重复生成任务
2. **周期任务进度总数不对** - `calculateCycleTotal` 计算不准确
3. **今日任务显示两条相同的周期任务** - `GenerateTodayTasks` 重复生成
4. **父任务删除后，未完成的子任务仍在今日任务显示** - 查询未过滤已删除的父任务

## 修复内容

### 1. 前端防止重复提交 (`frontend/src/pages/Home.tsx`)

**问题：** 点击完成按钮后，由于网络延迟，用户可能多次点击，导致多次调用 API。

**修复：**
- 添加 `completingTaskId` 状态跟踪正在完成的任务
- 在 `handleCompleteTask` 中检查是否已经在处理该任务
- 在按钮上显示 `loading` 状态

**代码：**
```typescript
const [completingTaskId, setCompletingTaskId] = useState<number | null>(null)

const handleCompleteTask = async (taskId: number) => {
  // 防止重复提交
  if (completingTaskId === taskId) {
    return
  }

  try {
    setCompletingTaskId(taskId)
    await dayTaskApi.completeDayTask(taskId)
    message.success('已完成')
    await loadHomeData()
  } catch (error) {
    console.error('完成任务失败:', error)
    message.error('完成失败')
  } finally {
    setCompletingTaskId(null)
  }
}
```

---

### 2. 修复周期任务总数计算 (`backend/internal/service/task_service.go`)

**问题：** `calculateCycleTotal` 函数计算不准确，特别是对于周、月、年任务。

**修复：**
- 修正周任务的计算逻辑
- 修正月任务的计算逻辑  
- 确保至少包含起始周期

**代码：**
```go
case "weekly":
    // 周任务：周数差
    days := int(dueDate.Sub(startDate).Hours() / 24)
    weeks := days / 7
    // 如果剩余天数大于0，说明还有额外的一周
    if days%7 > 0 {
        return weeks + 1
    }
    return weeks + 1 // 至少包含开始周
```

---

### 3. 修复今日任务重复生成 (`backend/internal/service/day_task_service.go`)

**问题：** `GenerateTodayTasks` 函数中，`today` 变量包含时间，导致比较不准确。

**修复：**
- 使用 `todayDate` 只保留日期部分
- 确保 `CheckIfExists` 的检查准确

**代码：**
```go
func (s *DayTaskService) GenerateTodayTasks(userID uint) error {
    today := time.Now()
    todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
    // ... 使用 todayDate 进行比较
}
```

---

### 4. 过滤已删除父任务的子任务 (`backend/internal/repository/day_task_repository.go`)

**问题：** 查询今日任务时，没有过滤父任务已删除的记录。

**修复：**
- 在 `GetTodayTasks` 中添加 LEFT JOIN 查询
- 过滤 `tasks.deleted_at IS NULL`
- 对同一父任务的子任务去重，只保留一条

**代码：**
```go
func (r *DayTaskRepository) GetTodayTasks(userID uint) ([]model.DayTask, error) {
    // 获取今天的每日任务，并且父任务未删除
    err := r.db.Preload("ParentTask").
        Joins("LEFT JOIN tasks ON day_tasks.parent_task_id = tasks.id").
        Where("day_tasks.date = ? AND day_tasks.user_id = ? AND (tasks.id IS NULL OR tasks.deleted_at IS NULL)", todayStr, userID).
        Find(&dayTasks).Error
    
    // 去重：同一个父任务只保留一条
    taskMap := make(map[uint]model.DayTask)
    for _, dt := range dayTasks {
        taskMap[dt.ParentTaskID] = dt
    }
    
    // 转换为切片
    result := make([]model.DayTask, 0, len(taskMap))
    for _, dt := range taskMap {
        result = append(result, dt)
    }
    
    return result, nil
}
```

---

## 测试建议

1. **测试完成按钮**
   - 创建一个任务
   - 快速多次点击完成按钮
   - 确认只完成一次，按钮显示 loading 状态

2. **测试周期任务总数**
   - 创建日任务：1月1日开始，1月10日结束，应显示 10 次
   - 创建周任务：周一开始，下周一结束，应显示 2 周
   - 创建月任务：1月1日开始，3月31日结束，应显示 3 个月

3. **测试今日任务去重**
   - 创建一个周期任务
   - 多次刷新今日任务页面
   - 确认同一个周期任务只显示一条

4. **测试父任务删除**
   - 创建一个周期任务
   - 等待生成今日任务
   - 删除父任务
   - 确认今日任务中不再显示该任务的子任务

---

## 部署说明

### 后端

```bash
cd backend
go build -o tips-jira cmd/server/main.go
sudo systemctl restart tips-jira-backend
```

### 前端

```bash
cd frontend
npm run build
# 重新部署 dist 目录
```

### Docker

```bash
docker-compose -f docker-compose.prod.yml up -d --build
```

---

## 注意事项

1. **数据库已有重复数据** - 需要手动清理
2. **已有错误的周期任务** - 需要重新创建
3. **测试环境验证** - 建议先在测试环境验证

---

## 清理重复数据的 SQL

```sql
-- 清理今日任务中同一父任务的重复记录（保留 ID 最小的）
DELETE d1 FROM day_tasks d1
INNER JOIN day_tasks d2 
    ON d1.parent_task_id = d2.parent_task_id 
    AND d1.date = d2.date 
    AND d1.id > d2.id
WHERE d1.date = CURDATE();
```
