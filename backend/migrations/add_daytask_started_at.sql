-- 添加 started_at 列到 day_tasks 表
ALTER TABLE day_tasks ADD COLUMN started_at DATETIME NULL AFTER status;
