#!/bin/bash

# 迁移 day_tasks 表添加 started_at 列

set -e

source .env

echo "开始迁移 day_tasks 表..."
mysql -h${DB_HOST} -P${DB_PORT} -u${DB_USER} -p${DB_PASSWORD} ${DB_NAME} <<EOF
-- 添加 started_at 列到 day_tasks 表
ALTER TABLE day_tasks ADD COLUMN started_at DATETIME NULL AFTER status;
EOF

echo "迁移完成!"
