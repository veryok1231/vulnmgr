package handler

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/vulnmgr/vulnmgr/internal/config"
	"github.com/vulnmgr/vulnmgr/internal/db"
	"github.com/vulnmgr/vulnmgr/internal/middleware"
	"github.com/vulnmgr/vulnmgr/internal/model"
	"github.com/vulnmgr/vulnmgr/pkg/response"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

type VulnReq struct {
	AssetID      uint     `json:"asset_id"`
	AssetName    string   `json:"asset_name"`    // 优先于 asset_id；不存在则自动创建
	Title        string   `json:"title" binding:"required"`
	Severity     string   `json:"severity"`
	CVSS         float64  `json:"cvss"`
	CVE          string   `json:"cve"`
	CWE          string   `json:"cwe"`
	Status       string   `json:"status"`
	Description  string   `json:"description"`
	POC          string   `json:"poc"`
	Solution     string   `json:"solution"`
	AssigneeID   uint     `json:"assignee_id"`
	AssigneeName string   `json:"assignee_name"`
	DueDate      *string  `json:"due_date"`
	Tags         string   `json:"tags"`
	AttachmentIDs []uint  `json:"attachment_ids"`
}

func ListVulns(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	kw := strings.TrimSpace(c.Query("q"))
	severity := c.Query("severity")
	status := c.Query("status")
	assetID, _ := strconv.Atoi(c.Query("asset_id"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 10
	}
	q := db.DB.Model(&model.Vulnerability{}).Preload("Attachments")
	if kw != "" {
		like := "%" + kw + "%"
		q = q.Where("title LIKE ? OR cve LIKE ? OR description LIKE ?", like, like, like)
	}
	if severity != "" {
		q = q.Where("severity = ?", severity)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if assetID > 0 {
		q = q.Where("asset_id = ?", assetID)
	}
	var total int64
	q.Count(&total)
	var vulns []model.Vulnerability
	if err := q.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&vulns).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": vulns, "total": total, "page": page, "page_size": pageSize})
}

func GetVuln(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var v model.Vulnerability
	if err := db.DB.Preload("Attachments").First(&v, id).Error; err != nil {
		response.NotFound(c, "漏洞不存在")
		return
	}
	response.OK(c, v)
}

func fillVulnFromReq(v *model.Vulnerability, req VulnReq, reporterID uint, reporterName string) error {
	// 资产解析：asset_id 优先；其次按 asset_name 查/建
	if req.AssetID > 0 {
		v.AssetID = req.AssetID
	} else if name := strings.TrimSpace(req.AssetName); name != "" {
		id, err := resolveOrCreateAsset(name, "")
		if err != nil {
			return err
		}
		v.AssetID = id
	}
	v.Title = req.Title
	v.Severity = orDefault(req.Severity, "medium")
	v.CVSS = req.CVSS
	v.CVE = req.CVE
	v.CWE = req.CWE
	v.Status = orDefault(req.Status, "open")
	v.Description = req.Description
	v.POC = req.POC
	v.Solution = req.Solution
	v.AssigneeID = req.AssigneeID
	v.AssigneeName = req.AssigneeName
	v.Tags = req.Tags
	v.ReporterID = reporterID
	v.ReporterName = reporterName
	if req.DueDate != nil && *req.DueDate != "" {
		t, err := time.Parse("2006-01-02", *req.DueDate)
		if err == nil {
			v.DueDate = &t
		}
	}
	return nil
}

// resolveOrCreateAsset 按名称查找资产，不存在则创建（type 缺省为 other）
func resolveOrCreateAsset(name, defaultType string) (uint, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, nil
	}
	var a model.Asset
	if err := db.DB.Where("name = ?", name).First(&a).Error; err == nil {
		return a.ID, nil
	}
	tp := defaultType
	if tp == "" {
		tp = "other"
	}
	a = model.Asset{Name: name, Type: tp}
	if err := db.DB.Create(&a).Error; err != nil {
		return 0, err
	}
	return a.ID, nil
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func CreateVuln(c *gin.Context) {
	var req VulnReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)
	var v model.Vulnerability
	fillVulnFromReq(&v, req, toUint(uid), toString(uname))
	if err := db.DB.Create(&v).Error; err != nil {
		response.BadRequest(c, "创建失败："+err.Error())
		return
	}
	if len(req.AttachmentIDs) > 0 {
		db.DB.Model(&model.Attachment{}).
			Where("id IN ? AND (vuln_id IS NULL OR vuln_id = 0)", req.AttachmentIDs).
			UpdateColumns(map[string]interface{}{"vuln_id": v.ID})
	}
	db.DB.Preload("Attachments").First(&v, v.ID)
	WriteAudit(toUint(uid), toString(uname), "create", "vuln", v.ID, c.ClientIP(), "创建漏洞 "+v.Title)
	response.OK(c, v)
}

