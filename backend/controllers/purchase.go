package controllers

import (
	"strconv"
	"time"

	"qm-erp/services"
	"qm-erp/utils"

	"github.com/gin-gonic/gin"
)

// GetPurchaseReceiptList 收购单列表
func GetPurchaseReceiptList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	sid, _ := strconv.Atoi(c.Query("supplier_id"))
	list, total, err := services.ListPurchaseReceipts(services.ReceiptQuery{
		Keyword:      c.Query("keyword"),
		Status:       c.Query("status"),
		Conclusion:   c.Query("conclusion"),
		SettleStatus: c.Query("settle_status"),
		SupplierID:   uint(sid),
		Point:        c.Query("point"),
		Start:        c.Query("start"),
		End:          c.Query("end"),
		Page:         page,
		Size:         pageSize,
	})
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetPurchaseReceipt 收购单详情
func GetPurchaseReceipt(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	r, err := services.GetPurchaseReceipt(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, r)
}

// CreatePurchaseReceipt 开单
func CreatePurchaseReceipt(c *gin.Context) {
	var req services.ReceiptInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, name := masterOperator(c)
	receipt, dup, err := services.CreatePurchaseReceipt(req, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if !dup {
		_ = services.RecordAudit("purchase_receipt", receipt.ID, receipt.SerialNo, "开单("+req.ClientUUID+")",
			services.ChangeOperator{ID: uid, Name: name, IP: c.ClientIP()})
	}
	if dup {
		utils.SuccessWithMsg(c, "该单已上传，返回原单", receipt)
		return
	}
	utils.Success(c, receipt)
}

// UpdatePurchaseReceipt 修改收购单
func UpdatePurchaseReceipt(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req services.ReceiptInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, name := masterOperator(c)
	if err := services.UpdatePurchaseReceipt(id, req, uid); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	_ = services.RecordAudit("purchase_receipt", id, "", "改单", services.ChangeOperator{ID: uid, Name: name, IP: c.ClientIP()})
	utils.Success(c, gin.H{"id": id})
}

// InspectPurchaseReceipt 验收（合格/降级入库、拒收）
func InspectPurchaseReceipt(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req services.InspectInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, name := masterOperator(c)
	receipt, err := services.InspectReceipt(id, req, uid, name, masterIsAdmin(c))
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	_ = services.RecordAudit("purchase_receipt", id, receipt.SerialNo, "验收:"+req.Conclusion,
		services.ChangeOperator{ID: uid, Name: name, IP: c.ClientIP()})
	utils.Success(c, receipt)
}

// ApproveLargeWeight 大额收购净重审核
func ApproveLargeWeight(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	uid, name := masterOperator(c)
	receipt, err := services.ApproveLargeWeight(id, uid, masterIsAdmin(c), req.Reason)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	_ = services.RecordAudit("purchase_receipt", id, receipt.SerialNo, "大额净重审核:"+req.Reason,
		services.ChangeOperator{ID: uid, Name: name, IP: c.ClientIP()})
	utils.Success(c, receipt)
}

// VoidPurchaseReceipt 作废
func VoidPurchaseReceipt(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}
	uid, name := masterOperator(c)
	if err := services.VoidReceipt(id, req.Reason, uid); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	_ = services.RecordAudit("purchase_receipt", id, "", "作废:"+req.Reason,
		services.ChangeOperator{ID: uid, Name: name, IP: c.ClientIP()})
	utils.Success(c, gin.H{"id": id})
}

// SyncPurchaseReceipts 离线批量同步
func SyncPurchaseReceipts(c *gin.Context) {
	var req struct {
		Items []services.ReceiptInput `json:"items"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, _ := masterOperator(c)
	results := services.SyncReceipts(req.Items, uid)
	var failed int
	for _, r := range results {
		if r.Error != "" {
			failed++
		}
	}
	utils.SuccessWithMsg(c, "同步完成", gin.H{"results": results, "failed": failed})
}

// GetPurchaseReport 收购日报
func GetPurchaseReport(c *gin.Context) {
	start, end, ok := reportRange(c)
	if !ok {
		return
	}
	report, err := services.BuildPurchaseReport(start, end)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, report)
}

// ExportInspectionRecords 进货查验记录导出
func ExportInspectionRecords(c *gin.Context) {
	start, end, ok := reportRange(c)
	if !ok {
		return
	}
	rows, err := services.InspectionRecordRows(start, end)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	f, err := services.NewXLSX("进货查验记录", services.InspectionRecordHeaders(), rows)
	if err != nil {
		utils.Fail(c, 500, "导出失败")
		return
	}
	serveXLSX(c, "进货查验记录.xlsx", f)
}

func reportRange(c *gin.Context) (time.Time, time.Time, bool) {
	startStr := c.Query("start")
	endStr := c.Query("end")
	if startStr == "" || endStr == "" {
		utils.Fail(c, 400, "请提供 start 与 end（YYYY-MM-DD）")
		return time.Time{}, time.Time{}, false
	}
	start, err := time.ParseInLocation("2006-01-02", startStr, time.Local)
	if err != nil {
		utils.Fail(c, 400, "start 格式应为 YYYY-MM-DD")
		return time.Time{}, time.Time{}, false
	}
	end, err := time.ParseInLocation("2006-01-02", endStr, time.Local)
	if err != nil {
		utils.Fail(c, 400, "end 格式应为 YYYY-MM-DD")
		return time.Time{}, time.Time{}, false
	}
	if end.Before(start) {
		utils.Fail(c, 400, "结束日期不能早于开始日期")
		return time.Time{}, time.Time{}, false
	}
	return start, end, true
}

// ==================== 结算 ====================

// GetSettlementList 结算单列表
func GetSettlementList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	sid, _ := strconv.Atoi(c.Query("supplier_id"))
	list, total, err := services.ListSettlements(uint(sid), c.Query("status"), c.Query("start"), c.Query("end"), page, pageSize)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetSettlement 结算单详情
func GetSettlement(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	row, items, err := services.GetSettlement(id)
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, gin.H{"settlement": row, "items": items})
}

// CreateSettlement 批量结算
func CreateSettlement(c *gin.Context) {
	var req services.SettlementInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	uid, name := masterOperator(c)
	s, err := services.CreateSettlement(req, uid)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	_ = services.RecordAudit("settlement", s.ID, s.SerialNo, "创建结算",
		services.ChangeOperator{ID: uid, Name: name, IP: c.ClientIP()})
	utils.Success(c, s)
}

// AuditSettlement 审核结算单
func AuditSettlement(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	uid, name := masterOperator(c)
	s, err := services.AuditSettlement(id, uid, masterIsAdmin(c), req.Reason)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	_ = services.RecordAudit("settlement", id, s.SerialNo, "审核:"+req.Reason,
		services.ChangeOperator{ID: uid, Name: name, IP: c.ClientIP()})
	utils.Success(c, s)
}

// AddSettlementPayment 登记付款
func AddSettlementPayment(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var req struct {
		Amount    float64 `json:"amount"`
		PayMethod string  `json:"pay_method"`
		VoucherNo string  `json:"voucher_no"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}
	if err := services.AddSettlementPayment(id, req.Amount, req.PayMethod, req.VoucherNo); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	uid, name := masterOperator(c)
	serialNo := ""
	if row, _, err := services.GetSettlement(id); err == nil {
		serialNo = row.Settlement.SerialNo
	}
	_ = services.RecordAudit("settlement", id, serialNo, "登记付款:"+req.PayMethod,
		services.ChangeOperator{ID: uid, Name: name, IP: c.ClientIP()})
	utils.Success(c, gin.H{"id": id})
}
