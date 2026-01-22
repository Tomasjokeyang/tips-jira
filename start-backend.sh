#!/bin/bash

echo "🚀 启动 Tips-Jira 后端服务..."

cd backend

# 设置 Go 代理 (国内镜像)
export GOPROXY=https://goproxy.cn,direct

# 下载依赖
echo "📦 下载 Go 依赖..."
go mod download

# 启动服务
echo "✨ 启动后端服务 (端口: 8080)..."
go run cmd/server/main.go
