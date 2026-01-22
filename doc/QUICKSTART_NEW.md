# ⚡ 快速启动指南（MySQL + 用户认证版本）

## 🎯 一键部署（推荐）

### 步骤 1：安装 MySQL
```bash
# Ubuntu/Debian
sudo apt install mysql-server

# macOS
brew install mysql
brew services start mysql
```

### 步骤 2：创建数据库并启动
```bash
# 进入项目目录
cd /home/jokeyang/project/2026/tips-jira

# 创建数据库（根据提示输入 MySQL root 密码）
bash setup-mysql.sh

# 启动后端（会自动创建表）
bash start-backend.sh

# 启动前端（新终端窗口）
bash start-frontend.sh
```

### 步骤 3：访问应用
打开浏览器：http://localhost:5173

**首次使用**：
1. 点击"注册"标签页
2. 填写用户名、邮箱、密码
3. 注册成功后切换到"登录"
4. 登录即可使用

---

## 🔧 配置说明

### 数据库配置文件：`backend/.env`

```bash
# MySQL 配置（根据实际情况修改）
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=你的MySQL密码  # ⚠️ 必须修改
DB_NAME=tips_jira

# JWT 密钥（生产环境必须修改）
JWT_SECRET=your-secret-key  # ⚠️ 建议修改
```

---

## 📱 使用流程

```
1. 访问登录页 (http://localhost:5173/login)
   ↓
2. 注册新用户
   ↓
3. 登录系统
   ↓
4. 创建任务
   ↓
5. 管理任务（只能看到自己的任务）
```

---

## 🧪 测试 API

### 1. 注册用户
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "123456"
  }'
```

### 2. 登录获取 Token
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "123456"
  }'
```

返回：
```json
{
  "token": "eyJhbGc...",
  "user": {...}
}
```

### 3. 使用 Token 创建任务
```bash
# 替换 YOUR_TOKEN 为上一步获取的 token
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "title": "测试任务",
    "category": "work",
    "priority": "high",
    "status": "todo"
  }'
```

---

## 🐛 故障排除

### 问题 1：后端启动失败
```bash
# 检查 MySQL 是否运行
sudo systemctl status mysql

# 检查配置文件
cat backend/.env

# 查看后端日志
tail -f backend.log
```

### 问题 2：前端无法连接后端
```bash
# 检查后端是否运行
curl http://localhost:8080/health

# 应该返回：{"status":"ok"}
```

### 问题 3：登录后立即跳回登录页
- 清除浏览器 localStorage
- 检查后端 JWT_SECRET 配置
- 查看浏览器控制台错误信息

---

## 📊 数据库管理

### 查看用户
```bash
mysql -u root -p tips_jira -e "SELECT id, username, email, nickname, created_at FROM users;"
```

### 查看任务
```bash
mysql -u root -p tips_jira -e "SELECT id, title, category, status, user_id FROM tasks;"
```

### 清空数据（谨慎）
```bash
mysql -u root -p tips_jira -e "TRUNCATE tasks; TRUNCATE users;"
```

---

## 🎉 完成！

系统已成功运行，现在可以：
- ✅ 多用户使用同一个系统
- ✅ 每个用户的数据相互隔离
- ✅ 数据持久化存储在 MySQL
- ✅ 支持远程部署

**下一步**：阅读 `MYSQL_AUTH_GUIDE.md` 了解更多高级功能
