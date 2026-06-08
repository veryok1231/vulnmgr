# VulnMgr — 漏洞与资产管理平台

[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go)](https://golang.org)
[![Next.js](https://img.shields.io/badge/Next.js-14-000?logo=next.js)](https://nextjs.org)
[![MySQL](https://img.shields.io/badge/MySQL-8.0-4479A1?logo=mysql)](https://www.mysql.com)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker)](https://www.docker.com)
[![License](https://img.shields.io/badge/license-MIT-green)]()

一站式的漏洞 + 资产/组件 + 用户/角色管理平台。自包含、可离线部署、开箱即用。

> **核心亮点**：录入漏洞时**自动创建/关联资产** · **表格批量导入**（漏洞/资产/组件）· **剪贴板粘贴图片**到漏洞描述 · 一键打包成 **离线 Docker 镜像**用于内网部署

---

## ✨ 核心功能

### 漏洞管理
- 完整生命周期：发现 → 派发 → 修复 → 复测 → 验证
- 表单录入：**输入资产名自动创建/关联**（再也不用先建资产再建漏洞）
- 行内编辑 + 状态流转按钮
- **CSV 批量导入**（自动识别 UTF-8 / GBK / GB18030 编码）
- **剪贴板粘贴图片**到描述 / POC / 修复方案（Ctrl+V 即可）
- CSV 导出、Markdown 渲染

### 资产 & 组件
- 资产 CRUD：主机 / 域名 / Web / 应用 / DB / IoT
- 组件管理：中间件、依赖、版本、CPE、来源
- **资产 CSV 批量导入**、**组件 CSV 批量导入**（导入组件时资产不存在会自动创建）
- 资产详情抽屉：同时展示**该资产下的所有组件 + 所有漏洞**

### 用户 & 权限
- 4 个内置角色：超管 / 安全工程师 / 研发 / 浏览者
- 角色-权限多对多（可在管理界面调整）
- 用户 CRUD、密码 bcrypt
- **审计日志**：所有写操作留痕（who/when/where/what）

### 联动
- 漏洞 → 资产：按名自动创建/关联
- 资产详情 → 组件列表 + 漏洞列表
- 漏洞详情 → 跳转到所属资产
- 任意输入框：`Ctrl+V` 直接贴图

---

## 🖼️ 界面截图占位

> 部署后访问 `http://<host>:3000`，登录 `admin/admin123` 即可

---

## 🏗️ 技术栈

| 层 | 选型 | 备注 |
|---|---|---|
| 后端 | Go 1.22 + Gin + GORM | 单二进制，~19 MB 镜像 |
| 前端 | Next.js 14 (App Router) + React 18 + TypeScript | SSR + 客户端组件 |
| UI | Ant Design 5 | 中文友好，企业级组件 |
| 数据库 | MySQL 8.0 | utf8mb4 |
| 鉴权 | JWT (HS256) + 自研 RBAC | 72h 默认 |
| 文件 | 本地 `/uploads` | 可平滑迁移到 OSS |
| 部署 | Docker Compose | 3 个容器，1 个 volume |

---

## 🚀 快速启动

### 方式一：在线部署（推荐有网环境）

```bash
git clone <repo-url>
cd vulnmgr
cp .env.example .env
docker compose up -d
```

启动后：
- 前端：<http://localhost:3000>
- 后端 API：<http://localhost:8080>
- 默认账号：`admin` / `admin123`

### 方式二：离线部署（内网/隔离环境）

适用场景：目标主机**完全不能联网**，但开发机可以联网打包。

**1. 在联网机器上打包：**
```bash
cd vulnmgr
./scripts/export-offline.sh
# 产物：dist/vulnmgr-offline.tar.gz （约 293 MB）
```

**2. 把包拷贝到目标主机：**
```bash
scp dist/vulnmgr-offline.tar.gz user@<offline-host>:/tmp/
```

**3. 在目标主机上一键安装：**
```bash
tar xzf vulnmgr-offline.tar.gz
cd vulnmgr-offline
./install.sh
```

`install.sh` 会自动：
1. 检测 Docker 环境
2. `docker load` 加载 3 个镜像（后端 / 前端 / MySQL）
3. 解压源码 → `vulnmgr/`
4. 若无 `.env` 则从 `.env.example` 复制
5. `docker compose up -d` 启动全栈

**4. 访问：** `http://<主机IP>:3000`

---

## 🛠️ 本地开发

### 后端
```bash
cd backend
go mod tidy
go run cmd/server/main.go
# 监听 :8080，默认 admin/admin123
```

### 前端
```bash
cd frontend
npm install
npm run dev
# 监听 :3000，API 自动代理到 :8080
```

### 数据库（本地开发建议用 SQLite）
编辑 `backend/configs/config.yaml`：
```yaml
database:
  driver: sqlite
  sqlite_path: ./data.db
```

---

## 📂 目录结构

```
vulnmgr/
├── backend/                 # Go API
│   ├── cmd/
│   │   ├── server/          # 主入口
│   │   └── seed/            # 种子数据
│   ├── internal/
│   │   ├── config/          # viper 配置
│   │   ├── db/              # GORM 初始化
│   │   ├── model/           # User/Role/Asset/Component/Vuln
│   │   ├── handler/         # HTTP handler（含 CSV 导入、编码识别）
│   │   ├── middleware/      # Auth / CORS / RBAC
│   │   └── router/
│   ├── pkg/                 # JWT/Response/Utils
│   ├── configs/config.yaml
│   ├── go.mod
│   └── Dockerfile
├── frontend/                # Next.js
│   ├── app/
│   │   ├── (main)/          # 路由组：带侧边栏的已登录页面
│   │   │   ├── dashboard/
│   │   │   ├── vulns/       # 漏洞管理（重点）
│   │   │   ├── assets/      # 资产管理（含详情抽屉）
│   │   │   ├── components/
│   │   │   └── admin/       # 用户/角色/审计
│   │   ├── login/
│   │   ├── layout.tsx
│   │   └── page.tsx
│   ├── components/
│   │   ├── AppShell.tsx
│   │   └── PasteImageEditor.tsx  # 剪贴板粘贴图片
│   ├── lib/api.ts
│   ├── next.config.js       # 含 /api → backend 代理
│   └── Dockerfile
├── scripts/
│   ├── export-offline.sh    # 联网机器打包
│   ├── install.sh           # 离线主机安装
│   ├── INSTRUCTIONS.md      # 详细部署说明
│   └── entrypoint.sh
├── uploads/                 # 上传/粘贴图片持久化
├── docker-compose.yml
├── .env.example
├── Makefile
└── README.md
```

---

## 🧩 核心交互

### 录入漏洞（自动关联资产）
1. 顶部 → **漏洞管理** → **新增漏洞**
2. 在"资产名称"输入框里：
   - 已有资产名 → 自动关联（带下拉建议）
   - 新名 → 后端自动创建（type 默认为 other）
3. 描述 / POC / 修复方案框支持 **Ctrl+V 粘贴图片**
4. 保存

### 资产详情
1. 资产列表 → 点资产名 → 详情抽屉
2. 两个 Tab：
   - **组件**：该资产的所有中间件/依赖
   - **漏洞**：该资产的所有漏洞，可点击跳到漏洞列表

### 批量导入
1. 漏洞 / 资产 / 组件三个页面都有「批量导入」按钮
2. 上传 CSV 即可
3. 字段说明和模板在弹窗里都有

### 表格模板

**漏洞 CSV**：
```csv
title,severity,asset,description,poc,solution,cve,cwe,status,assignee,tags
SQL注入,high,Web-Prod-01,登录 username 未过滤,admin' or '1'='1,预编译 SQL,CVE-2024-1,CWE-89,open,zhangsan,OWASP
```

**资产 CSV**：
```csv
name,type,ip,url,owner,department,environment,tags,description
Web-Prod-01,web,10.0.1.10,https://example.com,zhangsan,研发,prod,核心,主站
```

**组件 CSV**：
```csv
asset,name,version,vendor,cpe,source
Web-Prod-01,nginx,1.24.0,F5,cpe:/a:f5:nginx,扫描器A
```

---

## 🔐 角色与权限

| 角色 | 权限 |
|---|---|
| `super_admin` | 全部 |
| `security_engineer` | 漏洞/资产 录入、派发、复测、验证 |
| `developer` | 修复、状态更新 |
| `viewer` | 只读 |

可在 **管理 → 角色权限** 中调整角色关联的权限码（如 `vuln:write`、`asset:read`）。

---

## 🔌 API 速查

```
# 认证
POST   /api/auth/login
GET    /api/auth/me

# 漏洞
GET    /api/vulns?q=&severity=&status=&asset_id=
POST   /api/vulns                          # 支持 asset_name 自动建
PUT    /api/vulns/:id
DELETE /api/vulns/:id
POST   /api/vulns/import                   # CSV
GET    /api/vulns/export                   # CSV
POST   /api/vulns/:id/attachments

# 资产
GET    /api/assets?q=&type=&environment=
GET    /api/assets/:id                     # 返回 {asset, components, vulnerabilities}
POST   /api/assets
PUT    /api/assets/:id
DELETE /api/assets/:id
POST   /api/assets/import                  # CSV

# 组件
GET    /api/components?asset_id=
POST   /api/components                     # 支持 asset_name
PUT    /api/components/:id
DELETE /api/components/:id
POST   /api/components/import              # CSV

# 用户 / 角色 / 权限
GET    /api/users
POST   /api/users
PUT    /api/users/:id
DELETE /api/users/:id

GET    /api/roles
POST   /api/roles
PUT    /api/roles/:id
DELETE /api/roles/:id

GET    /api/permissions

# 仪表盘
GET    /api/dashboard/stats

# 上传
POST   /api/uploads                        # 剪贴板/文件

# 审计
GET    /api/audit-logs
```

---

## ⚙️ 配置项

编辑 `.env`（与 `docker-compose.yml` 同级）：

```bash
# MySQL
MYSQL_ROOT_PASSWORD=rootpass
MYSQL_PASSWORD=vulnpass

# Backend
APP_PORT=8080
JWT_SECRET=change-me-in-production-please-use-a-long-random-string
JWT_EXPIRE_HOURS=72
UPLOAD_DIR=/app/uploads
MAX_UPLOAD_MB=20

# Frontend
NEXT_PUBLIC_API_BASE=http://localhost:8080/api
API_TARGET=http://backend:8080
```

改完配置后：
```bash
docker compose down
docker compose up -d
```

---

## 🔄 升级流程

```bash
# 1. 加载新镜像
docker load -i vulnmgr-frontend.tar
docker load -i vulnmgr-backend.tar

# 2. 替换容器（保留 MySQL 数据卷）
cd vulnmgr
docker compose up -d --force-recreate backend frontend
```

> 只有**数据库结构变更**时，才需要 `docker compose down -v` 清空数据后重启。默认**不要加 -v**。

---

## 🐛 常见问题

| 问题 | 排查 |
|---|---|
| 登录失败 | 浏览器无痕模式；登录页会显示「后端可达/不可达」标签 |
| 忘记 admin 密码 | 见 `INSTRUCTIONS.md` 的 Q2 |
| 表格导入失败 | 看后端日志 `docker logs vulnmgr-backend`；返回的错误带行号 |
| 剪贴板粘贴不生效 | 必须点击输入框聚焦后再 Ctrl+V；浏览器需支持 Clipboard API |
| 上传文件太大 | 调整 `.env` 的 `MAX_UPLOAD_MB` 并重启 backend |
| 跨机访问 | 前端 `baseURL` 已用相对路径 `/api`，通过 Next.js 代理走 3000 → 8080 |
| 完全卸载 | `cd vulnmgr && docker compose down -v` |

---

## 🛣️ Roadmap

- [ ] 漏洞模板（标准化录入）
- [ ] 通知（邮件 / 钉钉 / 飞书）
- [ ] 报告导出（PDF / Word）
- [ ] 扫描器对接（AWVS / Nessus / Nuclei）
- [ ] 资产自动发现
- [ ] 工单流程

---

## 📜 License

MIT
