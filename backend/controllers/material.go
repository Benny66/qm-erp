package controllers

import (
	"strconv"

	"qm-erp/models"
	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

var materialImportHeaders = []string{
	"物料名称", "大类", "子类", "品种", "规格", "基本单位", "保质期(天)", "陈化期(天)", "执行标准", "SC类别",
}

// GetMaterialList 物料列表
func GetMaterialList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	list, total, err := services.ListMaterials(services.MaterialQuery{
		Keyword:  c.Query("keyword"),
		Category: c.Query("category"),
		Status:   masterStatusPtr(c),
		Page:     page,
		Size:     pageSize,
	})
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetMaterial 物料详情
func GetMaterial(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	m, err := services.GetMaterial(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, m)
}

// GetMaterialOptions 物料下拉项（可按大类过滤）
func GetMaterialOptions(c *gin.Context) {
	list, err := services.MaterialOptions(c.Query("category"))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, list)
}

// CreateMaterial 新建物料
func CreateMaterial(c *gin.Context) {
	var req models.Material
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	req.ID = 0
	if err := services.CreateMaterial(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, req)
}

// UpdateMaterial 更新物料
func UpdateMaterial(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req models.Material
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := services.UpdateMaterial(id, &req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// DeleteMaterial 删除物料
func DeleteMaterial(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.DeleteMaterial(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// SetMaterialStatus 启用/停用
func SetMaterialStatus(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req struct {
		Status int `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}
	if err := services.ToggleMaterialStatus(id, req.Status); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id, "status": req.Status})
}

// GetMaterialImportTemplate 下载物料导入模板
func GetMaterialImportTemplate(c *gin.Context) {
	f, err := services.TemplateHeaders("物料", materialImportHeaders)
	if err != nil {
		utils.Fail(c, 500, "生成模板失败")
		return
	}
	serveXLSX(c, "物料导入模板.xlsx", f)
}

// ImportMaterials 导入物料
func ImportMaterials(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.Fail(c, 400, "请上传 Excel 文件")
		return
	}
	f, err := file.Open()
	if err != nil {
		utils.Fail(c, 400, "无法读取上传文件")
		return
	}
	defer f.Close()
	rows, err := services.ReadXLSXRows(f)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	uid, _ := masterOperator(c)
	count, issues, err := services.ImportMaterials(rows, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if len(issues) > 0 {
		utils.Fail(c, 400, masterIssueMessage(issues))
		return
	}
	utils.SuccessWithMsg(c, "导入成功", gin.H{"count": count})
}

// ExportMaterials 导出物料
func ExportMaterials(c *gin.Context) {
	list, err := services.AllMaterials(services.MaterialQuery{
		Keyword:  c.Query("keyword"),
		Category: c.Query("category"),
		Status:   masterStatusPtr(c),
	})
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	headers := []string{"物料编码", "物料名称", "大类", "子类", "品种", "规格", "基本单位",
		"保质期(天)", "陈化期(天)", "执行标准", "SC类别", "状态"}
	rows := make([][]string, 0, len(list))
	for _, m := range list {
		status := "停用"
		if m.Status == 1 {
			status = "启用"
		}
		rows = append(rows, []string{
			m.Code, m.Name, m.Category, m.SubCategory, m.Variety, m.Spec, m.BaseUnit,
			strconv.Itoa(m.ShelfLifeDays), strconv.Itoa(m.AgingDays), m.ExecStandard, m.SCCategory, status,
		})
	}
	f, err := services.NewXLSX("物料", headers, rows)
	if err != nil {
		utils.Fail(c, 500, "导出失败")
		return
	}
	serveXLSX(c, "物料列表.xlsx", f)
}
