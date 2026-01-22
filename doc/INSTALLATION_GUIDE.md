# 安装指南

## 问题总结

1. **Go 依赖下载慢** → ✅ 已解决 (使用国内镜像)
2. **npm 依赖下载慢** → ✅ 已解决 (使用淘宝镜像)
3. **Node.js 版本过旧** → ⚠️ 需要升级

## 当前状态

- ✅ 后端: 完全可用,依赖已下载,编译成功
- ⚠️ 前端: 需要升级 Node.js 到 v18+

## 立即启动后端

```bash
cd /home/jokeyang/project/2026/tips-jira
./start-backend.sh
```

后端会在 http://localhost:8080 运行

## 升级 Node.js (推荐使用 nvm)

### 安装 nvm
```bash
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.39.7/install.sh | bash

# 重新加载配置
source ~/.bashrc
```

### 安装 Node.js 18
```bash
nvm install 18
nvm use 18
nvm alias default 18

# 验证
node --version  # 应该显示 v18.x.x
```

### 安装前端依赖并启动
```bash
cd /home/jokeyang/project/2026/tips-jira/frontend
npm install
npm run dev
```

前端会在 http://localhost:5173 运行

## 或者使用 Docker (最简单)

如果你有 Docker,可以直接运行:

```bash
cd /home/jokeyang/project/2026/tips-jira
docker-compose up -d
```

这会自动配置好前后端和数据库。

## 快速测试后端 API

```bash
# 健康检查
curl http://localhost:8080/health

# 创建任务
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"测试任务","category":"work","priority":"medium","status":"todo"}'

# 获取任务列表
curl http://localhost:8080/api/v1/tasks
```

## 配置说明

### 已配置的镜像
- Go: https://goproxy.cn (国内镜像)
- npm: https://registry.npmmirror.com (淘宝镜像)

### 项目配置文件
- `frontend/.npmrc`: npm 镜像配置
- `start-backend.sh`: 包含 GOPROXY 配置
- `start-frontend.sh`: 包含 npm 镜像配置

## 下一步

1. **现在**: 启动后端测试 API
2. **然后**: 升级 Node.js 到 v18
3. **最后**: 启动前端查看完整应用

需要帮助? 查看 `NODE_UPGRADE.md` 了解详细升级步骤!
