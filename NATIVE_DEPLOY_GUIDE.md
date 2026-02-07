# Tips-Jira 原生部署指南（不使用 Docker）

本文档介绍如何在不使用 Docker 的情况下，将 Tips-Jira 部署到服务器。

---

## 📋 前提条件

### 服务器要求

- **操作系统**: Linux (Ubuntu 20.04+ / CentOS 7+ / Debian 10+)
- **Go**: 1.21 或更高版本
- **Node.js**: 18.x 或更高版本
- **MySQL**: 5.7 或 8.0+
- **Nginx**: 1.18+（推荐用于前端）
- **内存**: 至少 2GB
- **磁盘**: 至少 5GB

---

## 🚀 完整部署步骤

### 第一步：准备服务器环境

#### 1.1 安装 Go

**Ubuntu/Debian:**

```bash
# 下载 Go 1.21
wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz

# 解压到 /usr/local
sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz

# 配置环境变量
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
echo 'export GOPATH=$HOME/go' >> ~/.bashrc
source ~/.bashrc

# 验证安装
go version
```

**CentOS/RHEL:**

```bash
# 下载 Go 1.21
wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz

# 解压到 /usr/local
sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz

# 配置环境变量
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
echo 'export GOPATH=$HOME/go' >> ~/.bashrc
source ~/.bashrc

# 验证安装
go version
```

#### 1.2 安装 Node.js 和 npm

**使用 NodeSource (推荐):**

```bash
# 安装 Node.js 20.x
curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -
sudo apt-get install -y nodejs

# 验证安装
node --version
npm --version
```

**CentOS/RHEL:**

```bash
curl -fsSL https://rpm.nodesource.com/setup_20.x | sudo bash -
sudo yum install -y nodejs

# 验证安装
node --version
npm --version
```

#### 1.3 安装 MySQL 客户端（如果数据库在远程）

```bash
# Ubuntu/Debian
sudo apt-get update
sudo apt-get install -y mysql-client

# CentOS/RHEL
sudo yum install -y mysql
```

#### 1.4 安装 Nginx（用于前端）

```bash
# Ubuntu/Debian
sudo apt-get install -y nginx

# CentOS/RHEL
sudo yum install -y nginx

# 启动 Nginx
sudo systemctl start nginx
sudo systemctl enable nginx

# 验证
nginx -v
```

---

### 第二步：部署后端

#### 2.1 上传后端代码

```bash
# 在开发机打包后端代码
tar czf backend.tar.gz backend/

# 上传到服务器
scp backend.tar.gz user@server:/path/to/deploy/

# 在服务器上解压
ssh user@server
cd /path/to/deploy/
tar xzf backend.tar.gz
cd backend
```

#### 2.2 配置环境变量

创建 `.env` 文件：

```bash
vi .env
```

内容：

```env
# 服务器配置
SERVER_ADDR=:8080

# 远程 MySQL 配置
DB_HOST=your-mysql-server-ip
DB_PORT=3306
DB_USER=your_db_user
DB_PASSWORD=your_strong_password
DB_NAME=tips_jira

# JWT 密钥
JWT_SECRET=your-very-strong-jwt-secret-key
```

#### 2.3 安装依赖并编译

```bash
# 配置国内代理（加速下载）
export GOPROXY=https://goproxy.cn,direct
export GO111MODULE=on

# 安装依赖
go mod download

# 编译应用
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o tips-jira cmd/server/main.go

# 验证编译
./tips-jira --help
```

#### 2.4 创建 systemd 服务

创建服务文件：

```bash
sudo vi /etc/systemd/system/tips-jira-backend.service
```

内容：

```ini
[Unit]
Description=Tips-Jira Backend Service
After=network.target mysql.service

[Service]
Type=simple
User=your_username
WorkingDirectory=/path/to/backend
Environment="SERVER_ADDR=:8080"
Environment="DB_HOST=your-mysql-server-ip"
Environment="DB_PORT=3306"
Environment="DB_USER=your_db_user"
Environment="DB_PASSWORD=your_strong_password"
Environment="DB_NAME=tips_jira"
Environment="JWT_SECRET=your-very-strong-jwt-secret-key"
ExecStart=/path/to/backend/tips-jira
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

启动服务：

```bash
# 重载 systemd
sudo systemctl daemon-reload

# 启动服务
sudo systemctl start tips-jira-backend

# 设置开机自启
sudo systemctl enable tips-jira-backend

