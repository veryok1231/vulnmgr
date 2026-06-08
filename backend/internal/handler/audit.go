package handler

import (
	"github.com/vulnmgr/vulnmgr/internal/db"
	"github.com/vulnmgr/vulnmgr/internal/model"
)

// WriteAudit 写审计日志
func WriteAudit(uid uint, uname, action, resource string, rid uint, ip, detail string) {
	db.DB.Create(&model.AuditLog{
		UserID: uid, Username: uname, Action: action, Resource: resource,
		ResourceID: rid, IP: ip, Detail: detail,
	})
}
