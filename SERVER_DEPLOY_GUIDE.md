# Tips-Jira 服务器 Docker 部署完整指南

## 📋 部署概述

本指南介绍如何将 Tips-Jira 项目部署到服务器，使用 Docker 容器运行，连接远程 MySQL 数据库。

**部署架构：**
- 前端容器：Nginx + React (端口 80)
- 后端容器：Go API (端口 8080)
- 数据库：远程 MySQL (端口 3306)

---

## 🎯 完整部署步骤

### 阶段一：本地构建镜像（在开发机执行）

#### 1. 准备环境变量

```bash
cd tips-jira

# 复制服务器环境变量模板
cp .env.server.example .env

# 编辑配置
vi .env
```

**重要配置项：**

```env
# 远程 MySQL 配置
DB_HOST=your-mysql-server-ip    # MySQL 服务器 IP
DB_PORT=3306                    # 端口
DB_USER=your_db_user            # 用户名
DB_PASSWORD=your_strong_password # 密码（必改！）
DB_NAME=tips_jira               # 数据库名

# JWT 密钥（必改！）
JWT_SECRET=随机32位以上字符串

# 前端 API 地址（部署后访问用的地址）
VITE_API_URL=http://YOUR_SERVER_IP:8080

# 端口映射
BACKEND_PORT=8080   # 宿主机端口
FRONTEND_PORT=80    # 宿主机端口
```

#### 2. 运行镜像构建脚本

```bash
# 赋予执行权限
chmod +x build-images.sh

# 运行构建脚本
./build-images.sh
```

#### 3. 选择完整流程

在脚本菜单中选择：
```
8) 完整流程（构建+导出）
```

脚本将自动：
- 检查配置
- 构建后端镜像
- 构建前端镜像
- 导出镜像为 tar 文件

#### 4. 验证生成的文件

```bash
ls -lh *.tar
```

应该看到：
- `tips-jira-backend.tar` (约 20-50MB)
- `tips-jira-frontend.tar` (约 10-30MB)

---

### 阶段二：上传文件到服务器

#### 1. 上传镜像文件

```bash
# 上传镜像文件
scp tips-jira-backend.tar tips-jira-frontend.tar user@your-server:/home/user/

# 上传配置文件
scp .env user@your-server:/home/user/

# 上传服务器部署脚本
scp deploy-server.sh user@your-server:/home/user/
```

#### 2. SSH 登录服务器

```bash
ssh user@your-server
cd /home/user
```

---

### 阶段三：服务器端部署

#### 1. 检查服务器环境

```bash
# 检查 Docker 是否安装
docker --version

# 如果未安装，执行：
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker $USER
# 重新登录生效
```

#### 2. 配置远程 MySQL 访问

**重要：** 必须在 MySQL 服务器上配置允许远程访问。

##### 2.1 在 MySQL 服务器上创建用户

```sql
-- 登录 MySQL
mysql -u root -p

-- 创建数据库
CREATE DATABASE tips_jira CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 创建用户（将 IP 替换为你的应用服务器 IP）
CREATE USER 'tips_jira_user'@'%' IDENTIFIED BY 'your_strong_password';

-- 或指定特定 IP（更安全）
CREATE USER 'tips_jira_user'@'123.45.67.89' IDENTIFIED BY 'your_strong_password';

-- 授权
GRANT ALL PRIVILEGES ON tips_jira.* TO 'tips_jira_user'@'%';
FLUSH PRIVILEGES;
```

##### 2.2 配置 MySQL 允许远程连接

编辑 MySQL 配置文件（路径可能不同）：
```bash
sudo vi /etc/mysql/mysql.conf.d/mysqld.cnf
```

修改：
```ini
[mysqld]
bind-address = 0.0.0.0
```

重启 MySQL：
```bash
sudo systemctl restart mysql
```

##### 2.3 配置防火墙

**Ubuntu UFW:**
```bash
# 允许应用服务器 IP 访问
sudo ufw allow from YOUR_APP_SERVER_IP to any port 3306

# 或允许所有 IP（不推荐）
sudo ufw allow 3306/tcp
```

**CentOS firewalld:**
```bash
sudo firewall-cmd --permanent --add-rich-rule='rule family="ipv4" source address="YOUR_APP_SERVER_IP/32" port port="3306" protocol="tcp" accept'
sudo firewall-cmd --reload
```

##### 2.4 在应用服务器上测试连接

```bash
# 测试连接 MySQL
mysql -h YOUR_MYSQL_SERVER_IP -P 3306 -u tips_jira_user -p
# 输入密码后应该能登录
```

#### 3. 在服务器上部署

##### 3.1 编辑配置文件

```bash
# 编辑 .env 文件，确保配置正确
vi .env
```

确认以下配置：
```env
DB_HOST=YOUR_MYSQL_SERVER_IP
DB_PASSWORD=your_actual_password
JWT_SECRET=your_actual_secret
VITE_API_URL=http://YOUR_APP_SERVER_IP:8080
```

##### 3.2 赋予脚本执行权限

```bash
chmod +x deploy-server.sh
```

