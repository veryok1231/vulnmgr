#!/bin/sh
set -e

# 等待 MySQL 就绪
if [ -n "$DB_HOST" ]; then
  echo "等待 MySQL $DB_HOST:${DB_PORT:-3306} ..."
  for i in $(seq 1 60); do
    if nc -z "$DB_HOST" "${DB_PORT:-3306}" 2>/dev/null; then
      echo "MySQL 已就绪"
      break
    fi
    sleep 2
  done
fi

# 启动服务
exec /app/server
