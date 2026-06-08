package handler

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vulnmgr/vulnmgr/internal/db"
	"github.com/vulnmgr/vulnmgr/internal/middleware"
	"github.com/vulnmgr/vulnmgr/internal/model"
	"github.com/vulnmgr/vulnmgr/pkg/response"
)

// 通用：从上传的 CSV 文件读出 [][]string（已做编码识别）
func readCSVRows(c *gin.Context) ([][]string, error) {
	fh, err := c.FormFile("file")
	if err != nil {
		return nil, err
	}
	src, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()
	raw, err := io.ReadAll(src)
	if err != nil {
		return nil, err
	}
	text := decodeToUTF8(raw)
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1
	return r.ReadAll()
}

// 解析 header，返回 (列名→下标, 数据起始行)
func parseHeader(rows [][]string) (col map[string]int, start int) {
	if len(rows) == 0 {
		return map[string]int{}, 0
	}
	first := rows[0]
	if len(first) > 0 && strings.EqualFold(strings.TrimSpace(first[0]), "name") {
		// 视为带表头
		col = map[string]int{}
		for i, h := range first {
			col[strings.ToLower(strings.TrimSpace(h))] = i
		}
		start = 1
		return
	}
	// 无表头
	col = map[string]int{}
	start = 0
	return
}

// ImportAssets 资产 CSV 导入
// 表头列：name,type,ip,url,owner,department,environment,tags,description
// 必填：name；type 缺省 other
func ImportAssets(c *gin.Context) {
	rows, err := readCSVRows(c)
	if err != nil {
		response.BadRequest(c, "请上传 csv 文件")
		return
	}
	if len(rows) == 0 {
		response.BadRequest(c, "文件为空")
		return
	}
	col, start := parseHeader(rows)
	get := func(row []string, name string) string {
		idx, ok := col[name]
		if !ok || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}
	pick := func(row []string, i int) string {
		if i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}

	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)
	created, updated, failed := 0, 0, 0
	errs := []string{}
	cache := map[string]uint{}

	for i := start; i < len(rows); i++ {
		row := rows[i]
		if len(row) == 0 {
			continue
		}
		var name, tp, ip, url, owner, dept, env, tags, desc string
		if len(col) > 0 {
			name = get(row, "name")
			tp = get(row, "type")
			ip = get(row, "ip")
			url = get(row, "url")
			owner = get(row, "owner")
			dept = get(row, "department")
			env = get(row, "environment")
			tags = get(row, "tags")
			desc = get(row, "description")
		} else {
			// 简单列序：name,type,ip,url,owner,department,environment,tags,description
			name = pick(row, 0)
			tp = pick(row, 1)
			ip = pick(row, 2)
			url = pick(row, 3)
			owner = pick(row, 4)
			dept = pick(row, 5)
			env = pick(row, 6)
			tags = pick(row, 7)
			desc = pick(row, 8)
		}
		if name == "" {
			failed++
			errs = append(errs, "第 "+strconv.Itoa(i+1)+" 行：name 为空")
			continue
		}
		if tp == "" {
			tp = "other"
		}
		var a model.Asset
		if id, ok := cache[name]; ok {
			a = model.Asset{Base: model.Base{ID: id}}
		} else if err := db.DB.Where("name = ?", name).First(&a).Error; err == nil {
			cache[name] = a.ID
		} else {
			a = model.Asset{}
		}
		a.Name = name
		a.Type = tp
		a.IP = ip
		a.URL = url
		a.Owner = owner
		a.Department = dept
		a.Environment = env
		a.Tags = tags
		a.Description = desc
		if a.ID == 0 {
			if err := db.DB.Create(&a).Error; err != nil {
				failed++
				errs = append(errs, "第 "+strconv.Itoa(i+1)+" 行："+err.Error())
				continue
			}
			cache[name] = a.ID
			created++
		} else {
			if err := db.DB.Save(&a).Error; err != nil {
				failed++
				errs = append(errs, "第 "+strconv.Itoa(i+1)+" 行："+err.Error())
				continue
			}
			updated++
		}
	}
	WriteAudit(toUint(uid), toString(uname), "import", "asset", 0, c.ClientIP(),
		"导入资产: 新建 "+strconv.Itoa(created)+", 更新 "+strconv.Itoa(updated)+", 失败 "+strconv.Itoa(failed))
	response.OK(c, gin.H{"created": created, "updated": updated, "failed": failed, "errors": errs})
}

// ImportComponents 组件 CSV 导入
// 表头列：asset,name,version,vendor,cpe,source
// 必填：asset（资产名）, name；资产不存在则按 other 自动创建
func ImportComponents(c *gin.Context) {
	rows, err := readCSVRows(c)
	if err != nil {
		response.BadRequest(c, "请上传 csv 文件")
		return
	}
	if len(rows) == 0 {
		response.BadRequest(c, "文件为空")
		return
	}
	col, start := parseHeader(rows)
	get := func(row []string, name string) string {
		idx, ok := col[name]
		if !ok || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}
	pick := func(row []string, i int) string {
		if i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}

	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)
	created, failed := 0, 0
	errs := []string{}
	assetCache := map[string]uint{}

	for i := start; i < len(rows); i++ {
		row := rows[i]
		if len(row) == 0 {
			continue
		}
		var assetName, name, ver, vendor, cpe, source string
		if len(col) > 0 {
			assetName = get(row, "asset")
			name = get(row, "name")
			ver = get(row, "version")
			vendor = get(row, "vendor")
			cpe = get(row, "cpe")
			source = get(row, "source")
		} else {
			assetName = pick(row, 0)
			name = pick(row, 1)
			ver = pick(row, 2)
			vendor = pick(row, 3)
			cpe = pick(row, 4)
			source = pick(row, 5)
		}
		if name == "" {
			failed++
			errs = append(errs, "第 "+strconv.Itoa(i+1)+" 行：name 为空")
			continue
		}
		var assetID uint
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
		if assetID == 0 {
			failed++
			errs = append(errs, "第 "+strconv.Itoa(i+1)+" 行：缺少 asset")
			continue
		}
		cp := model.Component{
			AssetID: assetID, Name: name, Version: ver,
			Vendor: vendor, CPE: cpe, Source: source,
		}
		if err := db.DB.Create(&cp).Error; err != nil {
			failed++
			errs = append(errs, "第 "+strconv.Itoa(i+1)+" 行："+err.Error())
			continue
		}
		created++
	}
	WriteAudit(toUint(uid), toString(uname), "import", "component", 0, c.ClientIP(),
		"导入组件: 成功 "+strconv.Itoa(created)+", 失败 "+strconv.Itoa(failed))
	response.OK(c, gin.H{"created": created, "failed": failed, "errors": errs})
}
