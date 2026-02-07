# 快速开始指南

## 最快 3 步部署

### 1️⃣ 配置环境变量

```bash
cp .env.prod.example .env
vi .env  # 修改密码和端口
```

### 2️⃣ 构建并启动

```bash
# 使用高级部署脚本（推荐，支持端口配置）
./deploy-advanced.sh

# 或使用简单脚本
./deploy.sh

# 或直接使用 docker-compose
docker-compose -f docker-compose.prod.yml up -d --build
```

### 3️⃣ 访问应用

- **前端**: http://localhost:80
- **后端**: http://localhost:8080
- **健康检查**: http://localhost:8080/health

---

## 端口配置速查

### .env 文件配置

```env
# 端口配置（按需修改）
BACKEND_PORT=8080    # 后端 API 端口
FRONTEND_PORT=80     # 前端 HTTP 端口
DB_PORT=3306         # 数据库端口（仅内网访问）

# 数据库配置（必填）
DB_USER=your_db_user
DB_PASSWORD=your_strong_password
DB_NAME=tips_jira

# JWT 密钥（必填）
JWT_SECRET=your-very-strong-jwt-secret-key
```

### 常用端口方案

| 场景 | 前端端口 | 后端端口 | 数据库端口 |
|------|---------|---------|-----------|
| **标准生产** | 80 | 8080 | 3306 |
| **开发环境** | 5173 | 8080 | 53306 |
| **避免冲突** | 8080 | 8081 | 13306 |
| **HTTPS+API** | 443 | 8080 | - |

### 修改端口

```bash
# 方法 1：使用高级脚本
./deploy-advanced.sh
# 选择 1) 配置端口

# 方法 2：编辑 .env 文件
vi .env
# 修改 BACKEND_PORT 和 FRONTEND_PORT

# 方法 3：命令行参数
BACKEND_PORT=9000 FRONTEND_PORT=8000 docker-compose -f docker-compose.prod.yml up -d
```

---

## 常见问题速查

### 端口被占用？

```bash
# 检查端口占用
lsof -i :8080
lsof -i :80

# 解决方案：
# 1. 修改端口配置
vi .env

# 2. 停止占用进程
kill -9 <PID>
```

### 无法访问服务？

```bash
# 1. 检查服务状态
docker-compose -f docker-compose.prod.yml ps

# 2. 查看日志
docker-compose -f docker-compose.prod.yml logs -f

# 3. 检查防火墙
sudo ufw status
sudo ufw allow 80/tcp
```

### 数据库连接失败？

```bash
# 检查数据库健康状态
docker logs tips-jira-db

# 进入数据库容器
docker exec -it tips-jira-db mysql -u root -p

# 检查网络连接
docker exec -it tips-jira-backend ping mysql
```

---

## 命令速查表

| 操作 | 命令 |
|------|------|
| **启动服务** | `docker-compose -f docker-compose.prod.yml up -d` |
| **停止服务** | `docker-compose -f docker-compose.prod.yml down` |
| **查看状态** | `docker-compose -f docker-compose.prod.yml ps` |
| **查看日志** | `docker-compose -f docker-compose.prod.yml logs -f` |
| **重启服务** | `docker-compose -f docker-compose.prod.yml restart` |
| **重新构建** | `docker-compose -f docker-compose.prod.yml up -d --build` |
| **只重建后端** | `docker-compose -f docker-compose.prod.yml build backend && docker-compose -f docker-compose.prod.yml up -d backend` |
| **只重建前端** | `docker-compose -f docker-compose.prod.yml build frontend && docker-compose -f docker-compose.prod.yml up -d frontend` |
| **进入后端** | `docker exec -it tips-jira-backend sh` |
| **进入前端** | `docker exec -it tips-jira-frontend sh` |
| **进入数据库** | `docker exec -it tips-jira-db mysql -u root -p` |
| **查看端口** | `docker port tips-jira-backend` |
| **清理数据** | `docker-compose -f docker-compose.prod.yml down -v` |

---

## 部署到服务器

### 快速部署

```bash
# 1. 打包项目
tar czf tips-jira.tar.gz tips-jira/

# 2. 上传到服务器
scp tips-jira.tar.gz user@server:/path/

# 3. 在服务器上解压
ssh user@server
cd /path/
tar xzf tips-jira.tar.gz
cd tips-jira

# 4. 配置并启动
cp .env.prod.example .env
vi .env  # 修改服务器配置
./deploy-advanced.sh  # 运行部署脚本
```

### 服务器防火墙配置

```bash
# 开放必要端口
sudo ufw allow 80/tcp   # HTTP
sudo ufw allow 443/tcp  # HTTPS
sudo ufw allow 8080/tcp # 后端 API（可选）
sudo ufw enable
```

---

## 监控和运维

### 查看资源使用

```bash
# 查看容器资源
docker stats

# 查看磁盘使用
docker system df

# 清理未使用的资源
docker system prune -a
```

### 备份数据

```bash
# 备份数据库
docker exec tips-jira-db mysqldump -u root -p tips_jira > backup_$(date +%Y%m%d).sql

# 备份 volume
docker run --rm -v tips-jira_mysql_data:/data -v $(pwd):/backup alpine tar czf /backup/mysql_backup.tar.gz /data
```

### 查看日志

```bash
# 实时日志
docker-compose -f docker-compose.prod.yml logs -f

# 最近 100 行
docker-compose -f docker-compose.prod.yml logs --tail=100

# 指定时间
docker-compose -f docker-compose.prod.yml logs --since 2024-01-01T00:00:00
```

---

## 更多文档

- 📖 [详细部署指南](./DEPLOY.md)
- 📖 [端口映射配置](./PORT_MAPPING.md)
- 📖 [Docker 部署指南](./DOCKER_DEPLOY.md)

---

## 技术支持

遇到问题？

1. 查看日志：`docker-compose -f docker-compose.prod.yml logs -f`
2. 检查配置：`docker-compose -f docker-compose.prod.yml config`
3. 查看端口：`./deploy-advanced.sh` → 选择 8) 检查端口占用
