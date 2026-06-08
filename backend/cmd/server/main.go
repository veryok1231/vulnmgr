package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/vulnmgr/vulnmgr/internal/config"
	"github.com/vulnmgr/vulnmgr/internal/db"
	"github.com/vulnmgr/vulnmgr/internal/model"
	"github.com/vulnmgr/vulnmgr/internal/router"
	"github.com/vulnmgr/vulnmgr/pkg/auth"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if err := db.Init(cfg); err != nil {
		log.Fatalf("init db: %v", err)
	}
	// 种子默认角色与管理员
	seedDefaults(cfg)

	if cfg.App.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := router.New()
	addr := ":" + cfg.App.Port
	log.Printf("VulnMgr backend listening on %s (mode=%s)", addr, cfg.App.Mode)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func seedDefaults(cfg *config.AppConfig) {
	// 角色
	roles := []struct {
		Name, Display, Desc string
	}{
		{"super_admin", "超级管理员", "全部权限"},
		{"security_engineer", "安全工程师", "录入/派发/复测/验证漏洞"},
		{"developer", "研发工程师", "修复漏洞、更新状态"},
		{"viewer", "浏览者", "只读"},
	}
	roleByName := map[string]model.Role{}
	for _, r := range roles {
		var role model.Role
		if err := db.DB.Where("name = ?", r.Name).First(&role).Error; err != nil {
			role = model.Role{Name: r.Name, DisplayName: r.Display, Description: r.Desc}
			db.DB.Create(&role)
		}
		roleByName[r.Name] = role
	}

	// 权限（演示用，可后续在管理界面维护）
	perms := []struct{ Code, Desc string }{
		{"vuln:read", "查看漏洞"},
		{"vuln:write", "录入/编辑漏洞"},
		{"vuln:assign", "派发漏洞"},
		{"vuln:verify", "复测/验证"},
		{"asset:read", "查看资产"},
		{"asset:write", "管理资产"},
		{"user:manage", "用户/角色管理"},
	}
	permByCode := map[string]model.Permission{}
	for _, p := range perms {
		var pm model.Permission
		if err := db.DB.Where("code = ?", p.Code).First(&pm).Error; err != nil {
			pm = model.Permission{Code: p.Code, Description: p.Desc}
			db.DB.Create(&pm)
		}
		permByCode[p.Code] = pm
	}

	// 角色权限绑定：super_admin 全部，其他演示简化
	allPerms := make([]model.Permission, 0, len(permByCode))
	for _, p := range permByCode {
		allPerms = append(allPerms, p)
	}
	if r, ok := roleByName["super_admin"]; ok {
		db.DB.Model(&r).Association("Permissions").Replace(allPerms)
	}
	if r, ok := roleByName["security_engineer"]; ok {
		pp := []model.Permission{
			permByCode["vuln:read"], permByCode["vuln:write"], permByCode["vuln:assign"], permByCode["vuln:verify"],
			permByCode["asset:read"], permByCode["asset:write"],
		}
		db.DB.Model(&r).Association("Permissions").Replace(pp)
	}
	if r, ok := roleByName["developer"]; ok {
		db.DB.Model(&r).Association("Permissions").Replace([]model.Permission{
			permByCode["vuln:read"], permByCode["asset:read"],
		})
	}
	if r, ok := roleByName["viewer"]; ok {
		db.DB.Model(&r).Association("Permissions").Replace([]model.Permission{
			permByCode["vuln:read"], permByCode["asset:read"],
		})
	}

	// 默认管理员
	var admin model.User
	if err := db.DB.Where("username = ?", cfg.Admin.Username).First(&admin).Error; err != nil {
		hash, _ := auth.HashPassword(cfg.Admin.Password)
		admin = model.User{
			Username: cfg.Admin.Username, Password: hash, Email: cfg.Admin.Email,
			DisplayName: "Administrator", Active: true,
		}
		db.DB.Create(&admin)
		db.DB.Model(&admin).Association("Roles").Replace([]model.Role{roleByName["super_admin"]})
		fmt.Printf("[seed] default admin: %s / %s\n", cfg.Admin.Username, cfg.Admin.Password)
	}
}
