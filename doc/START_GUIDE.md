# 完整启动指南

## 📁 项目文件状态

### ✅ 后端 (完整)
```
backend/
├── cmd/server/main.go          ✅
├── internal/
│   ├── api/                    ✅ (3 个文件)
│   ├── config/                 ✅
│   ├── model/                  ✅
│   ├── repository/             ✅ (2 个文件)
│   └── service/                ✅ (2 个文件)
├── go.mod                      ✅
├── go.sum                      ✅
└── Dockerfile                  ✅
```

### ✅ 前端 (完整)
```
frontend/
├── src/
│   ├── api/                    ✅ (axios.ts, task.ts)
│   ├── components/             ✅ (Layout.tsx)
│   ├── pages/                  ✅ (3 个页面)
│   ├── store/                  ✅ (taskStore.ts)
│   ├── types/                  ✅ (task.ts)
│   ├── App.tsx                 ✅
│   ├── main.tsx                ✅
│   └── index.css               ✅
├── package.json                ✅
├── vite.config.ts              ✅
├── tsconfig.json               ✅
├── index.html                  ✅
└── .npmrc                      ✅ (国内镜像)
```

### ✅ 启动脚本
- ✅ `start-backend.sh` - 后端启动脚本
- ✅ `start-frontend.sh` - 前端启动脚本

## 🚀 启动步骤

### 1️⃣ 启动后端 (立即可用)

**终端 1:**
```bash
cd /home/jokeyang/project/2026/tips-jira
./start-backend.sh
```

**预期输出:**
```
🚀 启动 Tips-Jira 后端服务...
📦 下载 Go 依赖...
✨ 启动后端服务 (端口: 8080)...
[GIN-debug] Listening and serving HTTP on :8080
```

**测试后端:**
```bash
# 新开终端
curl http://localhost:8080/health
# 预期: {"status":"ok"}
```

### 2️⃣ 启动前端 (需要 Node.js 18+)

**检查 Node.js 版本:**
```bash
node --version
```

- ✅ 如果是 **v18.x 或更高**: 直接启动
- ⚠️ 如果是 **v12.x 或更低**: 需要升级

**启动前端 (终端 2):**
```bash
cd /home/jokeyang/project/2026/tips-jira
./start-frontend.sh
```

**预期输出:**
```
🚀 启动 Tips-Jira 前端服务...
⚙️  配置 npm 镜像...
✨ 启动前端服务 (端口: 5173)...

  VITE v5.x.x  ready in xxx ms

  ➜  Local:   http://localhost:5173/
  ➜  Network: http://192.168.x.x:5173/
```

**访问应用:**
打开浏览器访问 http://localhost:5173

## ⚠️ 如果 Node.js 版本过旧

### 快速升级 (使用 nvm - 推荐)

```bash
# 1. 安装 nvm
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.39.7/install.sh | bash

# 2. 重新加载 shell
source ~/.bashrc

# 3. 安装 Node.js 18
nvm install 18
nvm use 18
nvm alias default 18

# 4. 验证
node --version  # 应该显示 v18.x.x

# 5. 启动前端
cd /home/jokeyang/project/2026/tips-jira
./start-frontend.sh
```

## 🧪 测试完整功能

### 后端 API 测试

```bash
# 1. 健康检查
curl http://localhost:8080/health

# 2. 创建任务
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "第一个任务",
    "description": "测试任务描述",
    "category": "work",
    "priority": "high",
    "status": "todo"
  }'

# 3. 获取任务列表
curl http://localhost:8080/api/v1/tasks

# 4. 获取统计数据
curl http://localhost:8080/api/v1/stats
```

### 前端功能测试

访问 http://localhost:5173 后:

1. **任务列表页** (`/tasks`)
   - ✅ 点击"新建任务"按钮
   - ✅ 填写任务信息并提交
   - ✅ 查看任务列表
   - ✅ 尝试删除任务

2. **看板视图页** (`/board`)
   - ✅ 查看待办/进行中/已完成三栏
   - ✅ 查看任务卡片

3. **数据统计页** (`/statistics`)
   - ✅ 查看总任务数、已完成、待完成
   - ✅ 查看完成率

## 🐳 使用 Docker (可选)

如果不想安装 Node.js,可以使用 Docker:

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

## 📊 端口占用说明

| 服务 | 端口 | 说明 |
|------|------|------|
| 后端 API | 8080 | Go + Gin |
| 前端开发服务器 | 5173 | Vite + React |
| PostgreSQL (Docker) | 5432 | 可选,默认用 SQLite |

## 🔧 常见问题

### 1. 后端启动失败?
```bash
# 检查端口是否被占用
lsof -i :8080

# 杀死占用进程
kill -9 <PID>
```

### 2. 前端启动失败?
```bash
# 删除依赖重新安装
cd frontend
rm -rf node_modules package-lock.json
npm install
```

### 3. API 请求失败?
- 确保后端已启动在 8080 端口
- 检查浏览器控制台的网络请求
- Vite 配置了代理: `/api` → `http://localhost:8080`

### 4. npm 安装慢?
- 已配置淘宝镜像 (`.npmrc`)
- 如果还是慢,手动设置: `npm config set registry https://registry.npmmirror.com`

### 5. Go 依赖下载慢?
- 启动脚本已配置国内代理 (`GOPROXY=https://goproxy.cn`)
- 手动设置: `export GOPROXY=https://goproxy.cn,direct`

## 📚 相关文档

- `QUICKSTART.md` - 后端快速启动
- `RECOVERY_COMPLETE.md` - 后端恢复报告
- `README` - 项目完整文档

## 🎯 开发建议

### 后端开发
```bash
# 修改代码后,Ctrl+C 停止服务,重新启动
./start-backend.sh

# 或直接运行
cd backend
go run cmd/server/main.go
```

### 前端开发
```bash
# Vite 支持热更新,修改代码自动刷新
# 只需保持 ./start-frontend.sh 运行即可
```

## 🎉 总结

### 立即可用
- ✅ 后端完全可用 (Go 1.21)
- ✅ 启动脚本已配置国内镜像
- ✅ 所有代码文件完整

### 需要准备
- ⚠️ 前端需要 Node.js 18+ (如果版本过旧需升级)
- ✅ 代码和配置已完整,升级后立即可用

---

**现在开始**: 
1. `./start-backend.sh` - 启动后端
2. 升级 Node.js (如需要)
3. `./start-frontend.sh` - 启动前端
4. 访问 http://localhost:5173 开始使用! 🎉
