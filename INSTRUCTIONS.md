# VulnMgr 离线部署包使用说明

## 一、产物清单

| 文件 | 大小 | 说明 |
|---|---|---|
| **`vulnmgr-offline.tar.gz`** | ~293 MB | **完整离线包**（3 个 Docker 镜像 + 源码 + 启动脚本） |
| `vulnmgr-src.tar.gz` | ~193 KB | 仅源码（不含 Docker 镜像） |
| `vulnmgr-backend.tar` | ~19 MB | Go 后端镜像（`aaa-backend:latest`） |
| `vulnmgr-frontend.tar` | ~52 MB | Next.js 前端镜像（`aaa-frontend:latest`） |
| `mysql-8.0.tar` | ~238 MB | MySQL 8.0 基础镜像（`mysql:8.0`） |
| `install.sh` | 1.4 KB | 离线主机一键安装脚本 |

> 主机上**只要装好 Docker（>= 20.10）和 docker compose 插件**，无需联网。

---

## 二、快速部署（推荐）

### 1. 联网机器上打包（已完成）
```bash
cd /opt/aaa
./scripts/export-offline.sh
# 产物在 dist/vulnmgr-offline.tar.gz
```

### 2. 把包拷到离线主机
```bash
# 任意方式：U 盘、scp、sftp、内网文件服务器……
scp dist/vulnmgr-offline.tar.gz user@offline-host:/tmp/
```

### 3. 在离线主机上一键安装
```bash
tar xzf vulnmgr-offline.tar.gz
cd vulnmgr-offline
./install.sh
```

脚本会依次：
1. 检查 docker / docker compose
2. `docker load` 加载 3 个镜像
3. 解压源码到 `vulnmgr/` 目录
4. 若 `.env` 不存在则从 `.env.example` 复制
5. `docker compose up -d` 启动 MySQL + 后端 + 前端
6. 打印各服务状态

### 4. 访问
- 前端：`http://<主机IP>:3000`
- 后端 API：`http://<主机IP>:8080`
- 默认账号：`admin` / `admin123`（**首次登录后请立即修改**）

---

## 三、自定义配置（可选）

编辑 `vulnmgr/.env`：

```bash
# 端口（默认 3000/8080）
APP_PORT=8080
FRONTEND_PORT=3000

# MySQL 密码
MYSQL_ROOT_PASSWORD=rootpass
MYSQL_PASSWORD=vulnpass

# JWT 密钥（**生产环境务必改成 32+ 位随机串**）
JWT_SECRET=change-me-in-production-please-use-a-long-random-string

# 上传文件大小限制（MB）
MAX_UPLOAD_MB=20

# 管理员账号（**首次启动生效**，DB 中已有同名账号则不会覆盖）
ADMIN_USERNAME=admin
ADMIN_PASSWORD=admin123
```

改完配置后重启：
```bash
cd vulnmgr
docker compose down
docker compose up -d
```

---

## 四、CSV 漏洞批量导入

### 模板
参见 `vulnmgr/vulns_template.csv`：

| 字段 | 必填 | 说明 |
|---|---|---|
| `title` | ✓ | 漏洞标题 |
| `severity` |  | `critical` / `high` / `medium` / `low` / `info`（默认 medium） |
| `asset` |  | 资产名称（不存在则该条记录的 asset_id 为空） |
| `description` |  | 描述（支持 Markdown） |
| `poc` |  | POC（支持 Markdown） |
| `solution` |  | 修复方案（支持 Markdown） |
| `cve` |  | CVE 编号 |
| `cwe` |  | CWE 编号 |
| `status` |  | `open` / `fixing` / `fixed` / `verified` / `ignored`（默认 open） |
| `assignee` |  | 指派给（用户名或姓名） |
| `tags` |  | 标签，逗号分隔 |

### 用法
1. 浏览器进入 `http://<主机>:3000`，登录
2. 顶部导航 → **漏洞管理**
3. 右上角 → **表格导入** 按钮
4. 选择 CSV 文件上传
5. 页面提示：`成功 N 条，失败 M 条`；失败详情可在弹窗查看

### 编码
- 自动识别 **UTF-8 BOM / 纯 UTF-8 / GBK / GB18030** 编码
- WPS / Excel 中文 Windows 默认保存为 GBK，无需手动转码
- 建议优先用 **UTF-8**（Excel 另存为「CSV UTF-8 (逗号分隔)」）

---

## 五、剪贴板粘贴图片

录入或编辑漏洞时，**描述 / POC / 修复方案** 三个输入框支持：

- **Ctrl+V** 直接把截图粘进去
- 拖拽图片到输入框
- 点击「上传/粘贴图片」按钮选文件

图片自动上传到后端，并插入到 Markdown 文本中：
```markdown
![pasted-12345.png](/uploads/images/2026/06/xxx.png)
```

