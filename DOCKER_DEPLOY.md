# 快速 Docker 部署指南

## 一分钟快速部署

```bash
# 1. 配置环境变量
cp .env.prod.example .env
# 编辑 .env 文件，修改密码

# 2. 构建并启动
docker-compose -f docker-compose.prod.yml up -d --build

# 3. 访问应用
# 前端: http://localhost
# 后端: http://localhost:8080
```

## 使用部署脚本（推荐）

```bash
# 运行交互式部署脚本
./deploy.sh
```

脚本提供以下功能：
- 构建并启动所有服务
- 启动/停止/重启服务
- 查看服务状态和日志
- 单独重新构建后端或前端
- 清理所有数据

## 环境变量配置

复制 `.env.prod.example` 为 `.env` 并修改：

```env
# 数据库配置（必填）
DB_USER=your_db_user
DB_PASSWORD=your_strong_password
DB_NAME=tips_jira

# JWT 密钥（必填）
JWT_SECRET=your-very-strong-jwt-secret-key

# 前端 API 地址
VITE_API_URL=http://localhost:8080

# 端口配置（可选）
BACKEND_PORT=8080
FRONTEND_PORT=80
```

## 常用命令

```bash
# 查看服务状态
docker-compose -f docker-compose.prod.yml ps

# 查看日志
docker-compose -f docker-compose.prod.yml logs -f

# 停止服务
docker-compose -f docker-compose.prod.yml down

# 重新构建某个服务
docker-compose -f docker-compose.prod.yml build backend
docker-compose -f docker-compose.prod.yml up -d backend

# 查看服务日志
docker logs tips-jira-backend
docker logs tips-jira-frontend
```

## 生产环境部署

### 1. 服务器要求

- Docker 20.10+
- Docker Compose 2.0+
- 至少 2GB 内存
- 至少 10GB 磁盘空间

### 2. 部署步骤

```bash
# 上传代码到服务器
scp -r tips-jira user@server:/path/to/

# 登录服务器
ssh user@server

# 进入项目目录
cd /path/to/tips-jira

# 配置环境变量
cp .env.prod.example .env
vi .env  # 修改配置

# 启动服务
docker-compose -f docker-compose.prod.yml up -d --build
```

### 3. 配置 Nginx 反向代理（可选）

```nginx
server {
    listen 80;
    server_name your-domain.com;

    # 前端
    location / {
        proxy_pass http://localhost:80;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    # 后端 API
    location /api {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### 4. 配置 HTTPS（推荐）

使用 Let's Encrypt 免费证书：

```bash
# 安装 certbot
apt install certbot python3-certbot-nginx

# 获取证书
certbot --nginx -d your-domain.com

# 自动续期
certbot renew --dry-run
```

## 数据备份

```bash
# 备份数据库
docker exec tips-jira-db mysqldump -u root -p tips_jira > backup.sql

# 恢复数据库
docker exec -i tips-jira-db mysql -u root -p tips_jira < backup.sql
```

## 更新部署

```bash
# 拉取最新代码
git pull

# 重新构建并启动
docker-compose -f docker-compose.prod.yml up -d --build
```

## 故障排查

### 服务无法启动

```bash
# 查看服务状态
docker-compose -f docker-compose.prod.yml ps

# 查看服务日志
docker-compose -f docker-compose.prod.yml logs
```

### 数据库连接失败

1. 检查数据库是否健康：
   ```bash
   docker-compose -f docker-compose.prod.yml ps mysql
   ```

2. 检查环境变量配置：
   ```bash
   docker-compose -f docker-compose.prod.yml config
   ```

3. 查看数据库日志：
   ```bash
   docker logs tips-jira-db
   ```

### 端口冲突

修改 `.env` 文件中的端口配置：

```env
BACKEND_PORT=8081
FRONTEND_PORT=8080
```

## 详细文档

更多详细信息请参考 [DEPLOY.md](./DEPLOY.md)
