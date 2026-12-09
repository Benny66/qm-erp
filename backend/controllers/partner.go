package controllers

import (
	"qm-erp/models"
	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

var supplierImportHeaders = []string{
	"名称", "类型", "联系人", "电话", "地址", "产地", "供应品种", "结算方式", "评估状态",
}

// GetSupplierList 供应商列表
func GetSupplierList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	list, total, err := services.ListSuppliers(services.SupplierQuery{
		Keyword:    c.Query("keyword"),
		Type:       c.Query("type"),
		Assessment: c.Query("assessment"),
		Status:     masterStatusPtr(c),
		Page:       page,
		Size:       pageSize,
	})
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetSupplier 供应商详情
func GetSupplier(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	s, err := services.GetSupplier(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, s)
}

// GetSupplierOptions 供应商下拉项
func GetSupplierOptions(c *gin.Context) {
	list, err := services.SupplierOptions(c.Query("type"))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, list)
}

// CreateSupplier 新建供应商
func CreateSupplier(c *gin.Context) {
	var req models.Supplier
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	req.ID = 0
	if err := services.CreateSupplier(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, req)
}

// UpdateSupplier 更新供应商
func UpdateSupplier(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req models.Supplier
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := services.UpdateSupplier(id, &req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// DeleteSupplier 删除供应商
func DeleteSupplier(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.DeleteSupplier(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// SetSupplierStatus 启用/停用
func SetSupplierStatus(c *gin.Context) {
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
	if err := services.ToggleSupplierStatus(id, req.Status); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id, "status": req.Status})
}

// GetSupplierImportTemplate 下载供应商导入模板
func GetSupplierImportTemplate(c *gin.Context) {
	f, err := services.TemplateHeaders("供应商", supplierImportHeaders)
	if err != nil {
		utils.Fail(c, 500, "生成模板失败")
		return
	}
	serveXLSX(c, "供应商导入模板.xlsx", f)
}

// ImportSuppliers 导入供应商
func ImportSuppliers(c *gin.Context) {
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
	count, issues, err := services.ImportSuppliers(rows)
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

// ==================== 客户 ====================

// GetCustomerList 客户列表
func GetCustomerList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	list, total, err := services.ListCustomers(services.CustomerQuery{
		Keyword: c.Query("keyword"),
		Type:    c.Query("type"),
		Status:  masterStatusPtr(c),
		Page:    page,
		Size:    pageSize,
	})
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetCustomer 客户详情
func GetCustomer(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	item, err := services.GetCustomer(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, item)
}

// GetCustomerOptions 客户下拉项
func GetCustomerOptions(c *gin.Context) {
	list, err := services.CustomerOptions()
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, list)
}

// CreateCustomer 新建客户
func CreateCustomer(c *gin.Context) {
	var req models.Customer
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	req.ID = 0
	if err := services.CreateCustomer(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, req)
}

// UpdateCustomer 更新客户
func UpdateCustomer(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req models.Customer
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := services.UpdateCustomer(id, &req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// DeleteCustomer 删除客户
func DeleteCustomer(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.DeleteCustomer(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// GetSupplierEvaluations 供应商评估记录
func GetSupplierEvaluations(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	list, err := services.ListSupplierEvaluations(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, list)
}

// CreateSupplierEvaluation 新增供应商评估记录
func CreateSupplierEvaluation(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req services.SupplierEvaluationInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	record, err := services.CreateSupplierEvaluation(id, req, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, record)
}
