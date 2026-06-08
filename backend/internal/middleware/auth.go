package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vulnmgr/vulnmgr/internal/config"
	"github.com/vulnmgr/vulnmgr/pkg/auth"
	"github.com/vulnmgr/vulnmgr/pkg/response"
)

// CtxKey 常量
const (
	CtxUserID   = "uid"
	CtxUsername = "uname"
	CtxRoles    = "roles"
	CtxPerms    = "perms"
)

// Auth 鉴权中间件，解析 JWT 注入上下文
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		token := ""
		if strings.HasPrefix(authHeader, "Bearer ") {
			token = strings.TrimPrefix(authHeader, "Bearer ")
		} else {
			token = c.Query("token")
		}
		if token == "" {
			response.Unauthorized(c, "缺少 token")
			c.Abort()
			return
		}
		cfg := config.Get()
		claims, err := auth.ParseToken(cfg.JWT.Secret, token)
		if err != nil {
			response.Unauthorized(c, "token 无效或已过期")
			c.Abort()
			return
		}
		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxUsername, claims.Username)
		// roles 已在 token 里，需要时 handler 自行查询 permissions
		var perms []string
		for _, r := range claims.Roles {
			perms = append(perms, r)
		}
		c.Set(CtxRoles, claims.Roles)
		c.Set(CtxPerms, perms)
		c.Next()
	}
}

// RequirePerm 权限码校验
func RequirePerm(perm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		v, _ := c.Get(CtxRoles)
		roles, _ := v.([]string)
		for _, r := range roles {
			if r == "super_admin" {
				c.Next()
				return
			}
			if r == perm {
				c.Next()
				return
			}
		}
		// 简化：这里用角色名粗粒度控制；更精细的可在 handler 内判定
		response.Forbidden(c, "需要权限："+perm)
		c.Abort()
	}
}
