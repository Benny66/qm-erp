package controllers

import (
	"strconv"
	"time"

	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

// GetPurchasePriceList 收购价格表列表
func GetPurchasePriceList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	list, total, err := services.ListPurchasePrices(services.PriceQuery{
		Keyword: c.Query("keyword"),
		Status:  c.Query("status"),
		Page:    page,
		Size:    pageSize,
	})
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetPurchasePrice 收购价格表详情
func GetPurchasePrice(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	detail, err := services.GetPurchasePrice(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, detail)
}

// CreatePurchasePrice 新建价格表
func CreatePurchasePrice(c *gin.Context) {
	var req services.PriceInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	head, err := services.CreatePurchasePrice(req, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, head)
}

// UpdatePurchasePrice 修改草稿价格表
func UpdatePurchasePrice(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req services.PriceInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := services.UpdatePurchasePrice(id, req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// DeletePurchasePrice 删除价格表
func DeletePurchasePrice(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.DeletePurchasePrice(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// SubmitPurchasePrice 提交审核
func SubmitPurchasePrice(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.SubmitPurchasePrice(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// ApprovePurchasePrice 审核通过
func ApprovePurchasePrice(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	uid, name := masterOperator(c)
	if err := services.ApprovePurchasePriceAs(id, uid, masterIsAdmin(c)); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	_ = services.RecordAudit("purchase_price", id, "", "审核生效",
		services.ChangeOperator{ID: uid, Name: name, IP: c.ClientIP()})
	utils.Success(c, gin.H{"id": id})
}

// VoidPurchasePrice 作废价格表
func VoidPurchasePrice(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	if err := services.VoidPurchasePrice(id); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// QuotePurchasePrice 取价预览：手工价优先、价格库兜底、统果回落
func QuotePurchasePrice(c *gin.Context) {
	variety := c.Query("variety")
	grade := c.Query("grade")
	if variety == "" || grade == "" {
		utils.Fail(c, 400, "请提供品种与等级")
		return
	}
	at := time.Now()
	if d := c.Query("date"); d != "" {
		t, err := time.ParseInLocation("2006-01-02", d, time.Local)
		if err != nil {
			utils.Fail(c, 400, "日期格式应为 YYYY-MM-DD")
			return
		}
		at = t
	}
	manual, _ := strconv.ParseFloat(c.Query("manual"), 64)
	threshold, _ := strconv.ParseFloat(c.Query("threshold"), 64)
	quote, err := services.ResolvePrice(variety, grade, at, manual, threshold)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, quote)
}
