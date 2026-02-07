#!/bin/bash

# Tips-Jira 服务器端部署脚本
# 在服务器上运行此脚本，用于导入镜像并启动容器

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# 配置变量
BACKEND_IMAGE="tips-jira-backend:latest"
FRONTEND_IMAGE="tips-jira-frontend:latest"
BACKEND_TAR="tips-jira-backend.tar"
FRONTEND_TAR="tips-jira-frontend.tar"
BACKEND_CONTAINER="tips-jira-backend"
FRONTEND_CONTAINER="tips-jira-frontend"

echo "=========================================="
echo "  Tips-Jira 服务器部署工具"
echo "=========================================="

# 检查 Docker
check_docker() {
    if ! command -v docker &> /dev/null; then
        echo -e "${RED}✗ Docker 未安装${NC}"
        echo "请先安装 Docker: https://docs.docker.com/get-docker/"
        exit 1
    fi
    echo -e "${GREEN}✓ Docker 已安装${NC}"
    docker --version
}

# 检查配置文件
check_config() {
    if [ ! -f .env ]; then
        echo -e "${RED}✗ 未找到 .env 配置文件${NC}"
        echo "请先创建 .env 文件并配置"
        exit 1
    fi

    source .env

    # 检查必填项
    if [ -z "$DB_HOST" ]; then
        echo -e "${RED}✗ DB_HOST 未配置${NC}"
        exit 1
    fi

    if [ -z "$DB_PASSWORD" ]; then
        echo -e "${RED}✗ DB_PASSWORD 未配置${NC}"
        exit 1
    fi

    if [ -z "$JWT_SECRET" ]; then
        echo -e "${RED}✗ JWT_SECRET 未配置${NC}"
        exit 1
    fi

    echo -e "${GREEN}✓ 配置检查通过${NC}"
    echo "  数据库: $DB_HOST:$DB_PORT"
    echo "  前端端口: ${FRONTEND_PORT:-80}"
    echo "  后端端口: ${BACKEND_PORT:-8080}"
}

# 导入镜像
import_images() {
    echo -e "${BLUE}导入镜像...${NC}"

    if [ -f "$BACKEND_TAR" ]; then
        echo "导入后端镜像..."
        docker load -i "$BACKEND_TAR"
        echo -e "${GREEN}✓ 后端镜像导入完成${NC}"
    else
        echo -e "${RED}✗ 未找到 $BACKEND_TAR${NC}"
        exit 1
    fi

    if [ -f "$FRONTEND_TAR" ]; then
        echo "导入前端镜像..."
        docker load -i "$FRONTEND_TAR"
        echo -e "${GREEN}✓ 前端镜像导入完成${NC}"
    else
        echo -e "${RED}✗ 未找到 $FRONTEND_TAR${NC}"
        exit 1
    fi
}

# 停止并删除旧容器
stop_containers() {
    echo -e "${YELLOW}停止旧容器...${NC}"

    docker stop $BACKEND_CONTAINER 2>/dev/null || true
    docker rm $BACKEND_CONTAINER 2>/dev/null || true

    docker stop $FRONTEND_CONTAINER 2>/dev/null || true
    docker rm $FRONTEND_CONTAINER 2>/dev/null || true

    echo -e "${GREEN}✓ 旧容器已清理${NC}"
}

# 启动后端容器
start_backend() {
    source .env

    echo -e "${BLUE}启动后端容器...${NC}"

    docker run -d \
        --name $BACKEND_CONTAINER \
        --restart unless-stopped \
        -p ${BACKEND_PORT:-8080}:8080 \
        -e SERVER_ADDR=:8080 \
        -e DB_HOST=$DB_HOST \
        -e DB_PORT=$DB_PORT \
        -e DB_USER=$DB_USER \
        -e DB_PASSWORD=$DB_PASSWORD \
        -e DB_NAME=$DB_NAME \
        -e JWT_SECRET=$JWT_SECRET \
        $BACKEND_IMAGE

    echo -e "${GREEN}✓ 后端容器已启动${NC}"
}

# 启动前端容器
start_frontend() {
    source .env

    echo -e "${BLUE}启动前端容器...${NC}"

    docker run -d \
        --name $FRONTEND_CONTAINER \
        --restart unless-stopped \
        -p ${FRONTEND_PORT:-80}:80 \
        $FRONTEND_IMAGE

    echo -e "${GREEN}✓ 前端容器已启动${NC}"
}

