package model

import (
	"time"

	"gorm.io/gorm"
)

// 基础模型
type Base struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// 角色
type Role struct {
	Base
	Name        string       `gorm:"uniqueIndex;size:64" json:"name"`        // e.g. super_admin
	DisplayName string       `gorm:"size:128" json:"display_name"`           // 展示名
	Description string       `gorm:"size:255" json:"description"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
}

// 权限
type Permission struct {
	Base
	Code        string `gorm:"uniqueIndex;size:64" json:"code"` // e.g. vuln:read
	Description string `gorm:"size:255" json:"description"`
}

// 用户
type User struct {
	Base
	Username     string `gorm:"uniqueIndex;size:64" json:"username"`
	Password     string `gorm:"size:255" json:"-"`
	Email        string `gorm:"size:128" json:"email"`
	DisplayName  string `gorm:"size:128" json:"display_name"`
	Active       bool   `gorm:"default:true" json:"active"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
	Roles        []Role `gorm:"many2many:user_roles;" json:"roles,omitempty"`
}

// 资产
type Asset struct {
	Base
	Name        string `gorm:"size:128;index" json:"name"`         // 资产名
	Type        string `gorm:"size:32;index" json:"type"`          // host/domain/web/app/db/iot/other
	IP          string `gorm:"size:64;index" json:"ip"`
	URL         string `gorm:"size:255" json:"url"`
	Owner       string `gorm:"size:64" json:"owner"`               // 负责人
	Department  string `gorm:"size:64" json:"department"`
	Environment string `gorm:"size:32" json:"environment"`         // dev/staging/prod
	Tags        string `gorm:"size:512" json:"tags"`               // 逗号分隔
	Description string `gorm:"type:text" json:"description"`
	Components  []Component `gorm:"foreignKey:AssetID" json:"components,omitempty"`
}

// 资产组件
type Component struct {
	Base
	AssetID uint   `gorm:"index" json:"asset_id"`
	Name    string `gorm:"size:128;index" json:"name"`
	Version string `gorm:"size:64" json:"version"`
	Vendor  string `gorm:"size:128" json:"vendor"`
	CPE     string `gorm:"size:255" json:"cpe"`
	Source  string `gorm:"size:64" json:"source"` // 手动/扫描器名
}

// 漏洞
type Vulnerability struct {
	Base
	AssetID      uint   `gorm:"index" json:"asset_id"`
	Title        string `gorm:"size:255;index" json:"title"`
	Severity     string `gorm:"size:16;index" json:"severity"`        // critical/high/medium/low/info
	CVSS         float64 `json:"cvss"`
	CVE          string `gorm:"size:32;index" json:"cve"`
	CWE          string `gorm:"size:32" json:"cwe"`
	Status       string `gorm:"size:32;index" json:"status"`         // open/fixing/fixed/verified/ignored
	Description  string `gorm:"type:longtext" json:"description"`    // markdown
	POC          string `gorm:"type:longtext" json:"poc"`            // markdown
	Solution     string `gorm:"type:longtext" json:"solution"`       // markdown
	ReporterID   uint   `gorm:"index" json:"reporter_id"`
	ReporterName string `gorm:"size:64" json:"reporter_name"`
	AssigneeID   uint   `gorm:"index" json:"assignee_id"`
	AssigneeName string `gorm:"size:64" json:"assignee_name"`
	DueDate      *time.Time `json:"due_date,omitempty"`
	Tags         string `gorm:"size:512" json:"tags"`
	Attachments  []Attachment `gorm:"foreignKey:VulnID" json:"attachments,omitempty"`
}

// 附件（按漏洞关联）
type Attachment struct {
	Base
	VulnID *uint  `gorm:"index" json:"vuln_id"`
	Name   string `gorm:"size:255" json:"name"`
	URL    string `gorm:"size:512" json:"url"`
	Mime   string `gorm:"size:128" json:"mime"`
	Size   int64  `json:"size"`
	Kind   string `gorm:"size:32" json:"kind"` // image/file
}

// 审计日志
type AuditLog struct {
	Base
	UserID   uint   `gorm:"index" json:"user_id"`
	Username string `gorm:"size:64" json:"username"`
	Action   string `gorm:"size:64" json:"action"`
	Resource string `gorm:"size:64" json:"resource"`
	ResourceID uint `json:"resource_id"`
	Detail   string `gorm:"type:text" json:"detail"`
	IP       string `gorm:"size:64" json:"ip"`
}
