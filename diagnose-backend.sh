#!/bin/bash

echo "=== Tips-Jira 后端诊断脚本 ==="
echo ""

# 1. 检查后端服务状态
echo "1. 检查后端服务状态:"
sudo systemctl status tips-jira-backend --no-pager
echo ""

# 2. 检查后端进程
echo "2. 检查后端进程:"
ps aux | grep tips-jira | grep -v grep || echo "❌ 后端进程未运行"
echo ""

# 3. 检查端口监听
echo "3. 检查端口 8080 是否监听:"
netstat -tlnp | grep 8080 || echo "❌ 端口 8080 未被监听"
echo ""

# 4. 测试后端直连
echo "4. 测试后端直连:"
curl -s http://localhost:8080/health && echo "✓ 后端正常" || echo "❌ 后端直连失败"
echo ""

# 5. 查看后端日志
echo "5. 查看最近的后端日志 (最后20行):"
sudo journalctl -u tips-jira-backend -n 20 --no-pager
echo ""

# 6. 检查环境变量
echo "6. 检查后端环境变量:"
sudo systemctl show tips-jira-backend --property=Environment
echo ""

echo "=== 诊断完成 ==="