# 查看容器状态
show_status() {
    echo ""
    echo -e "${BLUE}容器状态：${NC}"
    docker ps | grep tips-jira || echo "没有运行中的容器"
}

# 查看日志
show_logs() {
    echo "选择要查看日志的容器："
    echo "1) 后端"
    echo "2) 前端"
    read -p "请输入选项 (1-2): " log_option

    case $log_option in
        1) docker logs -f $BACKEND_CONTAINER ;;
        2) docker logs -f $FRONTEND_CONTAINER ;;
        *) echo -e "${RED}无效选项${NC}" ;;
    esac
}

# 停止容器
stop_services() {
    echo -e "${YELLOW}停止服务...${NC}"
    docker stop $BACKEND_CONTAINER 2>/dev/null || true
    docker stop $FRONTEND_CONTAINER 2>/dev/null || true
    echo -e "${GREEN}✓ 服务已停止${NC}"
}

# 重启容器
restart_services() {
    echo -e "${YELLOW}重启服务...${NC}"
    docker restart $BACKEND_CONTAINER 2>/dev/null || true
    docker restart $FRONTEND_CONTAINER 2>/dev/null || true
    echo -e "${GREEN}✓ 服务已重启${NC}"
    show_status
}

# 删除容器和镜像
clean_all() {
    echo -e "${RED}警告：此操作将删除容器和镜像${NC}"
    read -p "确认删除？(yes/no): " confirm

    if [ "$confirm" = "yes" ]; then
        docker stop $BACKEND_CONTAINER 2>/dev/null || true
        docker rm $BACKEND_CONTAINER 2>/dev/null || true
        docker stop $FRONTEND_CONTAINER 2>/dev/null || true
        docker rm $FRONTEND_CONTAINER 2>/dev/null || true
        docker rmi $BACKEND_IMAGE 2>/dev/null || true
        docker rmi $FRONTEND_IMAGE 2>/dev/null || true
        echo -e "${GREEN}✓ 容器和镜像已删除${NC}"
    else
        echo "已取消"
    fi
}

# 显示访问信息
show_access_info() {
    source .env

    echo ""
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}  服务已启动！${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    echo "访问地址："
    echo "  前端: http://$(hostname -I | awk '{print $1}'):${FRONTEND_PORT:-80}"
    echo "  后端: http://$(hostname -I | awk '{print $1}'):${BACKEND_PORT:-8080}"
    echo "  健康检查: http://$(hostname -I | awk '{print $1}'):${BACKEND_PORT:-8080}/health"
    echo ""
    echo "本地测试："
    echo "  前端: http://localhost:${FRONTEND_PORT:-80}"
    echo "  后端: http://localhost:${BACKEND_PORT:-8080}"
    echo ""
}

# 显示菜单
show_menu() {
    echo ""
    echo "请选择操作："
    echo "1) 检查环境和配置"
    echo "2) 导入镜像"
    echo "3) 停止旧容器"
    echo "4) 启动后端容器"
    echo "5) 启动前端容器"
    echo "6) 启动所有服务（推荐）"
    echo "7) 查看服务状态"
    echo "8) 查看日志"
    echo "9) 重启服务"
    echo "10) 停止服务"
    echo "11) 清理容器和镜像"
    echo "12) 显示访问信息"
    echo "0) 退出"
    echo ""
}

# 启动所有服务
start_all() {
    check_docker
    check_config
    import_images
    stop_containers
    start_backend
    start_frontend
    show_access_info
}

# 主循环
while true; do
    show_menu
    read -p "请输入选项 (0-12): " option

    case $option in
        1) check_docker; check_config ;;
        2) check_docker; import_images ;;
        3) stop_containers ;;
        4) check_docker; check_config; stop_containers; start_backend ;;
        5) check_docker; check_config; stop_containers; start_frontend ;;
        6) start_all ;;
        7) show_status ;;
        8) show_logs ;;
        9) restart_services; show_access_info ;;
        10) stop_services ;;
        11) clean_all ;;
        12) show_access_info ;;
        0) echo "再见！"; exit 0 ;;
        *) echo -e "${RED}无效选项，请重新选择${NC}" ;;
    esac

    echo ""
    read -p "按 Enter 键继续..."
done
