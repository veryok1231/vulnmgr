package router

import (
	"github.com/gin-gonic/gin"
	"github.com/vulnmgr/vulnmgr/internal/handler"
	"github.com/vulnmgr/vulnmgr/internal/middleware"
)

func New() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())
	r.Use(middleware.AccessLog())

	// 健康检查
	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"ok": true}) })

	// 静态文件 - 上传的图片
	r.Static("/uploads", "./uploads")

	api := r.Group("/api")

	// 公开接口
	api.POST("/auth/login", handler.Login)

	// 鉴权接口
	authed := api.Group("")
	authed.Use(middleware.Auth())

	authed.GET("/auth/me", handler.Me)
	authed.POST("/auth/logout", func(c *gin.Context) { c.JSON(200, gin.H{"ok": true}) })

	// 用户
	authed.GET("/users", handler.ListUsers)
	authed.POST("/users", handler.CreateUser)
	authed.PUT("/users/:id", handler.UpdateUser)
	authed.DELETE("/users/:id", handler.DeleteUser)

	// 角色 / 权限
	authed.GET("/roles", handler.ListRoles)
	authed.POST("/roles", handler.CreateRole)
	authed.PUT("/roles/:id", handler.UpdateRole)
	authed.DELETE("/roles/:id", handler.DeleteRole)
	authed.GET("/permissions", handler.ListPermissions)

	// 资产
	authed.GET("/assets", handler.ListAssets)
	authed.GET("/assets/:id", handler.GetAsset)
	authed.POST("/assets", handler.CreateAsset)
	authed.PUT("/assets/:id", handler.UpdateAsset)
	authed.DELETE("/assets/:id", handler.DeleteAsset)
	authed.POST("/assets/import", handler.ImportAssets)

	// 组件
	authed.GET("/components", handler.ListComponents)
	authed.POST("/components", handler.CreateComponent)
	authed.PUT("/components/:id", handler.UpdateComponent)
	authed.DELETE("/components/:id", handler.DeleteComponent)
	authed.POST("/components/import", handler.ImportComponents)

	// 漏洞
	authed.GET("/vulns", handler.ListVulns)
	authed.GET("/vulns/export", handler.ExportVulnsCSV)
	authed.GET("/vulns/:id", handler.GetVuln)
	authed.POST("/vulns", handler.CreateVuln)
	authed.PUT("/vulns/:id", handler.UpdateVuln)
	authed.DELETE("/vulns/:id", handler.DeleteVuln)
	authed.POST("/vulns/import", handler.ImportVulns)
	authed.POST("/vulns/:id/attachments", handler.AttachToVuln)

	// 上传
	authed.POST("/uploads", handler.UploadImage)
	authed.POST("/uploads/image", handler.UploadImage)

	// 仪表盘
	authed.GET("/dashboard/stats", handler.DashboardStats)

	// 审计
	authed.GET("/audit-logs", handler.ListAuditLogs)

	return r
}
