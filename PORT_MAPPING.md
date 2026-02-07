# 端口映射配置指南

## 默认端口配置

### 开发环境端口

| 服务 | 容器内部端口 | 主机端口 | 说明 |
|------|------------|---------|------|
| 前端 (Vite) | 5173 | 5173 | 开发服务器 |
| 后端 | 8080 | 8080 | API 服务器 |
| MySQL | 3306 | 53306 | 数据库 |
| PostgreSQL | 5432 | 5432 | 数据库（备用） |

### 生产环境端口

| 服务 | 容器内部端口 | 主机端口 | 说明 |
|------|------------|---------|------|
| 前端 (Nginx) | 80 | 80 | HTTP 服务 |
| 后端 | 8080 | 8080 | API 服务器 |
| MySQL | 3306 | 3306 | 数据库 |

## 端口映射配置

### 方法一：通过 docker-compose.yml 配置

编辑 `docker-compose.prod.yml`：

```yaml
services:
  backend:
    ports:
      - "${BACKEND_PORT:-8080}:8080"  # 主机端口:容器端口

  frontend:
    ports:
      - "${FRONTEND_PORT:-80}:80"  # 主机端口:容器端口

  mysql:
    ports:
      - "${DB_PORT:-3306}:3306"  # 主机端口:容器端口
```

### 方法二：通过 .env 文件配置

编辑 `.env` 文件：

```env
# 端口配置
BACKEND_PORT=8080        # 后端服务端口
FRONTEND_PORT=80         # 前端服务端口
DB_PORT=3306             # 数据库端口（如需外部访问）
```

### 方法三：直接运行 Docker 容器

#### 后端服务

```bash
docker run -d \
  --name tips-jira-backend \
  -p 8080:8080 \
  -e DB_HOST=mysql_host \
  -e DB_PORT=3306 \
  -e DB_USER=root \
  -e DB_PASSWORD=password \
  -e DB_NAME=tips_jira \
  tips-jira-backend:latest
```

#### 前端服务

```bash
docker run -d \
  --name tips-jira-frontend \
  -p 80:80 \
  tips-jira-frontend:latest
```

#### MySQL 数据库

```bash
docker run -d \
  --name tips-jira-db \
  -p 3306:3306 \
  -e MYSQL_ROOT_PASSWORD=password \
  -e MYSQL_DATABASE=tips_jira \
  mysql:8.0
```

## 常见端口配置场景

### 场景 1：开发环境端口

```env
# .env
BACKEND_PORT=8080
FRONTEND_PORT=5173
DB_PORT=53306
```

访问地址：
- 前端: http://localhost:5173
- 后端: http://localhost:8080
- 数据库: localhost:53306

### 场景 2：生产环境标准端口

```env
# .env
BACKEND_PORT=8080
FRONTEND_PORT=80
DB_PORT=3306
```

访问地址：
- 前端: http://localhost
- 后端: http://localhost:8080
- 数据库: localhost:3306

### 场景 3：非标准端口（避免端口冲突）

```env
# .env
BACKEND_PORT=8081
FRONTEND_PORT=8080
DB_PORT=13306
```

访问地址：
- 前端: http://localhost:8080
- 后端: http://localhost:8081
- 数据库: localhost:13306

### 场景 4：同一服务器多实例部署

```yaml
# 实例 1
services:
  backend:
    ports:
      - "8080:8080"
  frontend:
    ports:
      - "80:80"

# 实例 2（需要修改 docker-compose.yml 的容器名称）
services:
  backend:
    container_name: tips-jira-backend-2
    ports:
      - "8081:8080"
  frontend:
    container_name: tips-jira-frontend-2
    ports:
      - "81:80"
```

## Nginx 反向代理配置

如果使用 80/443 端口部署多个服务，可以配置 Nginx 反向代理：

