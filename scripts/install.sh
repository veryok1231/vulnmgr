#!/bin/bash
# VulnMgr 离线安装脚本
# 假设已经：tar xzf vulnmgr-offline.tar.gz && cd vulnmgr-offline
set -e

# 兼容 docker-compose v1 与 v2
if docker compose version >/dev/null 2>&1; then
  DC="docker compose"
elif command -v docker-compose >/dev/null 2>&1; then
  DC="docker-compose"
else
  echo "未检测到 docker compose，请先安装 Docker 与 docker compose"
  exit 1
fi

echo "=== 1. 加载 Docker 镜像 ==="
test -f vulnmgr-backend.tar  && docker load -i vulnmgr-backend.tar
test -f vulnmgr-frontend.tar && docker load -i vulnmgr-frontend.tar
# mysql 是可选导入；离线主机若已有 mysql:8.0 可跳过
if ! docker images --format '{{.Repository}}:{{.Tag}}' | grep -q '^mysql:8.0$'; then
  test -f mysql-8.0.tar && docker load -i mysql-8.0.tar
fi

echo "=== 2. 解压源码 ==="
mkdir -p vulnmgr
tar xzf vulnmgr-src.tar.gz -C vulnmgr

echo "=== 3. 初始化 .env ==="
cd vulnmgr
if [ ! -f .env ]; then
  cp .env.example .env
  echo "已生成 .env（如需修改密码等请编辑后再次启动）"
fi

echo "=== 4. 启动 ==="
$DC up -d
$DC ps

echo ""
echo "=== 安装完成 ==="
echo "前端： http://<主机IP>:3000"
echo "后端： http://<主机IP>:8080"
echo "默认账号：admin / admin123 （首次登录后请立即修改密码）"
echo ""
echo "查看日志：cd vulnmgr && $DC logs -f"
echo "停止服务：cd vulnmgr && $DC down"
