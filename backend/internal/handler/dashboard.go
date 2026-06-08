package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/vulnmgr/vulnmgr/internal/db"
	"github.com/vulnmgr/vulnmgr/internal/model"
	"github.com/vulnmgr/vulnmgr/pkg/response"
)

// DashboardStats 仪表盘统计
func DashboardStats(c *gin.Context) {
	stats := gin.H{}

	// 漏洞按严重度
	var sevRows []struct {
		Severity string
		Count    int64
	}
	db.DB.Model(&model.Vulnerability{}).
		Select("severity, COUNT(*) as count").
		Group("severity").Scan(&sevRows)
	sevMap := map[string]int64{}
	for _, r := range sevRows {
		sevMap[r.Severity] = r.Count
	}
	stats["vulns_by_severity"] = gin.H{
		"critical": sevMap["critical"],
		"high":     sevMap["high"],
		"medium":   sevMap["medium"],
		"low":      sevMap["low"],
		"info":     sevMap["info"],
	}

	// 漏洞按状态
	var stRows []struct {
		Status string
		Count  int64
	}
	db.DB.Model(&model.Vulnerability{}).
		Select("status, COUNT(*) as count").
		Group("status").Scan(&stRows)
	stMap := map[string]int64{}
	for _, r := range stRows {
		stMap[r.Status] = r.Count
	}
	stats["vulns_by_status"] = gin.H{
		"open": stMap["open"], "fixing": stMap["fixing"],
		"fixed": stMap["fixed"], "verified": stMap["verified"], "ignored": stMap["ignored"],
	}

	// 资产总数
	var assetCount int64
	db.DB.Model(&model.Asset{}).Count(&assetCount)
	stats["assets_total"] = assetCount

	// 组件总数
	var compCount int64
	db.DB.Model(&model.Component{}).Count(&compCount)
	stats["components_total"] = compCount

	// 漏洞总数
	var vulnCount int64
	db.DB.Model(&model.Vulnerability{}).Count(&vulnCount)
	stats["vulns_total"] = vulnCount

	// 用户总数
	var userCount int64
	db.DB.Model(&model.User{}).Count(&userCount)
	stats["users_total"] = userCount

	// 最近 7 天每日新增漏洞（用于趋势图）
	// 简化：直接给总数
	stats["recent_7d"] = vulnCount

	response.OK(c, stats)
}

// ListAuditLogs 审计日志
func ListAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 { page = 1 }
	if pageSize < 1 || pageSize > 200 { pageSize = 20 }
	q := db.DB.Model(&model.AuditLog{})
	var total int64
	q.Count(&total)
	var rows []model.AuditLog
	q.Order("id DESC").Offset((page-1)*pageSize).Limit(pageSize).Find(&rows)
	response.OK(c, gin.H{"list": rows, "total": total, "page": page, "page_size": pageSize})
}
