#!/bin/bash

# Tips-Jira 权限修复脚本

echo "=== 修复 Nginx 访问权限 ==="
echo ""

# 1. 检查 Nginx 运行用户
NGINX_USER=$(ps aux | grep 'nginx: worker' | grep -v grep | awk '{print $1}' | head -1)
echo "Nginx 运行用户: $NGINX_USER"
echo ""

# 2. 检查路径权限
echo "检查路径权限:"
ls -ld /home
ls -ld /home/ubuntu
ls -ld /home/ubuntu/tips-jira
ls -ld /home/ubuntu/tips-jira/frontend
ls -ld /home/ubuntu/tips-jira/frontend/dist
echo ""

# 3. 修复 /home/ubuntu 目录权限（关键！）
echo "修复 /home/ubuntu 权限..."
sudo chmod +x /home/ubuntu
echo "✓ 已添加执行权限"
echo ""

# 4. 确保 dist 目录权限正确
echo "修复 dist 目录权限..."
sudo chmod -R 755 /home/ubuntu/tips-jira/frontend/dist/
sudo chown -R www-data:www-data /home/ubuntu/tips-jira/frontend/dist/
echo "✓ dist 目录权限已修复"
echo ""

# 5. 验证
echo "验证修复结果:"
ls -ld /home/ubuntu
ls -la /home/ubuntu/tips-jira/frontend/dist/
echo ""

# 6. 测试 Nginx 配置
echo "测试 Nginx 配置..."
sudo nginx -t
echo ""

# 7. 重载 Nginx
echo "重载 Nginx..."
sudo systemctl reload nginx
echo ""

echo "=== 完成 ==="
echo ""
echo "测试访问:"
echo "  curl -I http://101.42.157.202/"
