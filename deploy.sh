#!/bin/bash

# Tips-Jira 项目部署脚本

set -e

echo "=========================================="
echo "  Tips-Jira Docker 部署工具"
echo "=========================================="

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 检查环境变量文件
if [ ! -f .env ]; then
    echo -e "${YELLOW}未找到 .env 文件${NC}"
    echo "正在从 .env.prod.example 创建 .env 文件..."

    if [ -f .env.prod.example ]; then
        cp .env.prod.example .env
        echo -e "${GREEN}✓ 已创建 .env 文件${NC}"
        echo -e "${YELLOW}⚠ 请编辑 .env 文件，修改数据库密码和 JWT 密钥！${NC}"
        read -p "是否现在编辑 .env 文件？(y/n) " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            ${EDITOR:-vi} .env
        fi
    else
        echo -e "${RED}✗ 未找到 .env.prod.example 文件${NC}"
        exit 1
    fi
fi

# 显示菜单
show_menu() {
    echo ""
    echo "请选择操作："
    echo "1) 构建并启动所有服务"
    echo "2) 启动服务（不重新构建）"
    echo "3) 停止所有服务"
    echo "4) 重启所有服务"
    echo "5) 查看服务状态"
    echo "6) 查看日志"
    echo "7) 重新构建后端"
    echo "8) 重新构建前端"
    echo "9) 清理所有数据（危险！）"
    echo "0) 退出"
    echo ""
}

# 构建并启动
build_and_start() {
    echo -e "${GREEN}正在构建并启动所有服务...${NC}"
    docker-compose -f docker-compose.prod.yml up -d --build
    echo -e "${GREEN}✓ 服务已启动${NC}"
    show_services_info
}

# 启动服务
start_services() {
    echo -e "${GREEN}正在启动服务...${NC}"
    docker-compose -f docker-compose.prod.yml up -d
    echo -e "${GREEN}✓ 服务已启动${NC}"
    show_services_info
}

# 停止服务
stop_services() {
    echo -e "${YELLOW}正在停止服务...${NC}"
    docker-compose -f docker-compose.prod.yml down
    echo -e "${GREEN}✓ 服务已停止${NC}"
}

# 重启服务
restart_services() {
    echo -e "${YELLOW}正在重启服务...${NC}"
    docker-compose -f docker-compose.prod.yml restart
    echo -e "${GREEN}✓ 服务已重启${NC}"
    show_services_info
}

# 查看状态
show_status() {
    echo -e "${GREEN}服务状态：${NC}"
    docker-compose -f docker-compose.prod.yml ps
}

# 查看日志
show_logs() {
    echo "选择要查看日志的服务："
    echo "1) 所有服务"
    echo "2) 后端"
    echo "3) 前端"
    echo "4) 数据库"
    read -p "请输入选项 (1-4): " log_option

    case $log_option in
        1) docker-compose -f docker-compose.prod.yml logs -f ;;
        2) docker-compose -f docker-compose.prod.yml logs -f backend ;;
        3) docker-compose -f docker-compose.prod.yml logs -f frontend ;;
        4) docker-compose -f docker-compose.prod.yml logs -f mysql ;;
        *) echo -e "${RED}无效选项${NC}" ;;
    esac
}

# 重新构建后端
rebuild_backend() {
    echo -e "${GREEN}正在重新构建后端...${NC}"
    docker-compose -f docker-compose.prod.yml build backend
    docker-compose -f docker-compose.prod.yml up -d backend
    echo -e "${GREEN}✓ 后端已重新构建并启动${NC}"
}

# 重新构建前端
rebuild_frontend() {
    echo -e "${GREEN}正在重新构建前端...${NC}"
    docker-compose -f docker-compose.prod.yml build frontend
    docker-compose -f docker-compose.prod.yml up -d frontend
    echo -e "${GREEN}✓ 前端已重新构建并启动${NC}"
}

# 清理所有数据
clean_all() {
    echo -e "${RED}警告：此操作将删除所有数据！${NC}"
    read -p "确认删除所有数据？(yes/no): " confirm
    if [ "$confirm" = "yes" ]; then
        docker-compose -f docker-compose.prod.yml down -v
        docker system prune -f
        echo -e "${GREEN}✓ 所有数据已清理${NC}"
    else
        echo "已取消"
    fi
}

# 显示服务信息
show_services_info() {
    echo ""
    echo -e "${GREEN}服务访问地址：${NC}"
    echo "  前端: http://localhost:${FRONTEND_PORT:-80}"
    echo "  后端: http://localhost:${BACKEND_PORT:-8080}"
    echo "  健康检查: http://localhost:${BACKEND_PORT:-8080}/health"
    echo ""
}

# 主循环
while true; do
    show_menu
    read -p "请输入选项 (0-9): " option

    case $option in
        1) build_and_start ;;
        2) start_services ;;
        3) stop_services ;;
        4) restart_services ;;
        5) show_status ;;
        6) show_logs ;;
        7) rebuild_backend ;;
        8) rebuild_frontend ;;
        9) clean_all ;;
        0) echo "再见！"; exit 0 ;;
        *) echo -e "${RED}无效选项，请重新选择${NC}" ;;
    esac

    echo ""
    read -p "按 Enter 键继续..."
done
