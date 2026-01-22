#!/bin/bash

# 清除指定用户
USERNAME="$1"

if [ -z "$USERNAME" ]; then
    echo "用法: bash clear-user.sh <用户名>"
    exit 1
fi

echo "清除用户: $USERNAME"
mysql -uroot -p123456 tips_jira -e "DELETE FROM users WHERE username='$USERNAME';"

if [ $? -eq 0 ]; then
    echo "✅ 用户已删除"
else
    echo "❌ 删除失败"
fi
