package controllers

import (
	"strconv"

	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

func GetRecipeList(c *gin.Context) {
	page, size := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	rows, total, err := services.ListRecipes(c.Query("keyword"), c.Query("status"), page, size)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, rows, total, page, size)
}

func GetRecipe(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	uid, _ := masterOperator(c)
	d, err := services.GetRecipe(id, services.ViewerLevel(uid))
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, d)
}

func CreateRecipe(c *gin.Context) {
	var req services.RecipeInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	r, err := services.CreateRecipe(req, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, r)
}

func SubmitRecipe(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	uid, _ := masterOperator(c)
	if err := services.SubmitRecipe(id, uid); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

func ApproveRecipe(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	uid, _ := masterOperator(c)
	if err := services.ApproveRecipe(id, uid); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

func GetWorkOrderList(c *gin.Context) {
	page, size := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	rows, total, err := services.ListWorkOrders(c.Query("status"), c.Query("keyword"), page, size)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, rows, total, page, size)
}

func GetWorkOrder(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	d, err := services.GetWorkOrder(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, d)
}

func CreateWorkOrder(c *gin.Context) {
	var req services.WorkOrderInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	wo, err := services.CreateWorkOrder(req, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, wo)
}

func GetRequirementPreview(c *gin.Context) {
	rid, _ := strconv.Atoi(c.Query("recipe_id"))
	qty, _ := strconv.ParseFloat(c.Query("plan_qty"), 64)
	rows, err := services.RequirementPreview(uint(rid), qty)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, rows)
}

func IssueWorkOrder(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req struct {
		WarehouseID uint `json:"warehouse_id"`
	}
	_ = c.ShouldBindJSON(&req)
	uid, _ := masterOperator(c)
	issue, err := services.IssueWorkOrder(id, req.WarehouseID, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, issue)
}

func ReportWorkOrder(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req services.WorkReportInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	report, err := services.ReportWorkOrder(id, req, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, report)
}

func ChangeWorkOrderStatus(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}
	uid, _ := masterOperator(c)
	if err := services.IssueOrderStatus(id, req.Status, uid); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id, "status": req.Status})
}

func WorkOrderInbound(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req struct {
		WarehouseID uint    `json:"warehouse_id"`
		MaterialID  uint    `json:"material_id"`
		Qty         float64 `json:"qty"`
	}
	_ = c.ShouldBindJSON(&req)
	uid, _ := masterOperator(c)
	order, err := services.CreateWorkOrderInbound(id, req.WarehouseID, req.MaterialID, req.Qty, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, order)
}
