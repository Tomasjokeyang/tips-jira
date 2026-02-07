#!/bin/bash

# Tips-Jira 高级部署脚本 - 包含端口配置

set -e

echo "=========================================="
echo "  Tips-Jira 高级部署工具"
echo "=========================================="

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# 默认端口配置
DEFAULT_BACKEND_PORT=8080
DEFAULT_FRONTEND_PORT=80
DEFAULT_DB_PORT=3306

# 当前配置
BACKEND_PORT=${BACKEND_PORT:-$DEFAULT_BACKEND_PORT}
FRONTEND_PORT=${FRONTEND_PORT:-$DEFAULT_FRONTEND_PORT}
DB_PORT=${DB_PORT:-$DEFAULT_DB_PORT}

# 检查端口是否被占用
check_port() {
    local port=$1
    local service_name=$2

    if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null 2>&1; then
        echo -e "${YELLOW}⚠ 警告：端口 $port 已被占用${NC}"
        echo "占用进程："
        lsof -Pi :$port -sTCP:LISTEN -t | grep LISTEN
        return 1
    else
        echo -e "${GREEN}✓ 端口 $port 可用${NC}"
        return 0
    fi
}

# 显示当前配置
show_config() {
    echo ""
    echo -e "${BLUE}当前配置：${NC}"
    echo "  后端端口: $BACKEND_PORT"
    echo "  前端端口: $FRONTEND_PORT"
    echo "  数据库端口: $DB_PORT"
    echo ""
}

# 显示服务信息
show_services_info() {
    echo ""
    echo -e "${GREEN}服务访问地址：${NC}"
    echo "  前端: http://localhost:$FRONTEND_PORT"
    echo "  后端: http://localhost:$BACKEND_PORT"
    echo "  健康检查: http://localhost:$BACKEND_PORT/health"
    echo ""
}

# 配置端口
configure_ports() {
    echo ""
    echo "配置端口（按 Enter 使用默认值）："
    echo ""

    read -p "后端端口 [$DEFAULT_BACKEND_PORT]: " input_backend
    BACKEND_PORT=${input_backend:-$DEFAULT_BACKEND_PORT}

    read -p "前端端口 [$DEFAULT_FRONTEND_PORT]: " input_frontend
    FRONTEND_PORT=${input_frontend:-$DEFAULT_FRONTEND_PORT}

    read -p "数据库端口 (外部访问) [$DEFAULT_DB_PORT]: " input_db
    DB_PORT=${input_db:-$DEFAULT_DB_PORT}

    echo ""
    echo "检查端口可用性..."
    check_port $BACKEND_PORT "后端" || return 1
    check_port $FRONTEND_PORT "前端" || return 1

    # 更新环境变量
    if [ -f .env ]; then
        sed -i.bak "s/BACKEND_PORT=.*/BACKEND_PORT=$BACKEND_PORT/" .env
        sed -i.bak "s/FRONTEND_PORT=.*/FRONTEND_PORT=$FRONTEND_PORT/" .env
        rm -f .env.bak
        echo -e "${GREEN}✓ 端口配置已更新到 .env${NC}"
    fi
}

# 检查环境变量文件
check_env_file() {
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
}

# 显示菜单
show_menu() {
    echo ""
    echo "请选择操作："
    echo "1) 配置端口"
    echo "2) 构建并启动所有服务"
    echo "3) 启动服务（不重新构建）"
    echo "4) 停止所有服务"
    echo "5) 重启所有服务"
    echo "6) 查看服务状态"
    echo "7) 查看日志"
    echo "8) 检查端口占用"
    echo "9) 重新构建后端"
    echo "10) 重新构建前端"
    echo "11) 进入容器调试"
    echo "12) 清理所有数据（危险！）"
    echo "0) 退出"
    echo ""
}

# 构建并启动
build_and_start() {
    show_config
    echo -e "${GREEN}正在构建并启动所有服务...${NC}"
    docker-compose -f docker-compose.prod.yml up -d --build
    echo -e "${GREEN}✓ 服务已启动${NC}"
    show_services_info
}

# 启动服务
start_services() {
    show_config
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
    show_config
    echo -e "${YELLOW}正在重启服务...${NC}"
    docker-compose -f docker-compose.prod.yml restart
    echo -e "${GREEN}✓ 服务已重启${NC}"
    show_services_info
}

# 查看状态
show_status() {
    echo -e "${GREEN}服务状态：${NC}"
    docker-compose -f docker-compose.prod.yml ps
    show_config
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

# 检查端口占用
check_port_usage() {
    echo ""
    echo -e "${BLUE}检查端口占用情况：${NC}"
    echo ""

    echo "后端端口 ($BACKEND_PORT):"
    check_port $BACKEND_PORT "后端"
    echo ""

    echo "前端端口 ($FRONTEND_PORT):"
    check_port $FRONTEND_PORT "前端"
    echo ""

    echo "数据库端口 ($DB_PORT):"
    check_port $DB_PORT "数据库"
    echo ""

    echo "所有监听端口："
    lsof -i -P -n | grep LISTEN | awk '{print $9}' | grep -E ':[0-9]+$' | sort -u | sed 's/.*:///:/g'
}

# 重新构建后端
rebuild_backend() {
    echo -e "${GREEN}正在重新构建后端...${NC}"
    docker-compose -f docker-compose.prod.yml build backend
    docker-compose -f docker-compose.prod.yml up -d backend
    echo -e "${GREEN}✓ 后端已重新构建并启动${NC}"
    show_services_info
}

# 重新构建前端
rebuild_frontend() {
    echo -e "${GREEN}正在重新构建前端...${NC}"
    docker-compose -f docker-compose.prod.yml build frontend
    docker-compose -f docker-compose.prod.yml up -d frontend
    echo -e "${GREEN}✓ 前端已重新构建并启动${NC}"
    show_services_info
}

# 进入容器调试
enter_container() {
    echo "选择要进入的容器："
    echo "1) 后端"
    echo "2) 前端"
    echo "3) 数据库"
    read -p "请输入选项 (1-3): " container_option

    case $container_option in
        1) docker exec -it tips-jira-backend sh ;;
        2) docker exec -it tips-jira-frontend sh ;;
        3) docker exec -it tips-jira-db mysql -u root -p ;;
        *) echo -e "${RED}无效选项${NC}" ;;
    esac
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

# 主流程
check_env_file
show_config

while true; do
    show_menu
    read -p "请输入选项 (0-12): " option

    case $option in
        1) configure_ports; show_config ;;
        2) build_and_start ;;
        3) start_services ;;
        4) stop_services ;;
        5) restart_services ;;
        6) show_status ;;
        7) show_logs ;;
        8) check_port_usage ;;
        9) rebuild_backend ;;
        10) rebuild_frontend ;;
        11) enter_container ;;
        12) clean_all ;;
        0) echo "再见！"; exit 0 ;;
        *) echo -e "${RED}无效选项，请重新选择${NC}" ;;
    esac

    echo ""
    read -p "按 Enter 键继续..."
done