# 查看状态
sudo systemctl status tips-jira-backend

# 查看日志
sudo journalctl -u tips-jira-backend -f
```

#### 2.5 配置防火墙

```bash
# Ubuntu UFW
sudo ufw allow 8080/tcp

# CentOS firewalld
sudo firewall-cmd --permanent --add-port=8080/tcp
sudo firewall-cmd --reload
```

#### 2.6 测试后端

```bash
# 测试健康检查
curl http://localhost:8080/health

# 测试 API
curl http://localhost:8080/api/users
```

---

### 第三步：部署前端

#### 3.1 上传前端代码

```bash
# 在开发机打包前端代码
tar czf frontend.tar.gz frontend/

# 上传到服务器
scp frontend.tar.gz user@server:/path/to/deploy/

# 在服务器上解压
ssh user@server
cd /path/to/deploy/
tar xzf frontend.tar.gz
cd frontend
```

#### 3.2 配置环境变量

编辑 `vite.config.ts` 或创建 `.env.production`：

```bash
vi .env.production
```

内容：

```env
VITE_API_URL=http://your-server-ip:8080
```

#### 3.3 安装依赖并构建

```bash
# 配置 npm 镜像（加速下载）
npm config set registry https://registry.npmmirror.com

# 安装依赖
npm install

# 构建生产版本
npm run build

