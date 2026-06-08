package handler

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vulnmgr/vulnmgr/internal/db"
	"github.com/vulnmgr/vulnmgr/internal/middleware"
	"github.com/vulnmgr/vulnmgr/internal/model"
	"github.com/vulnmgr/vulnmgr/pkg/auth"
	"github.com/vulnmgr/vulnmgr/pkg/response"
)

type UserCreateReq struct {
	Username    string   `json:"username" binding:"required"`
	Password    string   `json:"password" binding:"required,min=6"`
	Email       string   `json:"email"`
	DisplayName string   `json:"display_name"`
	Active      *bool    `json:"active"`
	RoleIDs     []uint   `json:"role_ids"`
}

type UserUpdateReq struct {
	Email       string  `json:"email"`
	DisplayName string  `json:"display_name"`
	Active      *bool   `json:"active"`
	Password    string  `json:"password"`
	RoleIDs     []uint  `json:"role_ids"`
}

func userToView(u *model.User) UserView {
	roles := make([]string, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, r.Name)
	}
	return UserView{
		ID: u.ID, Username: u.Username, Email: u.Email, DisplayName: u.DisplayName, Roles: roles,
	}
}

func ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	kw := strings.TrimSpace(c.Query("q"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 10
	}

	q := db.DB.Model(&model.User{})
	if kw != "" {
		like := "%" + kw + "%"
		q = q.Where("username LIKE ? OR email LIKE ? OR display_name LIKE ?", like, like, like)
	}
	var total int64
	q.Count(&total)

	var users []model.User
	if err := q.Preload("Roles").Order("id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&users).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	views := make([]UserView, 0, len(users))
	for i := range users {
		views = append(views, userToView(&users[i]))
	}
	response.OK(c, gin.H{"list": views, "total": total, "page": page, "page_size": pageSize})
}

func CreateUser(c *gin.Context) {
	var req UserCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	hashed, err := auth.HashPassword(req.Password)
	if err != nil {
		response.ServerError(c, "密码处理失败")
		return
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	u := model.User{
		Username: req.Username, Password: hashed, Email: req.Email,
		DisplayName: req.DisplayName, Active: active,
	}
	if err := db.DB.Create(&u).Error; err != nil {
		response.BadRequest(c, "创建失败："+err.Error())
		return
	}
	if len(req.RoleIDs) > 0 {
		var roles []model.Role
		db.DB.Where("id IN ?", req.RoleIDs).Find(&roles)
		db.DB.Model(&u).Association("Roles").Replace(roles)
	}
	db.DB.Preload("Roles").First(&u, u.ID)
	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)
	WriteAudit(toUint(uid), toString(uname), "create", "user", u.ID, c.ClientIP(), "创建用户 "+u.Username)
	response.OK(c, userToView(&u))
}

func UpdateUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var u model.User
	if err := db.DB.First(&u, id).Error; err != nil {
		response.NotFound(c, "用户不存在")
		return
	}
	var req UserUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if req.Email != "" {
		u.Email = req.Email
	}
	if req.DisplayName != "" {
		u.DisplayName = req.DisplayName
	}
	if req.Active != nil {
		u.Active = *req.Active
	}
	if req.Password != "" {
		h, _ := auth.HashPassword(req.Password)
		u.Password = h
	}
	if err := db.DB.Save(&u).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	if req.RoleIDs != nil {
		var roles []model.Role
		db.DB.Where("id IN ?", req.RoleIDs).Find(&roles)
		db.DB.Model(&u).Association("Roles").Replace(roles)
	}
	db.DB.Preload("Roles").First(&u, u.ID)
	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)
	WriteAudit(toUint(uid), toString(uname), "update", "user", u.ID, c.ClientIP(), "更新用户 "+u.Username)
	response.OK(c, userToView(&u))
}

func DeleteUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := db.DB.Delete(&model.User{}, id).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)
	WriteAudit(toUint(uid), toString(uname), "delete", "user", uint(id), c.ClientIP(), "删除用户")
	response.OKMsg(c, "已删除", nil)
}

func toUint(v interface{}) uint {
	switch x := v.(type) {
	case uint:
		return x
	case int:
		return uint(x)
	case int64:
		return uint(x)
	}
	return 0
}

func toString(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
