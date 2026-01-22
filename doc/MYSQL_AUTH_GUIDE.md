# MySQL + 用户认证系统部署指南

## 📋 更新内容

### 后端更新
1. ✅ 数据库从 SQLite 迁移到 MySQL
2. ✅ 添加用户注册/登录功能
3. ✅ 实现 JWT 认证机制
4. ✅ 任务与用户关联（每个用户只能看到自己的任务）
5. ✅ 添加认证中间件保护 API

### 前端更新
1. ✅ 添加登录注册页面
2. ✅ 实现 Token 自动携带
3. ✅ 添加路由守卫
4. ✅ 用户信息展示和登出功能

---

## 🚀 快速开始

### 1. 安装 MySQL

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install mysql-server
sudo systemctl start mysql
sudo systemctl enable mysql
```

**macOS:**
```bash
brew install mysql
brew services start mysql
```

**docker container**
```bash
docker run -d \
  --name mysql8 \
  -p 53306:3306 \
  -e MYSQL_ROOT_PASSWORD=MyRoot123! \
  -e MYSQL_DATABASE=testdb \
  -e MYSQL_USER=testuser \
  -e MYSQL_PASSWORD=Test123! \
  -v mysql8_data:/var/lib/mysql \
  --restart unless-stopped \
  mysql:8.0
```

### 2. 配置数据库

#### 方式一：使用脚本自动创建
```bash
chmod +x setup-mysql.sh
bash setup-mysql.sh
```

#### 方式二：手动创建
```bash
mysql -u root -p
```

```sql
CREATE DATABASE tips_jira CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- 如需创建专用用户
CREATE USER 'tips_jira'@'localhost' IDENTIFIED BY 'your_password';
GRANT ALL PRIVILEGES ON tips_jira.* TO 'tips_jira'@'localhost';
FLUSH PRIVILEGES;
```

### 3. 配置后端环境变量

编辑 `backend/.env` 文件（已自动创建）：

```bash
# 服务器配置
SERVER_ADDR=:8080

# MySQL 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=你的MySQL密码
DB_NAME=tips_jira

# JWT 密钥（请修改为随机字符串）
JWT_SECRET=your-super-secret-key-change-me
```

### 4. 启动后端

```bash
# 停止旧的后端进程
pkill -f tips-jira

# 启动新后端
bash start-backend.sh
```

后端会自动：
- 连接 MySQL 数据库
- 创建所有必要的表（users, tasks, tags）
- 启动在 :8080 端口

### 5. 启动前端

```bash
bash start-frontend.sh
```

访问：http://localhost:5173

---

## 🔐 API 接口说明

### 认证接口（无需 Token）

#### 注册
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "username": "testuser",
  "email": "test@example.com",
  "password": "123456",
  "nickname": "测试用户"
}
```

#### 登录
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "username": "testuser",
  "password": "123456"
}
```

**响应：**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "nickname": "测试用户"
  }
}
```

### 需要认证的接口（需要 Token）

所有任务相关接口都需要在 Header 中携带 Token：

```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

#### 获取用户信息
```http
GET /api/v1/profile
Authorization: Bearer {token}
```

#### 创建任务
```http
POST /api/v1/tasks
Authorization: Bearer {token}
Content-Type: application/json

{
  "title": "跑步",
  "category": "exercise",
  "priority": "medium",
  "description": "每天跑5公里"
}
```

#### 获取任务列表（只返回当前用户的任务）
```http
GET /api/v1/tasks
Authorization: Bearer {token}
```

---

## 🎨 前端页面说明

### 1. 登录/注册页面 (`/login`)
- 支持用户名/密码登录
- 支持新用户注册
- 渐变背景设计
- 表单验证

### 2. 主应用页面（需要登录）
- `/tasks` - 任务列表
- `/board` - 看板视图
- `/statistics` - 数据统计

### 3. 自动跳转
- 未登录访问主页 → 自动跳转到登录页
- Token 过期 → 自动跳转到登录页
- 登录成功 → 自动跳转到任务列表

---

## 🔧 开发调试

### 测试用户注册
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "email": "admin@example.com",
    "password": "123456",
    "nickname": "管理员"
  }'
```

### 测试用户登录
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "123456"
  }'
```

### 测试创建任务（需要替换 TOKEN）
```bash
TOKEN="你的token"
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "测试任务",
    "category": "work",
    "priority": "high",
    "status": "todo"
  }'
```

---

## 📊 数据库表结构

### users 表
```sql
id          INT          主键
username    VARCHAR(255) 唯一，用户名
email       VARCHAR(255) 唯一，邮箱
password    VARCHAR(255) 加密后的密码
nickname    VARCHAR(255) 昵称
avatar      VARCHAR(255) 头像URL
created_at  DATETIME     创建时间
updated_at  DATETIME     更新时间
```

### tasks 表（新增 user_id 字段）
```sql
id          INT          主键
title       VARCHAR(255) 标题
description TEXT         描述
category    VARCHAR(20)  类别
status      VARCHAR(20)  状态
priority    VARCHAR(20)  优先级
due_date    DATETIME     截止日期
user_id     INT          外键，关联用户
created_at  DATETIME     创建时间
updated_at  DATETIME     更新时间
```

---

## 🔒 安全注意事项

1. **生产环境必须修改**：
   - JWT_SECRET：使用强随机字符串
   - MySQL 密码：使用复杂密码

2. **Token 有效期**：
   - 默认 7 天过期
   - 可在 `backend/internal/service/user_service.go` 中修改

3. **密码加密**：
   - 使用 bcrypt 加密
   - Cost 为 14

4. **CORS 配置**：
   - 开发环境允许 localhost:5173
   - 生产环境需要修改为实际域名

---

## 📝 迁移现有数据

如果有 SQLite 数据需要迁移到 MySQL：

```bash
# 1. 导出 SQLite 数据
sqlite3 tips_jira.db .dump > dump.sql

# 2. 修改 dump.sql（移除 SQLite 特有语法）
# 3. 导入 MySQL
mysql -u root -p tips_jira < dump.sql
```

---

## ❓ 常见问题

### 1. 后端启动失败：连接数据库失败
**原因**：MySQL 未启动或配置错误
**解决**：
```bash
# 检查 MySQL 状态
sudo systemctl status mysql

# 检查 .env 配置
cat backend/.env
```

### 2. 前端请求返回 401
**原因**：Token 无效或未携带
**解决**：
- 检查浏览器 localStorage 中是否有 token
- 清除 localStorage 重新登录

### 3. 注册失败：用户名已存在
**原因**：用户名或邮箱重复
**解决**：使用不同的用户名或邮箱

---

## 🎉 完成！

现在您的系统已经支持：
- ✅ MySQL 数据库存储
- ✅ 多用户注册登录
- ✅ 数据隔离（用户只能看到自己的任务）
- ✅ JWT 认证保护
- ✅ 可部署到远程服务器

开始使用：http://localhost:5173/login
