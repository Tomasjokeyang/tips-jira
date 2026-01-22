# 快速启动指南

## ✅ 后端已恢复

后端代码已完全恢复,可以立即使用!

## 🚀 启动后端

```bash
cd /home/jokeyang/project/2026/tips-jira
./start-backend.sh
```

服务将在 **http://localhost:8080** 启动

## 🧪 测试 API

```bash
# 健康检查
curl http://localhost:8080/health

# 创建任务
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "我的第一个任务",
    "description": "这是任务描述",
    "category": "work",
    "priority": "high",
    "status": "todo"
  }'

# 获取任务列表
curl http://localhost:8080/api/v1/tasks

# 获取统计数据
curl http://localhost:8080/api/v1/stats
```

## 📁 后端结构

```
backend/
├── cmd/server/main.go          # 入口文件
├── internal/
│   ├── api/                    # HTTP 处理层
│   │   ├── routes.go           # 路由配置
│   │   ├── task_handler.go     # 任务处理器
│   │   └── tag_handler.go      # 标签处理器
│   ├── config/                 # 配置管理
│   │   └── config.go
│   ├── model/                  # 数据模型
│   │   └── task.go
│   ├── repository/             # 数据访问层
│   │   ├── task_repository.go
│   │   └── tag_repository.go
│   └── service/                # 业务逻辑层
│       ├── task_service.go
│       └── tag_service.go
├── go.mod                      # Go 依赖
└── Dockerfile                  # Docker 配置
```

## 🎯 API 端点

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 健康检查 |
| POST | `/api/v1/tasks` | 创建任务 |
| GET | `/api/v1/tasks` | 获取任务列表 |
| GET | `/api/v1/tasks/:id` | 获取任务详情 |
| PUT | `/api/v1/tasks/:id` | 更新任务 |
| DELETE | `/api/v1/tasks/:id` | 删除任务 |
| GET | `/api/v1/stats` | 获取统计数据 |
| POST | `/api/v1/tags` | 创建标签 |
| GET | `/api/v1/tags` | 获取标签列表 |
| DELETE | `/api/v1/tags/:id` | 删除标签 |

## 📊 数据模型

### Task (任务)
```go
{
  "id": 1,
  "title": "任务标题",
  "description": "任务描述",
  "category": "work",        // work, study, exercise
  "status": "todo",          // todo, in_progress, done
  "priority": "medium",      // low, medium, high
  "due_date": "2026-01-25T10:00:00Z",
  "created_at": "2026-01-20T10:00:00Z",
  "updated_at": "2026-01-20T10:00:00Z"
}
```

## 💡 提示

- 数据库文件会自动创建: `backend/tips_jira.db` (SQLite)
- Go 依赖使用国内镜像: `https://goproxy.cn`
- CORS 已配置,支持前端跨域请求
- 启动时会自动迁移数据库表结构

## ⚙️ 环境变量

可选环境变量:
```bash
SERVER_ADDR=:8080        # 服务器地址
DB_HOST=localhost        # 数据库主机
DB_PORT=5432            # 数据库端口
DB_USER=postgres        # 数据库用户
DB_PASSWORD=postgres    # 数据库密码
DB_NAME=tips_jira       # 数据库名称
```

## 🐳 Docker 部署

```bash
# 构建并启动
docker-compose up -d

# 查看日志
docker-compose logs -f backend

# 停止
docker-compose down
```

## 🔧 开发建议

1. **修改代码后**: 重启服务即可,会自动重新编译
2. **添加新模型**: 在 `internal/model/` 添加,自动迁移
3. **添加新 API**: 在 `internal/api/` 添加 handler,在 `routes.go` 注册
4. **添加业务逻辑**: 在 `internal/service/` 添加

## 📚 相关资源

- Go 官方文档: https://go.dev/doc/
- Gin 框架: https://gin-gonic.com/docs/
- GORM ORM: https://gorm.io/docs/

---

现在就可以启动后端了! 🎉
