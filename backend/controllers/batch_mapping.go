package controllers

import (
	"strconv"

	"qm-erp/models"
	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

var batchMappingImportHeaders = []string{"旧批次号", "新批次号", "物料编码", "数量", "生产日期", "有效期至", "来源"}

// GetBatchMappingList 历史批次映射列表
func GetBatchMappingList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	mid, _ := strconv.Atoi(c.Query("material_id"))
	list, total, err := services.ListBatchMappings(services.BatchMappingQuery{
		Keyword:    c.Query("keyword"),
		MaterialID: uint(mid),
		Page:       page,
		Size:       pageSize,
	})
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// ResolveBatchMapping 旧批次号查新批次号
func ResolveBatchMapping(c *gin.Context) {
	old := c.Query("old_batch_no")
	if old == "" {
		utils.Fail(c, 400, "请提供旧批次号")
		return
	}
	m, err := services.ResolveBatchMapping(old)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, m)
}

// CreateBatchMapping 新建映射
func CreateBatchMapping(c *gin.Context) {
	var req models.BatchMapping
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	req.ID = 0
	req.ImportedBy = uid
	if err := services.CreateBatchMapping(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, req)
}

// UpdateBatchMapping 修改映射
func UpdateBatchMapping(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req models.BatchMapping
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := services.UpdateBatchMapping(id, &req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// DeleteBatchMapping 删除映射
func DeleteBatchMapping(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.DeleteBatchMapping(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// GetBatchMappingImportTemplate 下载映射导入模板
func GetBatchMappingImportTemplate(c *gin.Context) {
	f, err := services.TemplateHeaders("批次映射", batchMappingImportHeaders)
	if err != nil {
		utils.Fail(c, 500, "生成模板失败")
		return
	}
	serveXLSX(c, "历史批次映射导入模板.xlsx", f)
}

// ImportBatchMappings 导入历史批次映射
func ImportBatchMappings(c *gin.Context) {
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
	count, issues, err := services.ImportBatchMappings(rows, uid)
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
