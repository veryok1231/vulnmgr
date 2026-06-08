package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/vulnmgr/vulnmgr/internal/config"
	"github.com/vulnmgr/vulnmgr/internal/db"
	"github.com/vulnmgr/vulnmgr/internal/middleware"
	"github.com/vulnmgr/vulnmgr/internal/model"
	"github.com/vulnmgr/vulnmgr/pkg/auth"
	"github.com/vulnmgr/vulnmgr/pkg/response"
)

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResp struct {
	Token     string   `json:"token"`
	ExpiresAt int64    `json:"expires_at"`
	User      UserView `json:"user"`
}

type UserView struct {
	ID          uint     `json:"id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	DisplayName string   `json:"display_name"`
	Roles       []string `json:"roles"`
}

func Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	var u model.User
	if err := db.DB.Preload("Roles").Where("username = ?", req.Username).First(&u).Error; err != nil {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauth, "账号或密码错误")
		return
	}
	if !u.Active {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauth, "账号已停用")
		return
	}
	if !auth.CheckPassword(u.Password, req.Password) {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauth, "账号或密码错误")
		return
	}
	roleNames := make([]string, 0, len(u.Roles))
	for _, r := range u.Roles {
		roleNames = append(roleNames, r.Name)
	}
	cfg := config.Get()
	tok, err := auth.GenerateToken(cfg.JWT.Secret, cfg.JWT.ExpireHours, u.ID, u.Username, roleNames)
	if err != nil {
		response.ServerError(c, "签发 token 失败")
		return
	}
	now := time.Now()
	db.DB.Model(&u).Update("last_login_at", &now)
	WriteAudit(u.ID, u.Username, "login", "user", u.ID, c.ClientIP(), "登录成功")
	response.OK(c, LoginResp{
		Token:     tok,
		ExpiresAt: now.Add(time.Duration(cfg.JWT.ExpireHours) * time.Hour).Unix(),
		User: UserView{
			ID: u.ID, Username: u.Username, Email: u.Email, DisplayName: u.DisplayName, Roles: roleNames,
		},
	})
}

func Me(c *gin.Context) {
	uid, _ := c.Get(middleware.CtxUserID)
	var u model.User
	if err := db.DB.Preload("Roles").First(&u, uid).Error; err != nil {
		response.NotFound(c, "用户不存在")
		return
	}
	roleNames := make([]string, 0, len(u.Roles))
	for _, r := range u.Roles {
		roleNames = append(roleNames, r.Name)
	}
	response.OK(c, UserView{
		ID: u.ID, Username: u.Username, Email: u.Email, DisplayName: u.DisplayName, Roles: roleNames,
	})
}