# 构建产物在 dist/ 目录
ls -la dist/
```

#### 3.4 配置 Nginx

创建 Nginx 配置文件：

```bash
sudo vi /etc/nginx/sites-available/tips-jira
```

内容：

```nginx
server {
    listen 80;
    server_name your-domain.com;  # 替换为你的域名或 IP

    # 前端静态文件
    location / {
        root /path/to/frontend/dist;
        index index.html;
        try_files $uri $uri/ /index.html;
    }

    # 后端 API 代理
    location /api {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # Gzip 压缩
    gzip on;
    gzip_vary on;
    gzip_min_length 1024;
    gzip_types text/plain text/css text/xml text/javascript application/x-javascript application/xml+rss application/javascript application/json;
}
```

启用配置：

```bash
# 创建软链接
sudo ln -s /etc/nginx/sites-available/tips-jira /etc/nginx/sites-enabled/

# 测试配置
sudo nginx -t

# 重载 Nginx
sudo systemctl reload nginx
```

#### 3.5 配置防火墙

```bash
# Ubuntu UFW
sudo ufw allow 80/tcp

# CentOS firewalld
sudo firewall-cmd --permanent --add-port=80/tcp
sudo firewall-cmd --reload
```

#### 3.6 测试前端

```bash
# 在浏览器访问
# http://your-server-ip
```

---

### 第四步：配置 MySQL 远程访问

如果 MySQL 在远程服务器，需要配置允许远程访问。

#### 4.1 在 MySQL 服务器上创建用户

```sql
-- 登录 MySQL
mysql -u root -p

-- 创建数据库
CREATE DATABASE tips_jira CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 创建用户（替换 IP 为应用服务器 IP）
CREATE USER 'tips_jira_user'@'your_app_server_ip' IDENTIFIED BY 'your_strong_password';

-- 授权
GRANT ALL PRIVILEGES ON tips_jira.* TO 'tips_jira_user'@'your_app_server_ip';
FLUSH PRIVILEGES;
```

#### 4.2 配置 MySQL 允许远程连接

编辑 MySQL 配置文件：

```bash
# Ubuntu
sudo vi /etc/mysql/mysql.conf.d/mysqld.cnf

# CentOS
sudo vi /etc/my.cnf
```

修改：

```ini
[mysqld]
bind-address = 0.0.0.0
```

重启 MySQL：

```bash
# Ubuntu
sudo systemctl restart mysql

# CentOS
sudo systemctl restart mysqld
```

#### 4.3 配置防火墙

```bash
# Ubuntu UFW
sudo ufw allow from your_app_server_ip to any port 3306

# CentOS firewalld
sudo firewall-cmd --permanent --add-rich-rule='rule family="ipv4" source address="your_app_server_ip/32" port port="3306" protocol="tcp" accept'
sudo firewall-cmd --reload
```

#### 4.4 测试连接

在应用服务器上：

```bash
mysql -h your_mysql_server_ip -P 3306 -u tips_jira_user -p
```

---

## 🔧 运维管理

### 查看服务状态

```bash
# 后端服务
sudo systemctl status tips-jira-backend

# Nginx 服务
sudo systemctl status nginx
```

### 查看日志

```bash
# 后端日志
sudo journalctl -u tips-jira-backend -f

# Nginx 访问日志
sudo tail -f /var/log/nginx/access.log

# Nginx 错误日志
sudo tail -f /var/log/nginx/error.log
```

### 重启服务

```bash
# 重启后端
sudo systemctl restart tips-jira-backend

# 重启 Nginx
sudo systemctl restart nginx
```

### 更新应用

**更新后端：**

```bash
cd /path/to/backend

# 备份旧版本
cp tips-jira tips-jira.backup

# 停止服务
sudo systemctl stop tips-jira-backend

# 上传新代码
# scp backend.tar.gz user@server:/path/to/
tar xzf backend.tar.gz
cd backend

# 重新编译
go build -ldflags="-w -s" -o tips-jira cmd/server/main.go

# 启动服务
sudo systemctl start tips-jira-backend

# 查看日志
sudo journalctl -u tips-jira-backend -f
```

**更新前端：**

```bash
cd /path/to/frontend

# 停止服务（可选）
sudo systemctl stop nginx

# 安装依赖
npm install

# 构建
npm run build

# 重启 Nginx
sudo systemctl start nginx
```

---

## 🔒 安全配置

### 1. 使用 HTTPS（Let's Encrypt）

```bash
# 安装 Certbot
sudo apt-get install -y certbot python3-certbot-nginx

# 获取证书
sudo certbot --nginx -d your-domain.com

# 自动续期
sudo certbot renew --dry-run
```

### 2. 配置防火墙

```bash
# 只开放必要端口
sudo ufw allow 80/tcp    # HTTP
sudo ufw allow 443/tcp   # HTTPS
sudo ufw deny 8080/tcp   # 后端端口不对外开放
sudo ufw deny 3306/tcp   # 数据库端口不对外开放
```

### 3. 限制 API 访问

通过 Nginx 限制：

```nginx
# 只允许特定 IP 访问 API
location /api {
    allow your_trusted_ip;
    deny all;
    proxy_pass http://localhost:8080;
}
```

---

## 🐛 故障排查

### 问题 1: 后端无法启动

```bash
# 查看详细日志
sudo journalctl -u tips-jira-backend -n 100

# 常见原因：
# 1. 端口被占用
sudo lsof -i :8080

# 2. 数据库连接失败
mysql -h your_mysql_ip -P 3306 -u tips_jira_user -p

# 3. 环境变量配置错误
sudo systemctl show tips-jira-backend --property=Environment
```

### 问题 2: 前端无法访问

```bash
# 检查 Nginx 配置
sudo nginx -t

# 查看 Nginx 错误日志
sudo tail -f /var/log/nginx/error.log

# 检查文件权限
ls -la /path/to/frontend/dist
sudo chmod -R 755 /path/to/frontend/dist
```

### 问题 3: 无法连接数据库

```bash
# 测试连接
telnet your_mysql_ip 3306

# 检查防火墙
sudo ufw status
sudo firewall-cmd --list-all
```

---

## 📊 性能优化

### 1. 启用 Nginx Gzip

已在配置中包含。

### 2. 配置静态资源缓存

```nginx
location ~* \.(jpg|jpeg|png|gif|ico|css|js)$ {
    expires 1y;
    add_header Cache-Control "public, immutable";
}
```

### 3. 使用 PM2 管理 Node.js（如果需要）

```bash
# 安装 PM2
npm install -g pm2

# 启动应用
pm2 start tips-jira --name tips-jira-backend

# 查看状态
pm2 status
pm2 logs tips-jira-backend
```

---

## 📦 部署清单

在部署前，请确认以下内容：

- [ ] Go 1.21+ 已安装
- [ ] Node.js 18+ 已安装
- [ ] MySQL 客户端已安装
- [ ] Nginx 已安装并运行
- [ ] 远程 MySQL 已配置允许访问
- [ ] 后端环境变量已配置
- [ ] 后端 systemd 服务已创建
- [ ] 前端已构建
- [ ] Nginx 配置已完成
- [ ] 防火墙已配置
- [ ] 测试访问成功

---

## 🎉 完成！

部署完成后，你应该可以通过浏览器访问：

```
http://your-domain.com
# 或
http://your-server-ip
```

祝部署顺利！🚀
