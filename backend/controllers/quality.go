package controllers

import (
	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

func GetQcItemList(c *gin.Context) {
	rows, err := services.ListQcItems(c.Query("category"), c.Query("keyword"))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, rows)
}

func CreateQcItem(c *gin.Context) {
	var req services.QcItemInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	m, err := services.CreateQcItem(req)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, m)
}

func UpdateQcItem(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req services.QcItemInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := services.UpdateQcItem(id, req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

func GetQcSchemeList(c *gin.Context) {
	page, size := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	rows, total, err := services.ListQcSchemes(c.Query("inspection_type"), c.Query("status"), page, size)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, rows, total, page, size)
}

func GetQcScheme(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	d, err := services.GetQcScheme(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, d)
}

func CreateQcScheme(c *gin.Context) {
	var req services.QcSchemeInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	m, err := services.CreateQcScheme(req, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, m)
}

func SubmitQcScheme(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.SubmitQcScheme(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

func ApproveQcScheme(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	uid, _ := masterOperator(c)
	if err := services.ApproveQcScheme(id, uid); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

func GetInspectionList(c *gin.Context) {
	page, size := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	rows, total, err := services.ListInspections(c.Query("status"), c.Query("type"), c.Query("keyword"), page, size)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, rows, total, page, size)
}

func GetInspection(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	d, err := services.GetInspection(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, d)
}

func CreateInspection(c *gin.Context) {
	var req services.InspectionInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	ins, err := services.CreateInspection(req, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, ins)
}

func SaveInspection(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req services.InspectionSaveInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	if err := services.SaveInspection(id, req, uid); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

func CompleteInspection(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	uid, _ := masterOperator(c)
	ins, err := services.CompleteInspection(id, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, ins)
}

func ApproveInspection(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req struct {
		Concession bool `json:"concession"`
	}
	_ = c.ShouldBindJSON(&req)
	uid, _ := masterOperator(c)
	if err := services.ApproveInspection(id, uid, req.Concession); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

func GetNonconformityList(c *gin.Context) {
	page, size := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	rows, total, err := services.ListNonconformities(c.Query("status"), page, size)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, rows, total, page, size)
}

func ApproveNonconformity(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req struct {
		Disposal string `json:"disposal"`
		Result   string `json:"result"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}
	uid, _ := masterOperator(c)
	if err := services.ApproveNonconformity(id, uid, req.Disposal, req.Result); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

func GetBatchQcRecords(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	data, err := services.GetBatchQcRecords(id)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, data)
}
