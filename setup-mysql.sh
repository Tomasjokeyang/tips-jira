#!/bin/bash

echo "🗄️  创建 MySQL 数据库..."

# 从 .env 读取数据库配置（如果存在）
if [ -f backend/.env ]; then
    source backend/.env
else
    DB_USER="root"
    DB_PASSWORD="MyRoot123!"
    DB_NAME="testdb"
    DB_PORT=53306
fi

# 创建数据库
mysql -P $DB_PORT -u"$DB_USER" -p"$DB_PASSWORD" -e "CREATE DATABASE IF NOT EXISTS $DB_NAME CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

if [ $? -eq 0 ]; then
    echo "✅ 数据库创建成功: $DB_NAME"
else
    echo "❌ 数据库创建失败，请检查 MySQL 服务是否运行，用户名密码是否正确"
    exit 1
fi

echo ""
echo "📝 请确保在 backend/.env 文件中配置了正确的数据库信息："
echo "   DB_HOST=localhost"
echo "   DB_PORT=$DB_PORT"
echo "   DB_USER=$DB_USER"
echo "   DB_PASSWORD=$DB_PASSWORD"
echo "   DB_NAME=$DB_NAME"