##### 3.3 运行部署脚本

```bash
./deploy-server.sh
```

##### 3.4 选择一键部署

在菜单中选择：
```
6) 启动所有服务（推荐）
```

脚本将自动：
- 检查 Docker 环境
- 检查配置文件
- 导入镜像
- 停止旧容器
- 启动后端容器
- 启动前端容器

#### 4. 验证部署

```bash
# 查看容器状态
docker ps

# 应该看到两个容器：
# tips-jira-backend
# tips-jira-frontend

# 查看后端日志（检查数据库连接）
docker logs -f tips-jira-backend

# 查看前端日志
docker logs -f tips-jira-frontend

# 测试健康检查
curl http://localhost:8080/health

# 测试前端
curl http://localhost:80
```

#### 5. 访问服务

在浏览器中访问：
```
http://YOUR_SERVER_IP:80
```

如果配置了域名：
```
http://your-domain.com
```

---

## 🔧 常用运维命令

### 查看容器状态

```bash
docker ps
docker-compose ps  # 如果使用 docker-compose
```

### 查看日志

```bash
# 实时查看后端日志
docker logs -f tips-jira-backend

# 查看最近 100 行
docker logs --tail=100 tips-jira-backend

# 查看前端日志
docker logs -f tips-jira-frontend
```

### 重启服务

```bash
# 使用部署脚本
./deploy-server.sh
# 选择 9) 重启服务

# 或直接命令
docker restart tips-jira-backend tips-jira-frontend
```

### 停止服务

```bash
# 使用部署脚本
./deploy-server.sh
# 选择 10) 停止服务

# 或直接命令
docker stop tips-jira-backend tips-jira-frontend
```

### 更新服务

如果需要更新代码：

1. 在本地重新构建镜像
2. 上传新的 tar 文件
3. 在服务器上运行：
```bash
./deploy-server.sh
# 选择 11) 清理容器和镜像
# 然后选择 6) 启动所有服务
```

---

## 🛡️ 安全建议

### 1. 端口安全

```bash
# 只开放必要的端口
sudo ufw allow 80/tcp   # HTTP
sudo ufw allow 443/tcp  # HTTPS（如果配置）

# 不要开放数据库端口到公网
sudo ufw deny 3306
```

### 2. 使用 HTTPS（推荐）

建议使用 Nginx 反向代理 + SSL：

```nginx
server {
    listen 443 ssl;
    server_name your-domain.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://localhost:80;
    }

    location /api {
        proxy_pass http://localhost:8080;
    }
}
```

### 3. 数据库安全

- 使用强密码
- 限制 MySQL 用户只能从应用服务器 IP 访问
- 定期备份数据库

---

## 🐛 故障排查

### 问题 1: 容器无法启动

**检查日志：**
```bash
docker logs tips-jira-backend
docker logs tips-jira-frontend
```

**常见原因：**
- 端口被占用
- 环境变量配置错误
- 镜像未正确导入

### 问题 2: 无法连接数据库

**检查步骤：**
```bash
# 1. 测试 MySQL 连通性
telnet YOUR_MYSQL_IP 3306

# 2. 检查容器网络
docker exec tips-jira-backend ping YOUR_MYSQL_IP

# 3. 检查环境变量
docker exec tips-jira-backend env | grep DB_
```

**解决方法：**
- 检查 MySQL 防火墙配置
- 确认 MySQL 用户权限
- 检查 .env 配置

### 问题 3: 前端无法访问后端

**检查：**
```bash
# 检查 VITE_API_URL 配置
grep VITE_API_URL .env

# 确保配置为服务器 IP 而非 localhost
# 错误: VITE_API_URL=http://localhost:8080
# 正确: VITE_API_URL=http://123.45.67.89:8080
```

**解决方法：**
重新构建前端镜像（修改 VITE_API_URL 后必须重新构建）

### 问题 4: 页面显示无法连接

**检查容器是否运行：**
```bash
docker ps

# 如果容器未运行，查看日志
docker logs tips-jira-backend
```

**检查端口：**
```bash
# 查看端口监听
netstat -tlnp | grep 80
netstat -tlnp | grep 8080

# 测试本地访问
curl http://localhost:80
curl http://localhost:8080/health
```

---

## 📦 文件说明

### 本地阶段

| 文件 | 说明 |
|------|------|
| `build-images.sh` | 镜像构建和导出脚本 |
| `.env` | 环境变量配置 |
| `tips-jira-backend.tar` | 后端镜像文件 |
| `tips-jira-frontend.tar` | 前端镜像文件 |

### 服务器阶段

| 文件 | 说明 |
|------|------|
| `deploy-server.sh` | 服务器部署脚本 |
| `.env` | 环境变量配置 |
| `tips-jira-backend.tar` | 后端镜像文件 |
| `tips-jira-frontend.tar` | 前端镜像文件 |

---

## 🎉 完成！

部署完成后，你应该可以通过浏览器访问：
```
http://YOUR_SERVER_IP:80
```

如果遇到问题，请查看日志：
```bash
docker logs -f tips-jira-backend
```

祝部署顺利！🚀
