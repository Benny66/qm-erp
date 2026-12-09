package controllers

import (
	"strconv"

	"qm-erp/middleware"
	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

// GetInitialBatchTemplate 下载期初库存导入模板
func GetInitialBatchTemplate(c *gin.Context) {
	f, err := services.TemplateHeaders("期初库存", services.InitialBatchHeaders())
	if err != nil {
		utils.Fail(c, 500, "生成模板失败")
		return
	}
	serveXLSX(c, "期初库存导入模板.xlsx", f)
}

// ImportInitialBatches 导入期初库存批次
func ImportInitialBatches(c *gin.Context) {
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
	count, issues, err := services.ImportInitialBatches(rows, uid)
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

// GetInventoryBatchList 批次台账分页。
func GetInventoryBatchList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	mid, _ := strconv.Atoi(c.Query("material_id"))
	wid, _ := strconv.Atoi(c.Query("warehouse_id"))
	list, total, err := services.ListBatches(services.BatchQuery{
		Keyword:     c.Query("keyword"),
		MaterialID:  uint(mid),
		WarehouseID: uint(wid),
		QcStatus:    c.Query("qc_status"),
		StockStatus: c.Query("stock_status"),
		Expiry:      c.Query("expiry"),
		Start:       c.Query("start"),
		End:         c.Query("end"),
		Page:        page,
		Size:        pageSize,
	}, middleware.GetDataScope(c))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetInventoryBatch 批次详情 + 流水。
func GetInventoryBatch(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	row, txns, err := services.GetBatch(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, gin.H{"batch": row, "txns": txns})
}

// FreezeInventoryBatch 冻结 / 解冻。
func FreezeInventoryBatch(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req struct {
		Freeze bool   `json:"freeze"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}
	uid, _ := masterOperator(c)
	if err := services.FreezeBatch(id, req.Freeze, req.Reason, uid); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// ExportInventoryBatches 批次台账导出。
func ExportInventoryBatches(c *gin.Context) {
	mid, _ := strconv.Atoi(c.Query("material_id"))
	wid, _ := strconv.Atoi(c.Query("warehouse_id"))
	list, err := services.AllBatches(services.BatchQuery{
		Keyword:     c.Query("keyword"),
		MaterialID:  uint(mid),
		WarehouseID: uint(wid),
		QcStatus:    c.Query("qc_status"),
		StockStatus: c.Query("stock_status"),
		Expiry:      c.Query("expiry"),
	}, middleware.GetDataScope(c))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	headers := []string{"批次号", "物料编码", "物料名称", "仓库", "库位", "数量", "可用量",
		"检验状态", "库存状态", "来源类型", "来源单号", "入库日期", "库龄(天)", "剩余效期(天)"}
	rows := make([][]string, 0, len(list))
	for _, b := range list {
		expiry := ""
		if b.DaysToExpiry != nil {
			expiry = strconv.Itoa(*b.DaysToExpiry)
		}
		rows = append(rows, []string{
			b.BatchNo, b.MaterialCode, b.MaterialName, b.WarehouseName, b.LocationCode,
			strconv.FormatFloat(b.Qty, 'f', 2, 64), strconv.FormatFloat(b.AvailableQty, 'f', 2, 64),
			b.QcStatus, b.StockStatus, b.SourceType, b.SourceNo,
			b.InDate.Format("2006-01-02"), strconv.Itoa(b.AgeDays), expiry,
		})
	}
	f, err := services.NewXLSX("库存批次", headers, rows)
	if err != nil {
		utils.Fail(c, 500, "生成导出文件失败")
		return
	}
	serveXLSX(c, "库存批次台账.xlsx", f)
}

// GetInventoryCheckList 盘点单分页。
func GetInventoryCheckList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	wid, _ := strconv.Atoi(c.Query("warehouse_id"))
	list, total, err := services.ListChecks(uint(wid), c.Query("status"), page, pageSize)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// CreateInventoryCheck 新建盘点单（快照账面）。
func CreateInventoryCheck(c *gin.Context) {
	var req struct {
		WarehouseID uint   `json:"warehouse_id"`
		Remark      string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}
	uid, _ := masterOperator(c)
	check, err := services.CreateCheck(req.WarehouseID, uid, req.Remark)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, check)
}

// GetInventoryCheck 盘点单详情。
func GetInventoryCheck(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	check, items, err := services.GetCheck(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, gin.H{"check": check, "items": items})
}

// SaveInventoryCheck 录入实盘。
func SaveInventoryCheck(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req services.CheckInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}
	uid, _ := masterOperator(c)
	if err := services.SaveCheck(id, req, uid); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// ApproveInventoryCheck 审核盘点并写调整流水。
func ApproveInventoryCheck(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	uid, _ := masterOperator(c)
	if err := services.ApproveCheck(id, uid); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}