输入框下方实时显示已上传图片缩略图，可删除。

---

## 六、常用运维命令

```bash
cd vulnmgr

# 查看运行状态
docker compose ps

# 实时日志
docker compose logs -f
docker compose logs -f backend          # 仅后端
docker compose logs -f --tail=200       # 最近 200 行

# 停止 / 启动
docker compose stop                     # 停止
docker compose start                    # 启动
docker compose down                     # 停止并移除容器（保留数据卷）
docker compose down -v                  # 停止并清空所有数据（**危险**）

# 进入容器调试
docker exec -it vulnmgr-backend sh
docker exec -it vulnmgr-mysql mysql -uroot -prootpass vulnmgr

# 重新加载单个镜像
docker load -i vulnmgr-backend.tar
docker load -i vulnmgr-frontend.tar
docker load -i mysql-8.0.tar

# 升级某个组件（保留数据）
docker load -i vulnmgr-frontend.tar
docker compose up -d --force-recreate frontend
```

---

## 七、升级流程

1. 在能联网的开发机重新打包：`./scripts/export-offline.sh`
2. 拷贝新 `vulnmgr-offline.tar.gz` 到目标机
3. 替换镜像（保留 MySQL 数据卷）：

```bash
# 1. 加载新镜像
docker load -i vulnmgr-frontend.tar
docker load -i vulnmgr-backend.tar

# 2. 替换容器（数据库不动）
cd vulnmgr
docker compose up -d --force-recreate backend frontend
```

> ⚠️ 仅当新版本包含数据库结构变更时，才需要 `docker compose down -v` 清空数据后重启。**默认不要加 -v**。

---

## 八、目录结构

```
vulnmgr-offline/                ← 解压离线包后的目录
├── install.sh                  一键安装脚本
├── vulnmgr-src.tar.gz          源码包
├── vulnmgr-backend.tar         后端镜像
├── vulnmgr-frontend.tar        前端镜像
└── mysql-8.0.tar               MySQL 镜像

vulnmgr/                        ← install.sh 生成的部署目录
├── docker-compose.yml
├── .env                        配置文件（从 .env.example 复制）
├── backend/                    Go 源码
├── frontend/                   Next.js 源码
├── uploads/                    上传/粘贴图片持久化目录（挂载到容器）
└── vulns_template.csv          漏洞导入模板
```

---

## 九、常见问题

### Q1：登录提示"登录失败"
- 浏览器无痕模式打开 `http://<主机>:3000`
- 登录页会显示「后端可达 / 不可达」标签
- 若显示「后端不可达」：
  ```bash
  docker ps | grep vulnmgr     # 看容器是否都 Up
  curl http://localhost:8080/healthz   # 测后端
  docker logs vulnmgr-backend --tail 50  # 看后端日志
  ```

### Q2：忘记 admin 密码
```bash
# 重置 admin 密码为 admin123
docker exec vulnmgr-mysql mysql -uroot -prootpass vulnmgr -e "
UPDATE users SET password = '\$2b\$10\$4yV6u5Y6xkL.zJYsJ5y5YOxKvKvKvKvKvKvKvKvKvKvKvKvKvKvK' 
WHERE username = 'admin';"
```
或更稳的方式：在 MySQL 里直接修改（先生成 bcrypt hash，再 UPDATE）。

### Q3：上传图片失败
- 检查 `uploads/` 目录权限：`chmod -R 777 uploads/`
- 调大 `.env` 的 `MAX_UPLOAD_MB`，重启 backend

### Q4：批量导入失败
- 后端日志：`docker logs vulnmgr-backend --tail 100`
- 错误以 `第 N 行：...` 形式返回到前端弹窗
- 常见：title 为空、CSV 列名拼错、编码异常

### Q5：想换端口
编辑 `vulnmgr/.env`：
```bash
APP_PORT=9080      # 后端端口
```
同时改 `docker-compose.yml` 里的 `ports: "${APP_PORT:-8080}:8080"`，然后重启。

### Q6：完全卸载
```bash
cd vulnmgr
docker compose down -v   # 停止并清空所有数据
cd ..
rm -rf vulnmgr-offline vulnmgr
```

---

## 十、技术信息

- 后端：Go 1.22 + Gin + GORM（单二进制，约 19 MB）
- 前端：Next.js 14 + React 18 + TypeScript + Ant Design 5
- 数据库：MySQL 8.0
- 镜像基线：`golang:1.22-alpine` / `node:20-alpine` / `mysql:8.0`
- 监听端口：3000（前端）/ 8080（后端）/ 3306（MySQL，仅 localhost）
- 默认账号：`admin` / `admin123`
- JWT 有效期：72 小时

---

**版本**：v0.1.0  ·  **构建日期**：见 `dist/vulnmgr-offline.tar.gz` 文件名或镜像 tag
