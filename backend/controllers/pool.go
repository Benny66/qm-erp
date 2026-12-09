package controllers

import (
	"strconv"

	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

func GetPoolBoard(c *gin.Context) {
	rows, err := services.ListPoolBoard(c.Query("alert"))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, rows)
}

func GetPoolBatchList(c *gin.Context) {
	page, size := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	pid, _ := strconv.Atoi(c.Query("pool_id"))
	rows, total, err := services.ListPoolBatches(c.Query("status"), c.Query("keyword"), uint(pid), page, size)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, rows, total, page, size)
}

func GetPoolBatch(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	d, err := services.GetPoolBatch(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, d)
}

func CreatePoolBatch(c *gin.Context) {
	var req services.PoolBatchInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	b, err := services.CreatePoolBatch(req, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, b)
}

func AddPoolOperation(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req services.PoolOperationInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	op, err := services.AddPoolOperation(id, req, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, op)
}

func ReviewPoolOperation(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	uid, _ := masterOperator(c)
	if err := services.ReviewPoolOperation(id, uid); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

func CreatePoolAbnormal(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req struct {
		Type        string `json:"type"`
		Description string `json:"description"`
		Disposal    string `json:"disposal"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	a, err := services.CreatePoolAbnormal(id, req.Type, req.Description, req.Disposal, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, a)
}

func ApprovePoolAbnormal(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req struct {
		Result string `json:"result"`
	}
	_ = c.ShouldBindJSON(&req)
	uid, _ := masterOperator(c)
	if err := services.ApprovePoolAbnormal(id, uid, req.Result); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

func CreatePoolOutbound(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req services.PoolOutboundInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	out, err := services.CreatePoolOutbound(id, req, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, out)
}

func CreatePoolInspection(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	uid, _ := masterOperator(c)
	ins, err := services.CreatePoolInspection(id, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, ins)
}

func GetPoolAbnormals(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	rows, total, err := services.ListPoolAbnormals(c.Query("status"), page, size)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, gin.H{"list": rows, "total": total})
}