```nginx
server {
    listen 80;
    server_name your-domain.com;

    # 前端应用
    location / {
        proxy_pass http://localhost:80;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # 后端 API
    location /api {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## 端口冲突排查

### 检查端口占用

```bash
# Linux/Mac
lsof -i :8080
netstat -tulpn | grep 8080

# Windows
netstat -ano | findstr :8080
```

### 查找可用端口

```bash
# 查找未被占用的端口
netstat -tuln | awk '{print $4}' | grep -E ':[0-9]+$' | sort -u

# 或者使用 ss 命令
ss -tuln | awk '{print $4}' | grep -E ':[0-9]+$' | sort -u
```

### 解决端口冲突

如果端口被占用，可以选择以下方法之一：

1. **修改端口配置**
   ```env
   # 修改 .env 文件
   BACKEND_PORT=8081
   ```

2. **停止占用端口的进程**
   ```bash
   # 查找进程
   lsof -i :8080

   # 停止进程
   kill -9 <PID>
   ```

3. **使用不同的主机IP**
   ```bash
   # 只监听特定 IP
   docker run -p 127.0.0.1:8080:8080 ...
   ```

## 防火墙配置

### Ubuntu/Debian (UFW)

```bash
# 允许 HTTP
sudo ufw allow 80/tcp

# 允许后端 API（如果需要外部访问）
sudo ufw allow 8080/tcp

# 允许数据库（仅内网访问）
sudo ufw allow from 192.168.1.0/24 to any port 3306
```

### CentOS/RHEL (firewalld)

```bash
# 允许 HTTP
sudo firewall-cmd --permanent --add-port=80/tcp
sudo firewall-cmd --reload

# 允许后端 API
sudo firewall-cmd --permanent --add-port=8080/tcp
sudo firewall-cmd --reload
```

### 云服务器安全组

在云服务商控制台（阿里云、腾讯云、AWS等）配置安全组：

| 协议 | 端口范围 | 来源 | 说明 |
|------|---------|------|------|
| TCP | 80 | 0.0.0.0/0 | HTTP（生产环境） |
| TCP | 443 | 0.0.0.0/0 | HTTPS（生产环境） |
| TCP | 8080 | 0.0.0.0/0 | 后端 API（可选） |
| TCP | 3306 | 内网IP | 数据库（仅内网） |

## Docker 网络模式

### bridge 模式（默认）

```yaml
services:
  backend:
    network_mode: bridge
    ports:
      - "8080:8080"
```

特点：
- 服务间通过容器名称通信
- 需要端口映射才能从主机访问
- 适合大多数场景

### host 模式

```yaml
services:
  backend:
    network_mode: host
```

特点：
- 直接使用主机网络
- 不需要端口映射
- 性能更好但安全性降低
- 需要注意端口冲突

### 自定义网络

```yaml
networks:
  tips-jira-network:
    driver: bridge

services:
  backend:
    networks:
      - tips-jira-network
    ports:
      - "8080:8080"
```

特点：
- 网络隔离
- 服务间通过 DNS 通信
- 更好的安全性和管理性

## 端口健康检查

在 `docker-compose.yml` 中添加健康检查：

```yaml
services:
  backend:
    healthcheck:
      test: ["CMD", "wget", "--spider", "-q", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s

  mysql:
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
      interval: 10s
      timeout: 5s
      retries: 5
```

## 日志查看

```bash
# 查看服务日志
docker-compose -f docker-compose.prod.yml logs -f backend
docker-compose -f docker-compose.prod.yml logs -f frontend

# 查看端口绑定
docker port tips-jira-backend
docker port tips-jira-frontend

# 查看容器网络配置
docker inspect tips-jira-backend | grep -A 20 "Ports"
```

## 生产环境建议

1. **使用标准端口**：前端使用 80/443，后端使用 8080
2. **配置 HTTPS**：使用 Let's Encrypt 配置 SSL 证书
3. **限制数据库端口**：数据库端口仅对内网开放
4. **使用反向代理**：Nginx 统一处理 80/443 端口
5. **监控端口状态**：配置告警监控端口可用性
