# Docker 部署指南

## 快速部署

### 1. 准备环境变量文件

复制环境变量示例文件并修改配置：

```bash
cp .env.prod.example .env
```

编辑 `.env` 文件，修改以下关键配置：

```env
# 数据库密码（请使用强密码）
DB_PASSWORD=your_strong_password_here

# JWT 密钥（请使用强密码）
JWT_SECRET=your-very-strong-jwt-secret-key-change-in-production
```

### 2. 构建并启动所有服务

```bash
docker-compose -f docker-compose.prod.yml up -d --build
```

### 3. 查看服务状态

```bash
docker-compose -f docker-compose.prod.yml ps
```

### 4. 查看日志

```bash
# 查看所有服务日志
docker-compose -f docker-compose.prod.yml logs -f

# 查看特定服务日志
docker-compose -f docker-compose.prod.yml logs -f backend
docker-compose -f docker-compose.prod.yml logs -f frontend
docker-compose -f docker-compose.prod.yml logs -f mysql
```

### 5. 停止服务

```bash
docker-compose -f docker-compose.prod.yml down
```

### 6. 重新构建某个服务

```bash
# 重新构建后端
docker-compose -f docker-compose.prod.yml build backend
docker-compose -f docker-compose.prod.yml up -d backend

# 重新构建前端
docker-compose -f docker-compose.prod.yml build frontend
docker-compose -f docker-compose.prod.yml up -d frontend
```

## 单独构建镜像

### 构建后端镜像

```bash
cd backend
docker build -f Dockerfile.prod -t tips-jira-backend:latest .
```

### 构建前端镜像

```bash
cd frontend
docker build -f Dockerfile.prod -t tips-jira-frontend:latest .
```

## 服务器部署

### 方法一：使用 docker-compose（推荐）

1. 将项目上传到服务器
2. 修改 `.env` 文件中的配置
3. 运行：
   ```bash
   docker-compose -f docker-compose.prod.yml up -d --build
   ```

### 方法二：单独部署每个服务

#### 1. 部署 MySQL

```bash
docker run -d \
  --name tips-jira-db \
  -e MYSQL_ROOT_PASSWORD=your_password \
  -e MYSQL_DATABASE=tips_jira \
  -e MYSQL_USER=your_user \
  -e MYSQL_PASSWORD=your_password \
  -p 3306:3306 \
  -v mysql_data:/var/lib/mysql \
  mysql:8.0
```

#### 2. 部署后端

```bash
docker run -d \
  --name tips-jira-backend \
  -e DB_HOST=mysql_host_ip \
  -e DB_PORT=3306 \
  -e DB_USER=your_user \
  -e DB_PASSWORD=your_password \
  -e DB_NAME=tips_jira \
  -e JWT_SECRET=your_jwt_secret \
  -p 8080:8080 \
  tips-jira-backend:latest
```

#### 3. 部署前端

```bash
docker run -d \
  --name tips-jira-frontend \
  -p 80:80 \
  tips-jira-frontend:latest
```

## 环境变量说明

| 变量名 | 说明 | 默认值 | 必填 |
|--------|------|--------|------|
| SERVER_ADDR | 后端监听地址 | :8080 | 否 |
| DB_HOST | 数据库主机地址 | mysql | 是 |
| DB_PORT | 数据库端口 | 3306 | 是 |
| DB_USER | 数据库用户名 | - | 是 |
| DB_PASSWORD | 数据库密码 | - | 是 |
| DB_NAME | 数据库名称 | tips_jira | 是 |
| JWT_SECRET | JWT 密钥 | - | 是 |
| VITE_API_URL | 前端 API 地址 | http://localhost:8080 | 是 |
| BACKEND_PORT | 后端暴露端口 | 8080 | 否 |
| FRONTEND_PORT | 前端暴露端口 | 80 | 否 |

## 数据持久化

数据库数据存储在 Docker volume 中：

```bash
# 查看所有 volumes
docker volume ls

# 备份 volume
docker run --rm -v mysql_data:/data -v $(pwd):/backup alpine tar czf /backup/mysql_backup.tar.gz /data

# 恢复 volume
docker run --rm -v mysql_data:/data -v $(pwd):/backup alpine tar xzf /backup/mysql_backup.tar.gz -C /
```

## 健康检查

访问以下地址检查服务状态：

- 前端：http://localhost
- 后端健康检查：http://localhost:8080/health
- 后端 API 文档：http://localhost:8080/swagger/index.html（如果启用）

## 故障排查

### 查看容器日志

```bash
docker logs tips-jira-backend
docker logs tips-jira-frontend
docker logs tips-jira-db
```

### 进入容器调试

```bash
# 进入后端容器
docker exec -it tips-jira-backend sh

# 进入前端容器
docker exec -it tips-jira-frontend sh

# 进入数据库容器
docker exec -it tips-jira-db mysql -u root -p
```

### 重启服务

```bash
docker-compose -f docker-compose.prod.yml restart backend
docker-compose -f docker-compose.prod.yml restart frontend
```

## 安全建议

1. **修改默认密码**：生产环境务必修改数据库密码和 JWT 密钥
2. **使用 HTTPS**：建议使用 Nginx 反向代理配置 SSL 证书
3. **限制网络访问**：只暴露必要的端口
4. **定期备份**：定期备份数据库数据
5. **更新镜像**：及时更新基础镜像和依赖包

## 性能优化

1. **数据库优化**：根据实际负载调整 MySQL 配置
2. **前端优化**：启用 CDN 加速静态资源
3. **缓存策略**：配置 Redis 缓存热点数据
4. **负载均衡**：多实例部署使用 Nginx 负载均衡
