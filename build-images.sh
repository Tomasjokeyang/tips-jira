#!/bin/bash

# Tips-Jira Docker 镜像构建和导出脚本
# 用于本地构建镜像并导出到文件，方便部署到服务器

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

echo "=========================================="
echo "  Tips-Jira Docker 镜像构建工具"
echo "=========================================="

# 检查配置文件
check_config() {
    if [ ! -f .env ]; then
        echo -e "${RED}✗ 未找到 .env 配置文件${NC}"
        echo "请先复制并配置 .env.prod.example"
        exit 1
    fi

    source .env

    if [ -z "$VITE_API_URL" ] || [ "$VITE_API_URL" = "http://localhost:8080" ]; then
        echo -e "${YELLOW}⚠ 警告: VITE_API_URL 使用了 localhost${NC}"
        echo "部署到服务器后需要修改为服务器 IP 或域名"
    fi
}

# 构建后端镜像
build_backend() {
    echo -e "${BLUE}正在构建后端镜像...${NC}"
    cd backend
    docker build -f Dockerfile.prod -t $BACKEND_IMAGE .
    cd ..
    echo -e "${GREEN}✓ 后端镜像构建完成${NC}"
}

# 构建前端镜像
build_frontend() {
    echo -e "${BLUE}正在构建前端镜像...${NC}"
    source .env
    cd frontend
    docker build --build-arg VITE_API_URL=$VITE_API_URL -f Dockerfile.prod -t $FRONTEND_IMAGE .
    cd ..
    echo -e "${GREEN}✓ 前端镜像构建完成${NC}"
}

# 导出后端镜像
export_backend() {
    echo -e "${BLUE}正在导出后端镜像...${NC}"
    docker save -o $BACKEND_TAR $BACKEND_IMAGE
    echo -e "${GREEN}✓ 后端镜像已导出到 $BACKEND_TAR${NC}"
    ls -lh $BACKEND_TAR
}

# 导出前端镜像
export_frontend() {
    echo -e "${BLUE}正在导出前端镜像...${NC}"
    docker save -o $FRONTEND_TAR $FRONTEND_IMAGE
    echo -e "${GREEN}✓ 前端镜像已导出到 $FRONTEND_TAR${NC}"
    ls -lh $FRONTEND_TAR
}

# 清理镜像
clean_images() {
    echo -e "${YELLOW}正在清理本地镜像...${NC}"
    docker rmi $BACKEND_IMAGE $FRONTEND_IMAGE 2>/dev/null || true
    echo -e "${GREEN}✓ 本地镜像已清理${NC}"
}

# 显示菜单
show_menu() {
    echo ""
    echo "请选择操作："
    echo "1) 检查配置"
    echo "2) 构建后端镜像"
    echo "3) 构建前端镜像"
    echo "4) 构建所有镜像"
    echo "5) 导出后端镜像"
    echo "6) 导出前端镜像"
    echo "7) 导出所有镜像"
    echo "8) 完整流程（构建+导出）"
    echo "9) 清理本地镜像"
    echo "10) 查看镜像列表"
    echo "0) 退出"
    echo ""
}

# 查看镜像
list_images() {
    echo -e "${BLUE}Docker 镜像列表：${NC}"
    docker images | grep tips-jira || echo "未找到 tips-jira 镜像"
}

# 完整流程
full_process() {
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}  开始完整构建和导出流程${NC}"
    echo -e "${GREEN}========================================${NC}"

    check_config
    build_backend
    build_frontend
    export_backend
    export_frontend

    echo ""
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}  构建和导出完成！${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    echo "生成的文件："
    ls -lh *.tar 2>/dev/null || echo "未找到 tar 文件"
    echo ""
    echo "下一步："
    echo "1. 将 .env 配置文件复制一份到服务器"
    echo "2. 将镜像文件上传到服务器："
    echo "   scp $BACKEND_TAR $FRONTEND_TAR user@server:/path/to/destination/"
    echo "3. 在服务器上运行服务器端脚本进行部署"
    echo ""
}

# 主循环
while true; do
    show_menu
    read -p "请输入选项 (0-10): " option

    case $option in
        1) check_config ;;
        2) check_config; build_backend ;;
        3) check_config; build_frontend ;;
        4) check_config; build_backend; build_frontend ;;
        5) export_backend ;;
        6) export_frontend ;;
        7) export_backend; export_frontend ;;
        8) full_process ;;
        9) clean_images ;;
        10) list_images ;;
        0) echo "再见！"; exit 0 ;;
        *) echo -e "${RED}无效选项，请重新选择${NC}" ;;
    esac

    echo ""
    read -p "按 Enter 键继续..."
done
