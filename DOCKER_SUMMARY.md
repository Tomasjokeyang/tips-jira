# Docker 部署配置总结

## 📦 已创建的文件

### Docker 配置文件
- `backend/Dockerfile.prod` - 后端生产环境 Dockerfile
- `backend/.dockerignore` - 后端构建忽略文件
- `frontend/Dockerfile.prod` - 前端生产环境 Dockerfile
- `frontend/nginx.conf` - Nginx 配置文件
- `frontend/.dockerignore` - 前端构建忽略文件
- `docker-compose.prod.yml` - 生产环境 Docker Compose 配置

### 环境配置
- `.env.prod.example` - 环境变量示例
- `.env` - 实际环境配置（需要自己创建）

### 部署工具
- `deploy.sh` - 简单部署脚本
- `deploy-advanced.sh` - 高级部署脚本（支持端口配置）
- `test-build.sh` - 构建测试脚本

### 文档
- `DEPLOY.md` - 详细部署文档
- `DOCKER_DEPLOY.md` - Docker 部署指南
- `PORT_MAPPING.md` - 端口映射配置指南
- `QUICK_START.md` - 快速开始指南
- `DOCKER_SUMMARY.md` - 本文件

## 🚀 快速开始

### 方法一：使用高级脚本（推荐）

```bash
# 1. 配置环境变量
cp .env.prod.example .env
vi .env  # 修改数据库密码、JWT 密钥、端口

# 2. 运行部署脚本
./deploy-advanced.sh

# 3. 选择操作：
# - 1) 配置端口
# - 2) 构建并启动所有服务
```

### 方法二：使用 Docker Compose

```bash
# 1. 配置环境变量
cp .env.prod.example .env
vi .env

# 2. 构建并启动
docker-compose -f docker-compose.prod.yml up -d --build

# 3. 查看状态
docker-compose -f docker-compose.prod.yml ps
```

## 🔑 关键配置

### .env 文件必须配置项

```env
# 数据库配置（必填）
DB_USER=your_db_user
DB_PASSWORD=your_strong_password_here
DB_NAME=tips_jira

# JWT 密钥（必填）
JWT_SECRET=your-very-strong-jwt-secret-key-change-in-production

# 前端 API 地址
VITE_API_URL=http://localhost:8080
```

### 端口配置（可选）

```env
# 端口配置
BACKEND_PORT=8080    # 后端服务端口
FRONTEND_PORT=80     # 前端 HTTP 端口
DB_PORT=3306         # 数据库端口（仅内网访问）
```

## 📁 项目结构

```
tips-jira/
├── backend/
│   ├── Dockerfile.prod          # 后端生产 Dockerfile
│   ├── .dockerignore          # 后端构建忽略
│   └── ...
├── frontend/
│   ├── Dockerfile.prod          # 前端生产 Dockerfile
│   ├── nginx.conf             # Nginx 配置
│   └── .dockerignore          # 前端构建忽略
├── docker-compose.prod.yml     # 生产环境编排
├── .env.prod.example          # 环境变量示例
├── deploy.sh                 # 简单部署脚本
├── deploy-advanced.sh        # 高级部署脚本
└── 文档/
    ├── DEPLOY.md
    ├── DOCKER_DEPLOY.md
    ├── PORT_MAPPING.md
    ├── QUICK_START.md
    └── DOCKER_SUMMARY.md
```

## 🎯 主要特性

### Docker 特性
- ✅ 多阶段构建，减小镜像体积
- ✅ Nginx 静态文件服务
- ✅ 环境变量灵活配置
- ✅ 数据持久化（Volume）
- ✅ 健康检查自动重启
- ✅ 服务间网络隔离
- ✅ 端口映射可配置

### 部署脚本特性
- ✅ 交互式操作界面
- ✅ 端口冲突检测
- ✅ 一键部署/重启/停止
- ✅ 日志实时查看
- ✅ 容器调试入口
- ✅ 数据清理功能

