# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-06-08

### Added
- 漏洞全生命周期管理（CRUD、状态流转、批量导入、剪贴板粘贴图片）
- 资产 & 组件管理（CRUD、CSV 导入、按名自动创建/关联）
- 用户 / 角色 / RBAC 权限管理（4 内置角色）
- 仪表盘（严重度/状态/总数统计）
- 审计日志
- JWT 鉴权 + bcrypt 密码
- 离线 Docker 部署包（`scripts/export-offline.sh` + `scripts/install.sh`）
- GBK / UTF-8 / GB18030 编码自动识别
- 健康检查 + 后端探活
- 响应头 `Cache-Control: no-cache`（部署后立即生效）

### Tech
- 后端：Go 1.22 + Gin + GORM（单二进制 ~19 MB）
- 前端：Next.js 14 (App Router) + React 18 + TypeScript + Ant Design 5
- 数据库：MySQL 8
- CI：GitHub Actions（Go + Node + Docker）
