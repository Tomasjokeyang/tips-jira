# 周期任务功能升级指南

## 📋 升级概述

本次升级修正了前后端数据模型不一致的问题，并完善了周期任务的业务逻辑。

## 🔧 主要变更

### 1. 后端模型修正 (`backend/internal/model/task.go`)

**之前：**
```go
CycleTask     uint           `gorm:"not null" json:"cycle_task"`
CycleTimeType uint           `json:"cycle_time_type"`
```

**修正后：**
```go
IsCycleTask   bool           `gorm:"default:false" json:"is_cycle_task"`
CycleTimeType string         `gorm:"type:varchar(20)" json:"cycle_time_type"`
```

### 2. 前端类型定义修正 (`frontend/src/types/task.ts`)

**新增字段：**
```typescript
export interface Task {
  // ... 其他字段
  is_cycle_task?: boolean
  cycle_time_type?: string
}
```

### 3. 前端表单逻辑修正 (`frontend/src/pages/TaskList.tsx`)

- 修正了字段映射逻辑
- 在任务标题旁显示"周期"标签
- 优化了数据清理逻辑

### 4. 后端业务逻辑增强 (`backend/internal/service/task_service.go`)

**新增功能：**
- 周期任务完成后自动创建下一个周期的任务
- 支持每日、每周、每月三种周期类型
- 状态变更的精确检测

## 🚀 部署步骤

### 1. 执行数据库迁移

```bash
# 运行迁移脚本
./migrate-cycle-tasks.sh
```

### 2. 启动后端服务

```bash
# 启动后端（会自动应用新的数据模型）
./start-backend.sh
```

### 3. 启动前端服务

```bash
# 启动前端
./start-frontend.sh
```

## 📊 数据迁移说明

迁移脚本会：

1. **检查字段存在性**：检查是否已存在新字段
2. **添加新字段**：
   - `is_cycle_task` (BOOLEAN, 默认 FALSE)
   - `cycle_time_type` (VARCHAR(20))
3. **迁移旧数据**：
   - 将旧的非零 `cycle_task` 值转换为 `is_cycle_task = TRUE`
   - 将旧的数字 `cycle_time_type` 映射为字符串：
     - 1 → 'daily'
     - 2 → 'weekly' 
     - 3 → 'monthly'

## 🎯 功能特性

### 周期任务工作流

1. **创建周期任务**：
   - 选择"是"作为周期任务
   - 选择周期类型（每日/每周/每月）
   - 任务完成时自动创建下一个周期任务

2. **自动生成规则**：
   - **每日**：完成后第二天创建新任务
   - **每周**：完成后第7天创建新任务
   - **每月**：完成后一个月后创建新任务

3. **UI展示**：
   - 周期任务在标题旁显示紫色"周期"标签
   - 保持了原有的所有功能

## ⚠️ 注意事项

1. **向后兼容**：现有的周期任务数据会自动迁移
2. **数据库安全**：迁移脚本会先检查字段是否存在，避免重复添加
3. **错误处理**：如果自动生成下一个周期任务失败，不会影响当前任务的完成
4. **默认值**：新创建的普通任务 `is_cycle_task` 默认为 `false`

## 🧪 测试建议

1. **基本功能测试**：
   - 创建普通任务
   - 创建周期任务（三种类型）
   - 完成周期任务，检查是否自动生成新任务

2. **数据验证测试**：
   - 检查旧数据是否正确迁移
   - 验证字段类型和默认值

3. **UI测试**：
   - 验证周期任务标签显示
   - 验证表单逻辑是否正确

## 📝 技术细节

### 数据库表结构变更

```sql
-- 新增字段
ALTER TABLE tasks ADD COLUMN is_cycle_task BOOLEAN DEFAULT FALSE;
ALTER TABLE tasks ADD COLUMN cycle_time_type VARCHAR(20);

-- 数据迁移
UPDATE tasks SET is_cycle_task = TRUE WHERE cycle_task > 0;
UPDATE tasks SET cycle_time_type = CASE 
    WHEN cycle_time_type = 1 THEN 'daily'
    WHEN cycle_time_type = 2 THEN 'weekly' 
    WHEN cycle_time_type = 3 THEN 'monthly'
    ELSE NULL
END WHERE cycle_time_type > 0;
```

### API 兼容性

- 保持原有 API 接口不变
- 新增字段为可选字段
- 响应格式保持兼容

## 🎉 升级完成

完成上述步骤后，您的 Jira 任务管理系统将拥有完整的周期任务功能，包括：
- ✅ 前后端数据模型一致
- ✅ 周期任务自动生成
- ✅ 用户友好的界面
- ✅ 完整的数据迁移