func UpdateVuln(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var v model.Vulnerability
	if err := db.DB.First(&v, id).Error; err != nil {
		response.NotFound(c, "漏洞不存在")
		return
	}
	var req VulnReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	fillVulnFromReq(&v, req, v.ReporterID, v.ReporterName)
	if err := db.DB.Save(&v).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)
	WriteAudit(toUint(uid), toString(uname), "update", "vuln", v.ID, c.ClientIP(), "更新漏洞")
	db.DB.Preload("Attachments").First(&v, v.ID)
	response.OK(c, v)
}

func DeleteVuln(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := db.DB.Delete(&model.Vulnerability{}, id).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)
	WriteAudit(toUint(uid), toString(uname), "delete", "vuln", uint(id), c.ClientIP(), "删除漏洞")
	response.OKMsg(c, "已删除", nil)
}

// 表格导入（CSV）
// 期望 CSV 列：title,severity,asset,description,poc,solution,cve,cwe,status,assignee
// 表头行可选
// 自动识别编码：UTF-8 BOM / 纯 UTF-8 / GBK / GB18030
func ImportVulns(c *gin.Context) {
	fh, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请上传 csv 文件")
		return
	}
	src, err := fh.Open()
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	defer src.Close()
	raw, err := io.ReadAll(src)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	text := decodeToUTF8(raw)

	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1

	rows, err := r.ReadAll()
	if err != nil {
		response.BadRequest(c, "解析 CSV 失败："+err.Error())
		return
	}
	if len(rows) == 0 {
		response.BadRequest(c, "文件为空")
		return
	}

	// 判断是否含表头
	header := rows[0]
	start := 0
	col := map[string]int{}
	if len(header) > 0 && strings.EqualFold(strings.TrimSpace(header[0]), "title") {
		for i, h := range header {
			col[strings.ToLower(strings.TrimSpace(h))] = i
		}
		start = 1
	}
	get := func(row []string, name string) string {
		idx, ok := col[name]
		if !ok || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}

	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)

	created, failed := 0, 0
	errs := []string{}

	// 资产名 -> id 缓存
	assetCache := map[string]uint{}

	for i := start; i < len(rows); i++ {
		row := rows[i]
		if len(row) == 0 {
			continue
		}
		var title, sev, desc, poc, sol, cve, cwe, status, assetName, assignee, tags string
		if len(col) > 0 {
			title = get(row, "title")
			sev = get(row, "severity")
			desc = get(row, "description")
			poc = get(row, "poc")
			sol = get(row, "solution")
			cve = get(row, "cve")
			cwe = get(row, "cwe")
			status = get(row, "status")
			assetName = get(row, "asset")
			assignee = get(row, "assignee")
			tags = get(row, "tags")
		} else {
			// 简单列序：title,severity,asset,description,poc,solution,cve,cwe,status,assignee,tags
			pick := func(i int) string {
				if i < len(row) {
					return strings.TrimSpace(row[i])
				}
				return ""
			}
			title = pick(0)
			sev = pick(1)
			assetName = pick(2)
			desc = pick(3)
			poc = pick(4)
			sol = pick(5)
			cve = pick(6)
			cwe = pick(7)
			status = pick(8)
			assignee = pick(9)
			tags = pick(10)
		}
		if title == "" {
			failed++
			errs = append(errs, fmt.Sprintf("第 %d 行：title 为空", i+1))
			continue
		}
		assetID := uint(0)
		if assetName != "" {
			if id, ok := assetCache[assetName]; ok {
				assetID = id
			} else {
				id, err := resolveOrCreateAsset(assetName, "")
				if err == nil {
					assetCache[assetName] = id
					assetID = id
				}
			}
		}
		v := model.Vulnerability{
			AssetID: assetID, Title: title,
			Severity: orDefault(sev, "medium"),
			CVE: cve, CWE: cwe,
			Status: orDefault(status, "open"),
			Description: desc, POC: poc, Solution: sol,
			AssigneeName: assignee, Tags: tags,
			ReporterID: toUint(uid), ReporterName: toString(uname),
		}
		if err := db.DB.Create(&v).Error; err != nil {
			failed++
			errs = append(errs, fmt.Sprintf("第 %d 行：%s", i+1, err.Error()))
			continue
		}
		created++
	}
	WriteAudit(toUint(uid), toString(uname), "import", "vuln", 0, c.ClientIP(), fmt.Sprintf("导入漏洞: 成功 %d, 失败 %d", created, failed))
	response.OK(c, gin.H{"created": created, "failed": failed, "errors": errs})
}

