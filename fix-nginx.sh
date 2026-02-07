#!/bin/bash

# Tips-Jira Nginx 配置修复脚本

echo "=== 修复 Nginx 配置 ==="

# 创建正确的 Nginx 配置
sudo tee /etc/nginx/sites-available/tips-jira > /dev/null <<EOF
server {
    listen 80;
    server_name _;  # 监听所有域名/IP

    # 前端静态文件
    location / {
        root /home/ubuntu/tips-jira/frontend/dist;
        index index.html;
        try_files \$uri \$uri/ /index.html;
    }

    # 后端 API 代理
    location /api {
        proxy_pass http://localhost:8080;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;

        # 超时设置
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
    }

    # 健康检查
    location /health {
        proxy_pass http://localhost:8080/health;
    }

    # 静态资源缓存
    location ~* \.(jpg|jpeg|png|gif|ico|css|js|woff|woff2|ttf|eot|svg)$ {
        root /home/ubuntu/tips-jira/frontend/dist;
        expires 1y;
        add_header Cache-Control "public, immutable";
    }
}
EOF

echo "✓ Nginx 配置已创建"

# 删除默认配置
sudo rm -f /etc/nginx/sites-enabled/default

# 启用配置
sudo ln -sf /etc/nginx/sites-available/tips-jira /etc/nginx/sites-enabled/tips-jira

echo "✓ 配置已启用"

# 测试配置
echo "测试 Nginx 配置..."
sudo nginx -t

# 重载 Nginx
sudo systemctl reload nginx

echo "✓ Nginx 已重载"

# 检查权限
echo ""
echo "检查目录权限..."
sudo chmod -R 755 /home/ubuntu/tips-jira/frontend/dist/
sudo chown -R www-data:www-data /home/ubuntu/tips-jira/frontend/dist/
echo "✓ 权限已修复"

echo ""
echo "=== 完成 ==="
echo ""
echo "测试访问:"
echo "  本地: curl http://localhost/"
echo "  外网: curl http://101.42.157.202/"
echo ""
echo "浏览器访问: http://101.42.157.202/"
