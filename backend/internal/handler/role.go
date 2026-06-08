package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/vulnmgr/vulnmgr/internal/db"
	"github.com/vulnmgr/vulnmgr/internal/model"
	"github.com/vulnmgr/vulnmgr/pkg/response"
)

type RoleReq struct {
	Name          string `json:"name" binding:"required"`
	DisplayName   string `json:"display_name"`
	Description   string `json:"description"`
	PermissionIDs []uint `json:"permission_ids"`
}

func ListRoles(c *gin.Context) {
	var roles []model.Role
	if err := db.DB.Preload("Permissions").Order("id ASC").Find(&roles).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, roles)
}

func CreateRole(c *gin.Context) {
	var req RoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	r := model.Role{Name: req.Name, DisplayName: req.DisplayName, Description: req.Description}
	if err := db.DB.Create(&r).Error; err != nil {
		response.BadRequest(c, "创建失败："+err.Error())
		return
	}
	if len(req.PermissionIDs) > 0 {
		var perms []model.Permission
		db.DB.Where("id IN ?", req.PermissionIDs).Find(&perms)
		db.DB.Model(&r).Association("Permissions").Replace(perms)
	}
	db.DB.Preload("Permissions").First(&r, r.ID)
	response.OK(c, r)
}

func UpdateRole(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var r model.Role
	if err := db.DB.First(&r, id).Error; err != nil {
		response.NotFound(c, "角色不存在")
		return
	}
	var req RoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if req.Name != "" {
		r.Name = req.Name
	}
	r.DisplayName = req.DisplayName
	r.Description = req.Description
	if err := db.DB.Save(&r).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	if req.PermissionIDs != nil {
		var perms []model.Permission
		db.DB.Where("id IN ?", req.PermissionIDs).Find(&perms)
		db.DB.Model(&r).Association("Permissions").Replace(perms)
	}
	db.DB.Preload("Permissions").First(&r, r.ID)
	response.OK(c, r)
}

func DeleteRole(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := db.DB.Delete(&model.Role{}, id).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OKMsg(c, "已删除", nil)
}

func ListPermissions(c *gin.Context) {
	var perms []model.Permission
	if err := db.DB.Order("id ASC").Find(&perms).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, perms)
}