// ExportVulnsCSV 导出 CSV
func ExportVulnsCSV(c *gin.Context) {
	var vulns []model.Vulnerability
	if err := db.DB.Order("id DESC").Find(&vulns).Error; err != nil {
		response.ServerError(c, err.Error())
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="vulns.csv"`)
	w := csv.NewWriter(c.Writer)
	defer w.Flush()
	w.Write([]string{"title", "severity", "asset", "description", "poc", "solution", "cve", "cwe", "status", "assignee", "tags"})
	for _, v := range vulns {
		assetName := ""
		if v.AssetID > 0 {
			var a model.Asset
			if db.DB.Select("name").First(&a, v.AssetID).Error == nil {
				assetName = a.Name
			}
		}
		w.Write([]string{
			v.Title, v.Severity, assetName, v.Description, v.POC, v.Solution,
			v.CVE, v.CWE, v.Status, v.AssigneeName, v.Tags,
		})
	}
}

// UploadImage 上传图片（剪贴板/普通）
func UploadImage(c *gin.Context) {
	cfg := config.Get()
	maxBytes := int64(cfg.Upload.MaxMB) * 1024 * 1024
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)

	// 支持 form 文件或 raw body
	var data io.Reader
	var filename, mime string
	var size int64

	if fh, err := c.FormFile("file"); err == nil {
		f, err := fh.Open()
		if err != nil {
			response.ServerError(c, err.Error())
			return
		}
		defer f.Close()
		data = f
		filename = fh.Filename
		size = fh.Size
		mime = fh.Header.Get("Content-Type")
	} else {
		// raw body
		mime = c.ContentType()
		filename = "pasted"
		data = c.Request.Body
	}

	// 简单的 mime 白名单
	allowed := map[string]bool{
		"image/png": true, "image/jpeg": true, "image/jpg": true,
		"image/gif": true, "image/webp": true, "image/bmp": true,
	}
	if mime == "" {
		mime = "image/png"
	}
	if !allowed[strings.ToLower(mime)] {
		response.BadRequest(c, "不支持的文件类型: "+mime)
		return
	}

	ext := map[string]string{
		"image/png": ".png", "image/jpeg": ".jpg", "image/jpg": ".jpg",
		"image/gif": ".gif", "image/webp": ".webp", "image/bmp": ".bmp",
	}[strings.ToLower(mime)]

	now := time.Now()
	subdir := fmt.Sprintf("%d/%02d", now.Year(), now.Month())
	dir := filepath.Join(cfg.Upload.Dir, "images", subdir)
	if err := mkdirAll(dir); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	fname := fmt.Sprintf("%d_%s%s", now.UnixNano(), randHex(6), ext)
	fp := filepath.Join(dir, fname)
	f, err := createFile(fp)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	defer f.Close()
	n, err := io.Copy(f, data)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	if size == 0 {
		size = n
	}
	urlPath := fmt.Sprintf("/uploads/images/%s/%s", subdir, fname)
	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)
	att := model.Attachment{
		Name: filename, URL: urlPath, Mime: mime, Size: size, Kind: "image",
	}
	// 允许 form 传 vuln_id 直接绑定
	if vid, _ := strconv.Atoi(c.PostForm("vuln_id")); vid > 0 {
		v := uint(vid)
		att.VulnID = &v
	}
	if err := db.DB.Create(&att).Error; err != nil {
		response.ServerError(c, "记录保存失败: "+err.Error())
		return
	}
	WriteAudit(toUint(uid), toString(uname), "upload", "attachment", att.ID, c.ClientIP(), "上传图片 "+filename)
	response.OK(c, gin.H{
		"id":          att.ID,
		"url":         urlPath,
		"name":        filename,
		"mime":        mime,
		"size":        size,
		"attachment":  att,
	})
}

// AttachToVuln 将之前上传的 attachment 关联到漏洞
func AttachToVuln(c *gin.Context) {
	vid, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		AttachmentIDs []uint `json:"attachment_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if len(req.AttachmentIDs) == 0 {
		response.OK(c, nil)
		return
	}
	db.DB.Model(&model.Attachment{}).
		Where("id IN ?", req.AttachmentIDs).
		UpdateColumns(map[string]interface{}{"vuln_id": uint(vid)})
	response.OKMsg(c, "已关联", nil)
}

// decodeToUTF8 自动识别编码并转 UTF-8
// 顺序：UTF-8 BOM → 纯 UTF-8 → GB18030（兼容 GBK）→ 失败时回退 UTF-8 强制
func decodeToUTF8(raw []byte) string {
	// 去掉 UTF-8 BOM
	if len(raw) >= 3 && raw[0] == 0xEF && raw[1] == 0xBB && raw[2] == 0xBF {
		raw = raw[3:]
	}
	if utf8.Valid(raw) {
		return string(raw)
	}
	// GB18030 是 GBK 的超集，能解 GBK/GB2312/GB18030
	reader := transform.NewReader(bytes.NewReader(raw), simplifiedchinese.GB18030.NewDecoder())
	decoded, err := io.ReadAll(reader)
	if err == nil && utf8.Valid(decoded) {
		return string(decoded)
	}
	// 兜底：原样返回（仍可能乱码，但不会丢数据）
	return string(raw)
}