## 📊 端口映射

### 默认端口

| 服务 | 容器端口 | 主机端口 | 说明 |
|------|----------|---------|------|
| 前端 | 80 | 80 | HTTP |
| 后端 | 8080 | 8080 | API |
| 数据库 | 3306 | 3306 | MySQL |

### 访问地址

- **前端**: http://localhost:80
- **后端**: http://localhost:8080
- **健康检查**: http://localhost:8080/health

## 🔧 部署流程

### 本地开发

```bash
# 使用 docker-compose.yml（开发环境）
docker-compose up -d
```

### 生产部署

```bash
# 使用 docker-compose.prod.yml（生产环境）
docker-compose -f docker-compose.prod.yml up -d --build
```

### 服务器部署

```bash
# 1. 打包
tar czf tips-jira.tar.gz tips-jira/

# 2. 上传
scp tips-jira.tar.gz user@server:/path/

# 3. 解压并部署
ssh user@server
cd /path/
tar xzf tips-jira.tar.gz
cd tips-jira
cp .env.prod.example .env
vi .env  # 修改配置
./deploy-advanced.sh
```

## 📝 常用命令

### 服务管理

```bash
# 启动服务
docker-compose -f docker-compose.prod.yml up -d

# 停止服务
docker-compose -f docker-compose.prod.yml down

# 重启服务
docker-compose -f docker-compose.prod.yml restart

# 重新构建
docker-compose -f docker-compose.prod.yml up -d --build

# 查看状态
docker-compose -f docker-compose.prod.yml ps
```

### 日志查看

```bash
# 查看所有日志
docker-compose -f docker-compose.prod.yml logs -f

# 查看特定服务日志
docker logs tips-jira-backend
docker logs tips-jira-frontend
docker logs tips-jira-db
```

### 容器操作

```bash
# 进入后端容器
docker exec -it tips-jira-backend sh

# 进入前端容器
docker exec -it tips-jira-frontend sh

# 进入数据库容器
docker exec -it tips-jira-db mysql -u root -p
```

## 🐛 故障排查

### 端口冲突

```bash
# 检查端口占用
lsof -i :8080
lsof -i :80

# 解决方案：
# 1. 修改 .env 中的端口配置
# 2. 或停止占用进程
```

### 服务无法启动

```bash
# 查看日志
docker-compose -f docker-compose.prod.yml logs

# 检查配置
docker-compose -f docker-compose.prod.yml config
```

### 数据库连接失败

```bash
# 检查数据库健康
docker logs tips-jira-db

# 检查网络连接
docker exec -it tips-jira-backend ping mysql
```

## 📚 文档索引

- 🚀 **快速开始**: [QUICK_START.md](./QUICK_START.md)
- 📖 **详细部署**: [DEPLOY.md](./DEPLOY.md)
- 🔧 **端口配置**: [PORT_MAPPING.md](./PORT_MAPPING.md)
- 🐳 **Docker 指南**: [DOCKER_DEPLOY.md](./DOCKER_DEPLOY.md)

## ✅ 检查清单

部署前确认：
- [ ] 已修改数据库密码
- [ ] 已修改 JWT 密钥
- [ ] 已配置端口（如需要）
- [ ] 已配置防火墙规则
- [ ] 已配置域名（如需要）
- [ ] 已准备 SSL 证书（如需要）

部署后验证：
- [ ] 前端可访问
- [ ] 后端 API 可访问
- [ ] 数据库连接正常
- [ ] 日志无错误
- [ ] 健康检查通过

## 🎉 完成

现在你可以：

1. ✅ 将项目打包上传到服务器
2. ✅ 配置环境变量（端口、密码等）
3. ✅ 运行 `./deploy-advanced.sh` 一键部署
4. ✅ 通过浏览器访问应用

所有配置都已完成，开始部署吧！🚀
