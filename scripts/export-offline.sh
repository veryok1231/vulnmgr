#!/bin/bash
# 导出 VulnMgr 离线部署包
# 用途：在有网络的机器上构建并打包，离线主机上导入直接使用
set -e

# 切到脚本所在目录（项目根）
cd "$(dirname "$0")/.."
PROJ_DIR="$(pwd)"
OUT_DIR="$PROJ_DIR/dist"
mkdir -p "$OUT_DIR"

echo "=== 1. 导出 Docker 镜像 ==="
docker save -o "$OUT_DIR/vulnmgr-backend.tar"   aaa-backend:latest
docker save -o "$OUT_DIR/vulnmgr-frontend.tar"  aaa-frontend:latest
docker save -o "$OUT_DIR/mysql-8.0.tar"         mysql:8.0

echo "=== 2. 打包源码 + 部署文件 ==="
tar --exclude='./dist' --exclude='./uploads/images/*' --exclude='./uploads/files/*' \
    --exclude='./.git' --exclude='./backend/bin' --exclude='./frontend/node_modules' \
    --exclude='./frontend/.next' --exclude='*/.DS_Store' \
    -czf "$OUT_DIR/vulnmgr-src.tar.gz" \
    backend frontend docker-compose.yml .env.example Makefile README.md \
    scripts vulns_template.csv uploads

echo "=== 3. 生成单文件安装包 ==="
cp scripts/install.sh "$OUT_DIR/install.sh"
chmod +x "$OUT_DIR/install.sh"
[ -f scripts/INSTRUCTIONS.md ] && cp scripts/INSTRUCTIONS.md "$OUT_DIR/INSTRUCTIONS.md"
tar -cf "$OUT_DIR/vulnmgr-offline.tar" -C "$OUT_DIR" \
    vulnmgr-src.tar.gz vulnmgr-backend.tar vulnmgr-frontend.tar mysql-8.0.tar install.sh INSTRUCTIONS.md
gzip -f "$OUT_DIR/vulnmgr-offline.tar"

ls -lh "$OUT_DIR"/

echo ""
echo "=== 完成 ==="
echo "产物: $OUT_DIR/vulnmgr-offline.tar.gz"
echo "离线主机上："
echo "  tar xzf vulnmgr-offline.tar.gz"
echo "  ./install.sh"
