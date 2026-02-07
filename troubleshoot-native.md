# 原生部署故障排查 - 500 Internal Server Error

## 🔍 排查步骤

### 1. 查看 Nginx 错误日志

```bash
# 实时查看 Nginx 错误日志
sudo tail -f /var/log/nginx/error.log

# 查看最近的错误
sudo tail -100 /var/log/nginx/error.log
```

### 2. 查看后端服务日志

```bash
# 如果使用 systemd
sudo journalctl -u tips-jira-backend -f

# 查看最近的日志
sudo journalctl -u tips-jira-backend -n 100

# 查看后端服务状态
sudo systemctl status tips-jira-backend
```

### 3. 检查后端服务是否运行

```bash
# 查看进程
ps aux | grep tips-jira

# 检查端口监听
netstat -tlnp | grep 8080
# 或
ss -tlnp | grep 8080
```

### 4. 测试后端直连

```bash
# 绕过 Nginx 直接访问后端
curl http://localhost:8080/health

# 查看详细响应
curl -v http://localhost:8080/health

# 测试 API
curl http://localhost:8080/api/users
```

### 5. 测试 Nginx 代理

```bash
# 测试 Nginx 代理到后端
curl -v http://localhost/api/users

# 查看请求头
curl -H "Accept: application/json" http://localhost/api/users
```

---

## 🔧 常见问题和解决方案

### 问题 1: 后端服务未运行

**症状：** Nginx 返回 502 Bad Gateway

**解决：**

```bash
# 检查服务状态
sudo systemctl status tips-jira-backend

# 如果未运行，启动服务
sudo systemctl start tips-jira-backend

# 查看启动失败的日志
sudo journalctl -u tips-jira-backend -n 50

# 检查配置文件
cat /etc/systemd/system/tips-jira-backend.service
```

**常见原因：**
- 环境变量配置错误
- 端口被占用
- 数据库连接失败
- 可执行文件路径错误

---

### 问题 2: 数据库连接失败

**症状：** 后端日志显示数据库连接错误

**解决：**

```bash
# 1. 测试数据库连通性
telnet your_mysql_server_ip 3306
# 或
nc -zv your_mysql_server_ip 3306

# 2. 测试数据库认证
mysql -h your_mysql_server_ip -P 3306 -u your_db_user -p
# 输入密码后应该能登录

# 3. 检查后端环境变量
sudo systemctl show tips-jira-backend --property=Environment

# 4. 如果是权限问题，在 MySQL 服务器上重新授权
mysql -u root -p
GRANT ALL PRIVILEGES ON tips_jira.* TO 'tips_jira_user'@'your_app_server_ip';
FLUSH PRIVILEGES;
```

**修复数据库连接：**

编辑 systemd 服务文件：

```bash
sudo vi /etc/systemd/system/tips-jira-backend.service
```

确保环境变量正确：

```ini
[Service]
Environment="DB_HOST=your_mysql_server_ip"
Environment="DB_PORT=3306"
Environment="DB_USER=tips_jira_user"
Environment="DB_PASSWORD=your_actual_password"
Environment="DB_NAME=tips_jira"
```

重载并重启：

```bash
sudo systemctl daemon-reload
sudo systemctl restart tips-jira-backend
```

---

### 问题 3: CORS 错误

**症状：** 浏览器控制台显示 CORS 错误

**解决：**

检查 Nginx 配置是否正确设置了代理头：

```nginx
location /api {
    proxy_pass http://localhost:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}
```

如果后端需要 CORS 支持，检查后端代码是否启用了 CORS。

---

### 问题 4: 端口冲突

**症状：** 后端无法启动，提示端口已被占用

**解决：**

```bash
# 查找占用 8080 端口的进程
sudo lsof -i :8080
# 或
sudo netstat -tlnp | grep 8080

# 停止占用进程
sudo kill -9 <PID>

# 或修改后端使用其他端口
# 编辑 systemd 服务文件，修改 SERVER_ADDR
# 然后同时修改 Nginx 配置中的 proxy_pass
```

---

### 问题 5: 静态文件 404

**症状：** 访问前端页面返回 404

**解决：**

```bash
# 1. 检查静态文件目录
ls -la /path/to/frontend/dist

# 2. 检查 Nginx 配置中的路径
sudo cat /etc/nginx/sites-available/tips-jira

# 3. 测试 Nginx 配置
sudo nginx -t

# 4. 检查文件权限
sudo chmod -R 755 /path/to/frontend/dist

# 5. 如果使用不同用户运行 Nginx
sudo chown -R www-data:www-data /path/to/frontend/dist
```

---

### 问题 6: 前端 API 地址配置错误

**症状：** 前端页面能访问，但 API 请求失败

**解决：**

```bash
# 1. 检查前端构建时的 VITE_API_URL
cat /path/to/frontend/dist/assets/*.js | grep VITE_API_URL

# 2. 如果配置错误，需要重新构建
cd /path/to/frontend

# 3. 修改配置并重新构建
vi .env.production
# 设置: VITE_API_URL=http://your-server-ip:8080

npx vite build

# 4. 重启 Nginx
sudo systemctl reload nginx
```

