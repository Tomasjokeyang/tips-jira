#!/bin/bash

echo "🚀 启动 Tips-Jira 前端服务..."

# 加载 nvm
export NVM_DIR="$HOME/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"

# 使用 Node.js 18
nvm use 18 2>/dev/null || nvm use default

cd frontend

# 设置 npm 镜像 (国内加速)
echo "⚙️  配置 npm 镜像..."
npm config set registry https://registry.npmmirror.com

# 检查 node_modules 是否存在
if [ ! -d "node_modules" ]; then
    echo "📦 安装依赖 (使用淘宝镜像)..."
    npm install
fi

# 启动开发服务器
echo "✨ 启动前端服务 (端口: 5173)..."
npm run dev
