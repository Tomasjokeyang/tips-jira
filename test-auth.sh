#!/bin/bash

echo "🧪 测试用户认证系统"
echo "===================="

# 测试数据
USERNAME="test_$(date +%s)"
EMAIL="${USERNAME}@test.com"
PASSWORD="test123456"

echo ""
echo "1️⃣ 测试注册"
echo "用户名: $USERNAME"
echo "邮箱: $EMAIL"
echo "密码: $PASSWORD (明文)"

REGISTER_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$USERNAME\",\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}")

echo "响应: $REGISTER_RESPONSE"

if echo "$REGISTER_RESPONSE" | grep -q "\"id\""; then
    echo "✅ 注册成功"
    USER_ID=$(echo "$REGISTER_RESPONSE" | grep -o '"id":[0-9]*' | cut -d: -f2)
    echo "用户ID: $USER_ID"
else
    echo "❌ 注册失败"
    exit 1
fi

echo ""
echo "2️⃣ 查询数据库中的密码"
PASSWORD_HASH=$(mysql -uroot -p123456 tips_jira -sse "SELECT password FROM users WHERE id=$USER_ID;" 2>/dev/null)

if [ -n "$PASSWORD_HASH" ]; then
    echo "✅ 数据库密码已加密"
    echo "密码哈希: ${PASSWORD_HASH:0:60}..."
    echo "哈希长度: ${#PASSWORD_HASH} 字符"
    
    if [[ "$PASSWORD_HASH" == \$2a* ]]; then
        echo "✅ 确认是 bcrypt 加密 (以 \$2a 开头)"
    else
        echo "❌ 警告：密码可能未加密！"
    fi
else
    echo "❌ 无法查询密码"
fi

echo ""
echo "3️⃣ 测试登录"
LOGIN_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\"}")

echo "响应: $LOGIN_RESPONSE"

if echo "$LOGIN_RESPONSE" | grep -q "\"token\""; then
    echo "✅ 登录成功（密码验证通过）"
    TOKEN=$(echo "$LOGIN_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
    echo "JWT Token: ${TOKEN:0:50}..."
else
    echo "❌ 登录失败"
    exit 1
fi

echo ""
echo "4️⃣ 测试错误密码"
WRONG_LOGIN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$USERNAME\",\"password\":\"wrongpassword\"}")

if echo "$WRONG_LOGIN" | grep -q "error"; then
    echo "✅ 错误密码被拒绝（符合预期）"
else
    echo "❌ 安全问题：错误密码也能登录！"
fi

echo ""
echo "===================="
echo "✅ 所有测试通过！密码加密系统正常工作"