---

## 🚨 快速诊断脚本

创建诊断脚本：

```bash
#!/bin/bash

echo "=== Tips-Jira 部署诊断 ==="
echo ""

echo "1. 检查后端服务状态:"
sudo systemctl status tips-jira-backend --no-pager
echo ""

echo "2. 检查后端端口:"
netstat -tlnp | grep 8080 || echo "端口 8080 未监听"
echo ""

echo "3. 检查后端进程:"
ps aux | grep tips-jira | grep -v grep || echo "后端进程未运行"
echo ""

echo "4. 测试后端直连:"
curl -s http://localhost:8080/health || echo "后端直连失败"
echo ""

echo "5. 测试 Nginx 代理:"
curl -s http://localhost/api/users || echo "Nginx 代理失败"
echo ""

echo "6. 检查 Nginx 状态:"
sudo systemctl status nginx --no-pager
echo ""

echo "7. 测试数据库连接:"
nc -zv your_mysql_server_ip 3306 || echo "数据库连接失败"
echo ""

echo "8. 查看最近的 Nginx 错误:"
echo "--- Nginx Error Log (last 10 lines) ---"
sudo tail -10 /var/log/nginx/error.log
echo ""

echo "9. 查看最近的后端错误:"
echo "--- Backend Log (last 10 lines) ---"
sudo journalctl -u tips-jira-backend -n 10 --no-pager
echo ""

echo "=== 诊断完成 ==="
```

使用方法：

```bash
chmod +x diagnose.sh
./diagnose.sh
```

---

## 📋 完整排查清单

### 系统层面

- [ ] 后端服务是否运行 (`systemctl status tips-jira-backend`)
- [ ] Nginx 服务是否运行 (`systemctl status nginx`)
- [ ] 端口 8080 是否被监听 (`netstat -tlnp | grep 8080`)
- [ ] 端口 80 是否被监听 (`netstat -tlnp | grep 80`)

### 配置层面

- [ ] Nginx 配置是否正确 (`nginx -t`)
- [ ] 后端环境变量是否配置正确
- [ ] 数据库连接信息是否正确
- [ ] 前端 VITE_API_URL 是否正确

### 连接层面

- [ ] 能否直连后端 (`curl http://localhost:8080/health`)
- [ ] 能否通过 Nginx 访问 (`curl http://localhost/api/users`)
- [ ] 能否连接数据库 (`mysql -h mysql_server -u user -p`)

### 日志层面

- [ ] 检查 Nginx 错误日志 (`/var/log/nginx/error.log`)
- [ ] 检查 Nginx 访问日志 (`/var/log/nginx/access.log`)
- [ ] 检查后端日志 (`journalctl -u tips-jira-backend`)

---

## 🔨 修复 Nginx 配置

如果 Nginx 配置有问题，重新创建：

```bash
sudo vi /etc/nginx/sites-available/tips-jira
```

完整配置：

```nginx
server {
    listen 80;
    server_name _;  # 使用你的域名或 IP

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

        # 超时设置
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
    }

    # 健康检查
    location /health {
        proxy_pass http://localhost:8080/health;
    }
}
```

测试并重载：

```bash
# 测试配置
sudo nginx -t

# 如果测试通过，重载配置
sudo systemctl reload nginx
```

---

## 🎯 根据错误信息定位

### 502 Bad Gateway
- 后端服务未运行
- 后端端口未监听
- proxy_pass 配置错误

### 503 Service Unavailable
- 后端过载
- 数据库连接失败

### 504 Gateway Timeout
- 后端响应超时
- 数据库查询慢

### 500 Internal Server Error
- 后端代码错误
- 数据库查询错误
- 环境变量缺失

---

## 💡 获取帮助

如果以上步骤都无法解决问题：

1. 收集完整的日志信息
2. 记录具体的错误信息
3. 记录复现步骤
4. 提供系统信息

```bash
# 收集系统信息
echo "=== 系统信息 ===" > debug-info.txt
uname -a >> debug-info.txt
nginx -v >> debug-info.txt
go version >> debug-info.txt
node -v >> debug-info.txt

# 收集日志
echo "=== Nginx 错误日志 ===" >> debug-info.txt
sudo tail -50 /var/log/nginx/error.log >> debug-info.txt

echo "=== 后端日志 ===" >> debug-info.txt
sudo journalctl -u tips-jira-backend -n 50 >> debug-info.txt

echo "=== Nginx 配置 ===" >> debug-info.txt
sudo cat /etc/nginx/sites-available/tips-jira >> debug-info.txt

echo "=== 后端服务配置 ===" >> debug-info.txt
sudo cat /etc/systemd/system/tips-jira-backend.service >> debug-info.txt
```

查看收集的信息：

```bash
cat debug-info.txt
```
