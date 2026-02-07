#!/bin/bash

# Docker 构建测试脚本

set -e

echo "=========================================="
echo "  Docker 构建测试"
echo "=========================================="

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# 测试后端构建
test_backend() {
    echo -e "${YELLOW}测试后端构建...${NC}"
    cd backend
    docker build -f Dockerfile.prod -t tips-jira-backend:test .
    echo -e "${GREEN}✓ 后端构建成功${NC}"
    cd ..
}

# 测试前端构建
test_frontend() {
    echo -e "${YELLOW}测试前端构建...${NC}"
    cd frontend
    docker build -f Dockerfile.prod -t tips-jira-frontend:test .
    echo -e "${GREEN}✓ 前端构建成功${NC}"
    cd ..
}

# 清理测试镜像
cleanup() {
    echo -e "${YELLOW}清理测试镜像...${NC}"
    docker rmi tips-jira-backend:test 2>/dev/null || true
    docker rmi tips-jira-frontend:test 2>/dev/null || true
    echo -e "${GREEN}✓ 清理完成${NC}"
}

# 主流程
trap cleanup EXIT

read -p "是否测试后端构建？(y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    test_backend
fi

read -p "是否测试前端构建？(y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    test_frontend
fi

echo ""
echo -e "${GREEN}所有测试完成！${NC}"
