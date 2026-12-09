package controllers

import (
	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

func GetInboundList(c *gin.Context) {
	page, size := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	rows, total, err := services.ListInboundOrders(c.Query("type"), c.Query("status"), page, size)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, rows, total, page, size)
}

func GetInbound(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	o, items, err := services.GetInbound(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, gin.H{"order": o, "items": items})
}

func CreateInbound(c *gin.Context) {
	var req services.InboundInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	o, err := services.CreateInbound(req, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, o)
}

func ConfirmInbound(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	uid, _ := masterOperator(c)
	o, err := services.ConfirmInbound(id, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, o)
}
