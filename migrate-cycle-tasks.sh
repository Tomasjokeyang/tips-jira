#!/bin/bash

echo "🔄 开始迁移周期任务字段..."

# 使用更简单的迁移方式 - 直接通过SQL命令
# 这里我们依赖于GORM的AutoMigrate，它会自动处理字段变更

echo "📝 注意：数据库迁移将在启动后端服务时自动完成"
echo "🔧 GORM的AutoMigrate会自动添加新字段并迁移数据"
echo ""
echo "🚀 请直接启动后端服务："
echo "   ./start-backend.sh"
echo ""
echo "✅ 后端服务启动时会自动应用所有数据库变更"