package handler

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vulnmgr/vulnmgr/internal/db"
	"github.com/vulnmgr/vulnmgr/internal/middleware"
	"github.com/vulnmgr/vulnmgr/internal/model"
	"github.com/vulnmgr/vulnmgr/pkg/response"
)

type AssetReq struct {
	Name        string `json:"name" binding:"required"`
	Type        string `json:"type"`
	IP          string `json:"ip"`
	URL         string `json:"url"`
	Owner       string `json:"owner"`
	Department  string `json:"department"`
	Environment string `json:"environment"`
	Tags        string `json:"tags"`
	Description string `json:"description"`
}

func ListAssets(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	kw := strings.TrimSpace(c.Query("q"))
	assetType := strings.TrimSpace(c.Query("type"))
	env := strings.TrimSpace(c.Query("environment"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 10
	}
	q := db.DB.Model(&model.Asset{})
	if kw != "" {
		like := "%" + kw + "%"
		q = q.Where("name LIKE ? OR ip LIKE ? OR url LIKE ? OR owner LIKE ?", like, like, like, like)
	}
	if assetType != "" {
		q = q.Where("type = ?", assetType)
	}
	if env != "" {
		q = q.Where("environment = ?", env)
	}
	var total int64
	q.Count(&total)
	var assets []model.Asset
	if err := q.Preload("Components").Order("id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&assets).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": assets, "total": total, "page": page, "page_size": pageSize})
}

func GetAsset(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var a model.Asset
	if err := db.DB.Preload("Components").First(&a, id).Error; err != nil {
		response.NotFound(c, "资产不存在")
		return
	}
	var vulns []model.Vulnerability
	db.DB.Where("asset_id = ?", id).Order("id DESC").Limit(200).Find(&vulns)
	response.OK(c, gin.H{
		"asset":       a,
		"components":  a.Components,
		"vulnerabilities": vulns,
	})
}

func CreateAsset(c *gin.Context) {
	var req AssetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	a := model.Asset{
		Name: req.Name, Type: req.Type, IP: req.IP, URL: req.URL,
		Owner: req.Owner, Department: req.Department, Environment: req.Environment,
		Tags: req.Tags, Description: req.Description,
	}
	if err := db.DB.Create(&a).Error; err != nil {
		response.BadRequest(c, "创建失败："+err.Error())
		return
	}
	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)
	WriteAudit(toUint(uid), toString(uname), "create", "asset", a.ID, c.ClientIP(), "创建资产 "+a.Name)
	response.OK(c, a)
}

func UpdateAsset(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var a model.Asset
	if err := db.DB.First(&a, id).Error; err != nil {
		response.NotFound(c, "资产不存在")
		return
	}
	var req AssetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	a.Name = req.Name
	a.Type = req.Type
	a.IP = req.IP
	a.URL = req.URL
	a.Owner = req.Owner
	a.Department = req.Department
	a.Environment = req.Environment
	a.Tags = req.Tags
	a.Description = req.Description
	if err := db.DB.Save(&a).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)
	WriteAudit(toUint(uid), toString(uname), "update", "asset", a.ID, c.ClientIP(), "更新资产")
	response.OK(c, a)
}

func DeleteAsset(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := db.DB.Delete(&model.Asset{}, id).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)
	WriteAudit(toUint(uid), toString(uname), "delete", "asset", uint(id), c.ClientIP(), "删除资产")
	response.OKMsg(c, "已删除", nil)
}

// 组件
type ComponentReq struct {
	AssetID uint   `json:"asset_id" binding:"required"`
	Name    string `json:"name" binding:"required"`
	Version string `json:"version"`
	Vendor  string `json:"vendor"`
	CPE     string `json:"cpe"`
	Source  string `json:"source"`
}

func ListComponents(c *gin.Context) {
	assetID, _ := strconv.Atoi(c.Query("asset_id"))
	q := db.DB.Model(&model.Component{})
	if assetID > 0 {
		q = q.Where("asset_id = ?", assetID)
	}
	var list []model.Component
	if err := q.Order("id DESC").Find(&list).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, list)
}

func CreateComponent(c *gin.Context) {
	var req ComponentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cp := model.Component{
		AssetID: req.AssetID, Name: req.Name, Version: req.Version,
		Vendor: req.Vendor, CPE: req.CPE, Source: req.Source,
	}
	if err := db.DB.Create(&cp).Error; err != nil {
		response.BadRequest(c, "创建失败："+err.Error())
		return
	}
	response.OK(c, cp)
}

func UpdateComponent(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var cp model.Component
	if err := db.DB.First(&cp, id).Error; err != nil {
		response.NotFound(c, "组件不存在")
		return
	}
	var req ComponentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cp.AssetID = req.AssetID
	cp.Name = req.Name
	cp.Version = req.Version
	cp.Vendor = req.Vendor
	cp.CPE = req.CPE
	cp.Source = req.Source
	if err := db.DB.Save(&cp).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, cp)
}

func DeleteComponent(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := db.DB.Delete(&model.Component{}, id).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OKMsg(c, "已删除", nil)
}
