package services

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"qm-erp/config"
	"qm-erp/database"
	"qm-erp/models"

	"gorm.io/gorm"
)

// ReceiptInput 收购开单入参（PC 与移动端共用）。
type ReceiptInput struct {
	ClientUUID     string    `json:"client_uuid"`
	PurchasedAt    time.Time `json:"purchased_at"`
	Point          string    `json:"point"`
	SupplierID     uint      `json:"supplier_id"`
	MaterialID     uint      `json:"material_id"`
	Variety        string    `json:"variety"`
	Origin         string    `json:"origin"`
	HarvestDate    time.Time `json:"harvest_date"`
	Grade          string    `json:"grade"`
	GrossWeight    float64   `json:"gross_weight"`
	TareWeight     float64   `json:"tare_weight"`
	ImpurityWeight float64   `json:"impurity_weight"`
	ImpurityReason string    `json:"impurity_reason"`
	UnitPrice      float64   `json:"unit_price"`
	PriceReason    string    `json:"price_reason"`
	SettleType     string    `json:"settle_type"`
	Remark         string    `json:"remark"`
}

// ReceiptRow 列表/详情行（带供应商、物料名称）。
type ReceiptRow struct {
	models.PurchaseReceipt
	SupplierName              string `json:"supplier_name"`
	SupplierAddr              string `json:"supplier_address"`
	SupplierPhone             string `json:"supplier_phone"`
	MaterialName              string `json:"material_name"`
	MaterialSpec              string `json:"material_spec"`
	CreatedByName             string `json:"created_by_name"`
	InspectorName             string `json:"inspector_name"`
	LargeWeightApprovedByName string `json:"large_weight_approved_by_name"`
}

// ReceiptQuery 收购单查询条件。
type ReceiptQuery struct {
	Keyword      string
	Status       string
	Conclusion   string
	SettleStatus string
	SupplierID   uint
	Point        string
	Start        string
	End          string
	Page         int
	Size         int
}

// CreatePurchaseReceipt 开单：净重计算 + 自动取价 + 待检。client_uuid 幂等。
func CreatePurchaseReceipt(input ReceiptInput, operator uint) (*models.PurchaseReceipt, bool, error) {
	if strings.TrimSpace(input.ClientUUID) != "" {
		var existing models.PurchaseReceipt
		if err := database.DB.Where("client_uuid = ?", input.ClientUUID).First(&existing).Error; err == nil {
			return &existing, true, nil
		}
	}
	receipt, err := buildReceipt(input, operator)
	if err != nil {
		return nil, false, err
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		no, e := Next(tx, EntityPurchaseReceipt, receipt.PurchasedAt)
		if e != nil {
			return e
		}
		receipt.SerialNo = no
		return tx.Create(receipt).Error
	})
	if err != nil {
		// 并发重复上传：唯一索引兜底后回读已有单据
		if strings.TrimSpace(input.ClientUUID) != "" {
			var existing models.PurchaseReceipt
			if e := database.DB.Where("client_uuid = ?", input.ClientUUID).First(&existing).Error; e == nil {
				return &existing, true, nil
			}
		}
		return nil, false, err
	}
	return receipt, false, nil
}

func buildReceipt(input ReceiptInput, operator uint) (*models.PurchaseReceipt, error) {
	if input.PurchasedAt.IsZero() {
		input.PurchasedAt = time.Now()
	}
	var supplier models.Supplier
	if err := database.DB.First(&supplier, input.SupplierID).Error; err != nil {
		return nil, errors.New("供应商不存在")
	}
	if supplier.Status != 1 {
		return nil, errors.New("供应商已停用，不能开单")
	}
	if supplier.AssessmentStatus == models.SupplierAssessmentSuspended ||
		supplier.AssessmentStatus == models.SupplierAssessmentBlacklist {
		return nil, fmt.Errorf("供应商评估状态为「%s」，禁止开单", supplier.AssessmentStatus)
	}
	var material models.Material
	if err := database.DB.First(&material, input.MaterialID).Error; err != nil {
		return nil, errors.New("物料不存在")
	}
	if material.Category != models.MaterialCategoryFresh {
		return nil, errors.New("收购单只能选鲜果类物料")
	}
	if !validGrade(input.Grade) {
		return nil, errors.New("收购等级不合法")
	}
	if input.GrossWeight <= 0 {
		return nil, errors.New("毛重必须大于 0")
	}
	if input.TareWeight < 0 || input.ImpurityWeight < 0 {
		return nil, errors.New("皮重与扣杂不能为负数")
	}
	net := money(input.GrossWeight - input.TareWeight - input.ImpurityWeight)
	if net <= 0 {
		return nil, errors.New("净重必须大于 0（毛重-皮重-扣杂）")
	}
	if input.ImpurityWeight > 0 && strings.TrimSpace(input.ImpurityReason) == "" {
		return nil, errors.New("有扣杂时必须填写扣杂原因")
	}
	switch input.SettleType {
	case models.SettleTypeCash, models.SettleTypeCoop, "账期":
	default:
		return nil, errors.New("结算方式不合法")
	}
	variety := strings.TrimSpace(input.Variety)
	if variety == "" {
		variety = material.Variety
	}
	if variety == "" {
		return nil, errors.New("鲜果物料未维护品种，请先补全物料或手工填写品种")
	}

	quote, err := ResolvePrice(variety, input.Grade, input.PurchasedAt, input.UnitPrice, 0)
	if err != nil {
		return nil, err
	}
	if quote.PendingApproval && strings.TrimSpace(input.PriceReason) == "" {
		return nil, errors.New("改价偏离超过阈值，必须填写改价原因")
	}
	receipt := &models.PurchaseReceipt{
		ClientUUID:           strings.TrimSpace(input.ClientUUID),
		PurchasedAt:          input.PurchasedAt,
		Point:                input.Point,
		SupplierID:           input.SupplierID,
		MaterialID:           input.MaterialID,
		Variety:              variety,
		Origin:               input.Origin,
		HarvestDate:          input.HarvestDate,
		Grade:                input.Grade,
		GrossWeight:          money(input.GrossWeight),
		TareWeight:           money(input.TareWeight),
		ImpurityWeight:       money(input.ImpurityWeight),
		ImpurityReason:       input.ImpurityReason,
		NetWeight:            net,
		UnitPrice:            quote.UnitPrice,
		Amount:               money(net * quote.UnitPrice),
		PriceSource:          quote.Source,
		DeviationRatio:       quote.DeviationRatio,
		PriceReason:          input.PriceReason,
		PricePendingApproval: quote.PendingApproval,
		LargeWeightPending:   largeWeightExceeded(net),
		Conclusion:           models.ConclusionPending,
		SettleType:           input.SettleType,
		SettleStatus:         models.SettleStatusUnpaid,
		Status:               models.ReceiptStatusWeighed,
		CreatedBy:            operator,
		Remark:               input.Remark,
	}
	return receipt, nil
}

// largeWeightExceeded 判断单笔净重是否触发主管审核（PRD BR-M2-05）。
func largeWeightExceeded(net float64) bool {
	threshold := config.GlobalConfig.Purchase.LargeWeightKg
	if threshold <= 0 {
		threshold = 5000
	}
	return net > threshold
}

// UpdatePurchaseReceipt 修改未审核单据（重量/等级/改价）。
func UpdatePurchaseReceipt(id uint, input ReceiptInput, operator uint) error {
	var old models.PurchaseReceipt
	if err := database.DB.First(&old, id).Error; err != nil {
		return errors.New("收购单不存在")
	}
	if old.Status != models.ReceiptStatusWeighed {
		return errors.New("只有「已过磅」状态的收购单可以修改")
	}
	updated, err := buildReceipt(input, operator)
	if err != nil {
		return err
	}
	old.SupplierID = updated.SupplierID
	old.MaterialID = updated.MaterialID
	old.Variety = updated.Variety
	old.Origin = updated.Origin
	old.HarvestDate = updated.HarvestDate
	old.Grade = updated.Grade
	old.GrossWeight = updated.GrossWeight
	old.TareWeight = updated.TareWeight
	old.ImpurityWeight = updated.ImpurityWeight
	old.ImpurityReason = updated.ImpurityReason
	old.NetWeight = updated.NetWeight
	old.UnitPrice = updated.UnitPrice
	old.Amount = updated.Amount
	old.PriceSource = updated.PriceSource
	old.DeviationRatio = updated.DeviationRatio
	old.PriceReason = updated.PriceReason
	old.PricePendingApproval = updated.PricePendingApproval
	// 净重变化后原主管审批失效，必须重新审核。
	old.LargeWeightPending = updated.LargeWeightPending
	old.LargeWeightApprovedBy = 0
	old.LargeWeightApprovedAt = nil
	old.SettleType = updated.SettleType
	old.Remark = updated.Remark
	old.Point = updated.Point
	return database.DB.Save(&old).Error
}

// ListPurchaseReceipts 分页查询收购单（补供应商/物料名称）。
func ListPurchaseReceipts(q ReceiptQuery) ([]ReceiptRow, int64, error) {
	query := database.DB.Model(&models.PurchaseReceipt{})
	query = FilterLike(query, []string{"serial_no", "batch_no", "point"}, q.Keyword)
	query = FilterEq(query, "status", q.Status)
	query = FilterEq(query, "conclusion", q.Conclusion)
	query = FilterEq(query, "settle_status", q.SettleStatus)
	query = FilterEq(query, "point", q.Point)
	if q.SupplierID > 0 {
		query = query.Where("supplier_id = ?", q.SupplierID)
	}
	if q.Start != "" {
		if t, err := parseDate(q.Start); err == nil {
			query = query.Where("purchased_at >= ?", t)
		}
	}
	if q.End != "" {
		if t, err := parseDate(q.End); err == nil {
			query = query.Where("purchased_at < ?", t.AddDate(0, 0, 1))
		}
	}
	query = query.Order("id DESC")

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, size := normalizePage(q.Page, q.Size)
	rows := make([]models.PurchaseReceipt, 0)
	if err := query.Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return decorateReceipts(rows), total, nil
}

// GetPurchaseReceipt 收购单详情。
func GetPurchaseReceipt(id uint) (*ReceiptRow, error) {
	var r models.PurchaseReceipt
	if err := database.DB.First(&r, id).Error; err != nil {
		return nil, errors.New("收购单不存在")
	}
	rows := decorateReceipts([]models.PurchaseReceipt{r})
	return &rows[0], nil
}

func decorateReceipts(rows []models.PurchaseReceipt) []ReceiptRow {
	if len(rows) == 0 {
		return []ReceiptRow{}
	}
	supplierIDs := make([]uint, 0, len(rows))
	materialIDs := make([]uint, 0, len(rows))
	userIDs := make([]uint, 0, len(rows))
	seenUser := map[uint]bool{}
	for _, r := range rows {
		supplierIDs = append(supplierIDs, r.SupplierID)
		materialIDs = append(materialIDs, r.MaterialID)
		for _, id := range []uint{r.CreatedBy, r.InspectorID, r.LargeWeightApprovedBy} {
			if id > 0 && !seenUser[id] {
				seenUser[id] = true
				userIDs = append(userIDs, id)
			}
		}
	}
	suppliers := make([]models.Supplier, 0)
	materials := make([]models.Material, 0)
	users := make([]models.User, 0)
	database.DB.Where("id IN ?", supplierIDs).Find(&suppliers)
	database.DB.Where("id IN ?", materialIDs).Find(&materials)
	if len(userIDs) > 0 {
		database.DB.Where("id IN ?", userIDs).Find(&users)
	}
	uMap := make(map[uint]string, len(users))
	for _, u := range users {
		name := u.RealName
		if name == "" {
			name = u.Username
		}
		uMap[u.ID] = name
	}
	sMap := make(map[uint]models.Supplier, len(suppliers))
	for _, s := range suppliers {
		sMap[s.ID] = s
	}
	mMap := make(map[uint]models.Material, len(materials))
	for _, m := range materials {
		mMap[m.ID] = m
	}
	out := make([]ReceiptRow, 0, len(rows))
	for _, r := range rows {
		row := ReceiptRow{PurchaseReceipt: r}
		if s, ok := sMap[r.SupplierID]; ok {
			row.SupplierName, row.SupplierAddr, row.SupplierPhone = s.Name, s.Address, s.Phone
		}
		if m, ok := mMap[r.MaterialID]; ok {
			row.MaterialName, row.MaterialSpec = m.Name, m.Spec
		}
		row.CreatedByName = uMap[r.CreatedBy]
		row.InspectorName = uMap[r.InspectorID]
		row.LargeWeightApprovedByName = uMap[r.LargeWeightApprovedBy]
		out = append(out, row)
	}
	return out
}

// InspectInput 验收判定入参。
type InspectInput struct {
	Conclusion   string  `json:"conclusion"` // 合格/降级/拒收
	RotRate      float64 `json:"rot_rate"`
	MoldRate     float64 `json:"mold_rate"`
	InsectRate   float64 `json:"insect_rate"`
	RejectReason string  `json:"reject_reason"`
	Disposal     string  `json:"disposal"`
	WarehouseID  uint    `json:"warehouse_id"`
	LocationID   uint    `json:"location_id"`
	Remark       string  `json:"remark"`
}

// InspectReceipt 验收：合格/降级生成鲜果批次与入库流水（事务）；拒收只留原因。
func InspectReceipt(id uint, input InspectInput, inspector uint, inspectorName string, isAdmin bool) (*models.PurchaseReceipt, error) {
	var r models.PurchaseReceipt
	if err := database.DB.First(&r, id).Error; err != nil {
		return nil, errors.New("收购单不存在")
	}
	if r.Status != models.ReceiptStatusWeighed {
		return nil, errors.New("只有「已过磅」状态可以验收")
	}
	if r.PricePendingApproval && !isAdmin {
		return nil, errors.New("该单改价待审批，需管理员审批后才能验收")
	}
	if r.LargeWeightPending {
		return nil, errors.New("该单为大额收购，需主管审核净重后才能验收")
	}
	if r.CreatedBy == inspector && !isAdmin {
		return nil, errors.New("制单人与验收人不能是同一人（超管除外）")
	}
	switch input.Conclusion {
	case models.ConclusionQualified, models.ConclusionDowngrade, models.ConclusionRejected:
	default:
		return nil, errors.New("验收结论不合法")
	}
	now := time.Now()
	if input.Conclusion == models.ConclusionRejected {
		if strings.TrimSpace(input.RejectReason) == "" {
			return nil, errors.New("拒收必须填写原因")
		}
		if strings.TrimSpace(input.Disposal) == "" {
			return nil, errors.New("拒收必须填写处置方式")
		}
		r.Conclusion = models.ConclusionRejected
		r.RejectReason = input.RejectReason
		r.Disposal = input.Disposal
		r.Status = models.ReceiptStatusRejected
		r.InspectorID = inspector
		r.InspectedAt = &now
		r.RotRate, r.MoldRate, r.InsectRate = input.RotRate, input.MoldRate, input.InsectRate
		return &r, database.DB.Save(&r).Error
	}

	var warehouse models.Warehouse
	if err := database.DB.First(&warehouse, input.WarehouseID).Error; err != nil {
		return nil, errors.New("入库仓库不存在")
	}
	if warehouse.Status != 1 {
		return nil, errors.New("入库仓库已停用")
	}
	if input.LocationID > 0 {
		var loc models.WarehouseLocation
		if err := database.DB.Where("id = ? AND warehouse_id = ?", input.LocationID, warehouse.ID).First(&loc).Error; err != nil {
			return nil, errors.New("库位不属于该仓库")
		}
	}

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		batch := &models.InventoryBatch{
			MaterialID:   r.MaterialID,
			WarehouseID:  warehouse.ID,
			LocationID:   input.LocationID,
			SupplierID:   r.SupplierID,
			Qty:          r.NetWeight,
			AvailableQty: r.NetWeight,
			QcStatus:     models.QcStatusQualified,
			StockStatus:  models.StockStatusNormal,
			SourceType:   models.BatchSourcePurchase,
			SourceID:     r.ID,
			SourceNo:     r.SerialNo,
			InDate:       now,
			Grade:        r.Grade,
			Remark:       "收购验收入库",
		}
		batchNo, err := Next(tx, EntityFreshBatch, now)
		if err != nil {
			return err
		}
		batch.BatchNo = batchNo
		if err := tx.Create(batch).Error; err != nil {
			return err
		}
		docNo, err := Next(tx, EntityStockIn, now)
		if err != nil {
			return err
		}
		txn := &models.InventoryTxn{
			BatchID:     batch.ID,
			DocNo:       docNo,
			TxnType:     "收购入库",
			Qty:         r.NetWeight,
			BeforeQty:   0,
			AfterQty:    r.NetWeight,
			WarehouseID: warehouse.ID,
			SourceType:  models.BatchSourcePurchase,
			SourceNo:    r.SerialNo,
			OperatorID:  inspector,
			OccurredAt:  now,
		}
		if err := tx.Create(txn).Error; err != nil {
			return err
		}
		r.Conclusion = input.Conclusion
		r.BatchNo = batch.BatchNo
		r.Status = models.ReceiptStatusInStock
		r.InspectorID = inspector
		r.InspectedAt = &now
		r.RotRate, r.MoldRate, r.InsectRate = input.RotRate, input.MoldRate, input.InsectRate
		return tx.Save(&r).Error
	})
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// ApproveLargeWeight 主管审核大额收购净重；审核人不能是制单人（超管除外）。
func ApproveLargeWeight(id, auditor uint, isAdmin bool, reason string) (*models.PurchaseReceipt, error) {
	var r models.PurchaseReceipt
	if err := database.DB.First(&r, id).Error; err != nil {
		return nil, errors.New("收购单不存在")
	}
	if r.Status != models.ReceiptStatusWeighed {
		return nil, errors.New("只有「已过磅」状态的收购单可以审核净重")
	}
	if !r.LargeWeightPending {
		return nil, errors.New("该单无需大额审核")
	}
	if r.CreatedBy == auditor && !isAdmin {
		return nil, errors.New("制单人与大额审核人不能是同一人（超管除外）")
	}
	now := time.Now()
	if err := database.DB.Model(&r).Updates(map[string]any{
		"large_weight_pending":     false,
		"large_weight_approved_by": auditor,
		"large_weight_approved_at": &now,
	}).Error; err != nil {
		return nil, err
	}
	r.LargeWeightPending = false
	r.LargeWeightApprovedBy = auditor
	r.LargeWeightApprovedAt = &now
	return &r, nil
}

// VoidReceipt 作废：仅未入库、未结算的单据。
func VoidReceipt(id uint, reason string, operator uint) error {
	var r models.PurchaseReceipt
	if err := database.DB.First(&r, id).Error; err != nil {
		return errors.New("收购单不存在")
	}
	if r.Status != models.ReceiptStatusWeighed && r.Status != models.ReceiptStatusRejected {
		return errors.New("只有未入库的收购单可以作废")
	}
	if strings.TrimSpace(reason) == "" {
		return errors.New("作废必须填写原因")
	}
	r.Status = models.ReceiptStatusVoid
	r.VoidReason = reason
	return database.DB.Save(&r).Error
}

// SyncReceiptResult 离线同步的单条结果。
type SyncReceiptResult struct {
	ClientUUID string `json:"client_uuid"`
	SerialNo   string `json:"serial_no"`
	ID         uint   `json:"id"`
	Duplicated bool   `json:"duplicated"`
	Error      string `json:"error"`
}

// SyncReceipts 离线批量同步：逐条事务，重复 client_uuid 返回已存在单据。
func SyncReceipts(inputs []ReceiptInput, operator uint) []SyncReceiptResult {
	results := make([]SyncReceiptResult, 0, len(inputs))
	for _, in := range inputs {
		res := SyncReceiptResult{ClientUUID: in.ClientUUID}
		receipt, dup, err := CreatePurchaseReceipt(in, operator)
		if err != nil {
			res.Error = err.Error()
			results = append(results, res)
			continue
		}
		res.ID, res.SerialNo, res.Duplicated = receipt.ID, receipt.SerialNo, dup
		results = append(results, res)
	}
	return results
}

// ==================== 结算 ====================

// SettlementInput 生成结算单入参。
type SettlementInput struct {
	SupplierID  uint    `json:"supplier_id"`
	ReceiptIDs  []uint  `json:"receipt_ids"`
	PeriodStart string  `json:"period_start"`
	PeriodEnd   string  `json:"period_end"`
	PayAmount   float64 `json:"pay_amount"`
	PayMethod   string  `json:"pay_method"`
	VoucherNo   string  `json:"voucher_no"`
	Remark      string  `json:"remark"`
}

// SettlementRow 结算单行（带供应商名）。
type SettlementRow struct {
	models.Settlement
	SupplierName  string `json:"supplier_name"`
	AuditedByName string `json:"audited_by_name"`
}

// CreateSettlement 批量结算：校验同供应商、未结算、已入库，防重复结算。
func CreateSettlement(input SettlementInput, operator uint) (*models.Settlement, error) {
	if len(input.ReceiptIDs) == 0 {
		return nil, errors.New("请选择要结算的收购单")
	}
	var supplier models.Supplier
	if err := database.DB.First(&supplier, input.SupplierID).Error; err != nil {
		return nil, errors.New("供应商不存在")
	}
	receipts := make([]models.PurchaseReceipt, 0)
	if err := database.DB.Where("id IN ?", input.ReceiptIDs).Find(&receipts).Error; err != nil {
		return nil, err
	}
	if len(receipts) != len(input.ReceiptIDs) {
		return nil, errors.New("部分收购单不存在")
	}
	total := 0.0
	for _, r := range receipts {
		if r.SupplierID != input.SupplierID {
			return nil, errors.New("只能结算同一供应商的收购单")
		}
		if r.Status != models.ReceiptStatusInStock && r.Status != models.ReceiptStatusSettled {
			return nil, fmt.Errorf("收购单 %s 未入库，不能结算", r.SerialNo)
		}
		if r.SettleStatus != models.SettleStatusUnpaid {
			return nil, fmt.Errorf("收购单 %s 已进入结算，请在同一结算单登记付款", r.SerialNo)
		}
		total += r.Amount
	}
	total = money(total)
	if input.PayAmount > 0 {
		return nil, errors.New("新建结算不能同时付款，请审核通过后再登记付款")
	}

	settlement := &models.Settlement{
		SupplierID:   input.SupplierID,
		TotalAmount:  total,
		PaidAmount:   0,
		UnpaidAmount: total,
		PayMethod:    input.PayMethod,
		VoucherNo:    input.VoucherNo,
		AuditStatus:  models.SettlementAuditPending,
		Status:       models.SettleStatusUnpaid,
		CreatedBy:    operator,
		Remark:       input.Remark,
	}
	if t, err := parseDate(input.PeriodStart); err == nil {
		settlement.PeriodStart = &t
	}
	if t, err := parseDate(input.PeriodEnd); err == nil {
		settlement.PeriodEnd = &t
	}

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		no, err := Next(tx, EntitySettlement, time.Now())
		if err != nil {
			return err
		}
		settlement.SerialNo = no
		if err := tx.Create(settlement).Error; err != nil {
			return err
		}
		for _, r := range receipts {
			item := models.SettlementItem{
				SettlementID: settlement.ID,
				ReceiptID:    r.ID,
				ReceiptNo:    r.SerialNo,
				Amount:       r.Amount,
			}
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
			updates := map[string]any{"settle_status": models.SettleStatusPartial}
			if settlement.Status == models.SettleStatusPaid {
				updates["settle_status"] = models.SettleStatusPaid
				updates["status"] = models.ReceiptStatusSettled
			}
			// 部分收款时收购单仍停留在“已入库”，付清后才流转为“已结算”。
			if err := tx.Model(&models.PurchaseReceipt{}).Where("id = ?", r.ID).
				Updates(updates).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return settlement, nil
}

func settleStatusOf(paid, total float64) string {
	switch {
	case paid <= 0:
		return models.SettleStatusUnpaid
	case paid < total:
		return models.SettleStatusPartial
	default:
		return models.SettleStatusPaid
	}
}

// AuditSettlement 审核结算单：待审核 → 已审核。审核人不能是制单人（超管除外）。
func AuditSettlement(id, auditor uint, isAdmin bool, reason string) (*models.Settlement, error) {
	var s models.Settlement
	if err := database.DB.First(&s, id).Error; err != nil {
		return nil, errors.New("结算单不存在")
	}
	if s.AuditStatus == models.SettlementAuditApproved {
		return nil, errors.New("结算单已审核")
	}
	if s.CreatedBy == auditor && !isAdmin {
		return nil, errors.New("制单人与审核人不能是同一人（超管除外）")
	}
	now := time.Now()
	if err := database.DB.Model(&s).Updates(map[string]any{
		"audit_status": models.SettlementAuditApproved,
		"audited_by":   auditor,
		"audited_at":   &now,
	}).Error; err != nil {
		return nil, err
	}
	s.AuditStatus = models.SettlementAuditApproved
	s.AuditedBy = auditor
	s.AuditedAt = &now
	return &s, nil
}

// AddSettlementPayment 登记付款（支持多次部分付款）。必须先审核。
func AddSettlementPayment(id uint, amount float64, method, voucher string) error {
	var s models.Settlement
	if err := database.DB.First(&s, id).Error; err != nil {
		return errors.New("结算单不存在")
	}
	if s.AuditStatus != models.SettlementAuditApproved {
		return errors.New("结算单尚未审核，审核通过后才能登记付款")
	}
	if amount <= 0 {
		return errors.New("付款金额必须大于 0")
	}
	if amount > s.UnpaidAmount {
		return fmt.Errorf("付款金额 %.2f 超过未付金额 %.2f", amount, s.UnpaidAmount)
	}
	s.PaidAmount = money(s.PaidAmount + amount)
	s.UnpaidAmount = money(s.TotalAmount - s.PaidAmount)
	s.Status = settleStatusOf(s.PaidAmount, s.TotalAmount)
	if method != "" {
		s.PayMethod = method
	}
	if voucher != "" {
		s.VoucherNo = voucher
	}
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&s).Error; err != nil {
			return err
		}
		// 结算单付清后同步收购单结算状态，避免明细停在“部分结算”。
		ids := make([]uint, 0)
		if err := tx.Model(&models.SettlementItem{}).
			Where("settlement_id = ?", s.ID).
			Pluck("receipt_id", &ids).Error; err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		updates := map[string]any{"settle_status": settleStatusOf(s.PaidAmount, s.TotalAmount)}
		if s.Status == models.SettleStatusPaid {
			updates["status"] = models.ReceiptStatusSettled
		}
		return tx.Model(&models.PurchaseReceipt{}).Where("id IN ?", ids).Updates(updates).Error
	})
}

// ListSettlements 结算单分页。
func ListSettlements(supplierID uint, status, start, end string, page, size int) ([]SettlementRow, int64, error) {
	q := database.DB.Model(&models.Settlement{})
	if supplierID > 0 {
		q = q.Where("supplier_id = ?", supplierID)
	}
	q = FilterEq(q, "status", status)
	if start != "" {
		if t, err := parseDate(start); err == nil {
			q = q.Where("created_at >= ?", t)
		}
	}
	if end != "" {
		if t, err := parseDate(end); err == nil {
			q = q.Where("created_at < ?", t.AddDate(0, 0, 1))
		}
	}
	q = q.Order("id DESC")
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	rows := make([]models.Settlement, 0)
	p, s := normalizePage(page, size)
	if err := q.Offset((p - 1) * s).Limit(s).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	suppliers := make([]models.Supplier, 0)
	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.SupplierID)
	}
	database.DB.Where("id IN ?", ids).Find(&suppliers)
	nameMap := make(map[uint]string, len(suppliers))
	for _, sp := range suppliers {
		nameMap[sp.ID] = sp.Name
	}
	out := make([]SettlementRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, SettlementRow{Settlement: r, SupplierName: nameMap[r.SupplierID]})
	}
	return out, total, nil
}

// GetSettlement 结算单详情（含明细）。
func GetSettlement(id uint) (*SettlementRow, []models.SettlementItem, error) {
	var s models.Settlement
	if err := database.DB.First(&s, id).Error; err != nil {
		return nil, nil, errors.New("结算单不存在")
	}
	var supplier models.Supplier
	database.DB.First(&supplier, s.SupplierID)
	row := &SettlementRow{Settlement: s, SupplierName: supplier.Name}
	if s.AuditedBy > 0 {
		var u models.User
		if err := database.DB.First(&u, s.AuditedBy).Error; err == nil {
			row.AuditedByName = u.RealName
			if row.AuditedByName == "" {
				row.AuditedByName = u.Username
			}
		}
	}
	items := make([]models.SettlementItem, 0)
	database.DB.Where("settlement_id = ?", id).Order("id ASC").Find(&items)
	return row, items, nil
}

// ==================== 报表 ====================

// PurchaseDailySummary 收购日报汇总。
type PurchaseDailySummary struct {
	Count        int64   `json:"count"`
	NetWeight    float64 `json:"net_weight"`
	Amount       float64 `json:"amount"`
	AvgPrice     float64 `json:"avg_price"`
	RejectCount  int64   `json:"reject_count"`
	RejectRate   float64 `json:"reject_rate"`
	ImpurityRate float64 `json:"impurity_rate"`
}

// PurchaseGroupRow 分组统计行。
type PurchaseGroupRow struct {
	Key       string  `json:"key"`
	Count     int64   `json:"count"`
	NetWeight float64 `json:"net_weight"`
	Amount    float64 `json:"amount"`
}

// PurchaseReport 收购日报（汇总 + 按磅点/品种/等级）。
type PurchaseReport struct {
	Summary   PurchaseDailySummary `json:"summary"`
	ByPoint   []PurchaseGroupRow   `json:"by_point"`
	ByVariety []PurchaseGroupRow   `json:"by_variety"`
	ByGrade   []PurchaseGroupRow   `json:"by_grade"`
}

// BuildPurchaseReport 按日期区间统计收购指标。
func BuildPurchaseReport(start, end time.Time) (*PurchaseReport, error) {
	base := database.DB.Model(&models.PurchaseReceipt{}).
		Where("purchased_at >= ? AND purchased_at < ?", normalizeDate(start), normalizeDate(end).AddDate(0, 0, 1))

	var summary PurchaseDailySummary
	var totalCount, rejectCount int64
	var net, amount, gross, impurity float64
	base.Count(&totalCount)
	database.DB.Model(&models.PurchaseReceipt{}).
		Where("purchased_at >= ? AND purchased_at < ?", normalizeDate(start), normalizeDate(end).AddDate(0, 0, 1)).
		Select("COALESCE(SUM(net_weight),0), COALESCE(SUM(amount),0), COALESCE(SUM(gross_weight),0), COALESCE(SUM(impurity_weight),0)").
		Row().Scan(&net, &amount, &gross, &impurity)
	database.DB.Model(&models.PurchaseReceipt{}).
		Where("purchased_at >= ? AND purchased_at < ? AND conclusion = ?", normalizeDate(start), normalizeDate(end).AddDate(0, 0, 1), models.ConclusionRejected).
		Count(&rejectCount)
	summary.Count = totalCount
	summary.NetWeight = money(net)
	summary.Amount = money(amount)
	if net > 0 {
		summary.AvgPrice = money(amount / net)
	}
	summary.RejectCount = rejectCount
	if totalCount > 0 {
		summary.RejectRate = float64(rejectCount) / float64(totalCount) * 100
	}
	if gross > 0 {
		summary.ImpurityRate = impurity / gross * 100
	}

	report := &PurchaseReport{Summary: summary}
	report.ByPoint = purchaseGroup("point", start, end)
	report.ByVariety = purchaseGroup("variety", start, end)
	report.ByGrade = purchaseGroup("grade", start, end)
	return report, nil
}

func purchaseGroup(column string, start, end time.Time) []PurchaseGroupRow {
	rows := make([]PurchaseGroupRow, 0)
	database.DB.Model(&models.PurchaseReceipt{}).
		Select(fmt.Sprintf("%s AS key, COUNT(*) AS count, COALESCE(SUM(net_weight),0) AS net_weight, COALESCE(SUM(amount),0) AS amount", column)).
		Where("purchased_at >= ? AND purchased_at < ?", normalizeDate(start), normalizeDate(end).AddDate(0, 0, 1)).
		Group(column).Order("net_weight DESC").Scan(&rows)
	return rows
}

// TodayPurchaseStats 工作台用今日三项。
func TodayPurchaseStats() (int64, float64, float64) {
	start, end := DayRange(time.Now())
	var row struct {
		Cnt   int64
		Net   float64
		Total float64
	}
	database.DB.Model(&models.PurchaseReceipt{}).
		Select("COUNT(*) AS cnt, COALESCE(SUM(net_weight),0) AS net, COALESCE(SUM(amount),0) AS total").
		Where("purchased_at >= ? AND purchased_at < ?", start, end).Scan(&row)
	return row.Cnt, row.Net, row.Total
}

// InspectionRecordHeaders 进货查验记录法定列（食品安全法第五十条）。
func InspectionRecordHeaders() []string {
	return []string{"收购单号", "进货日期", "供应商名称", "供应商地址", "联系方式", "物料名称",
		"规格", "数量(kg)", "生产日期(采收)", "批次号", "验收结论", "扣杂(kg)", "扣杂原因"}
}

// InspectionRecordRows 生成进货查验记录行。
func InspectionRecordRows(start, end time.Time) ([][]string, error) {
	rows, _, err := ListPurchaseReceipts(ReceiptQuery{
		Start: start.Format("2006-01-02"),
		End:   end.Format("2006-01-02"),
		Page:  1,
		Size:  500,
	})
	if err != nil {
		return nil, err
	}
	out := make([][]string, 0, len(rows))
	for _, r := range rows {
		harvest := ""
		if !r.HarvestDate.IsZero() {
			harvest = r.HarvestDate.Format("2006-01-02")
		}
		out = append(out, []string{
			r.SerialNo, r.PurchasedAt.Format("2006-01-02"), r.SupplierName, r.SupplierAddr, r.SupplierPhone,
			r.MaterialName, r.MaterialSpec, strconv.FormatFloat(r.NetWeight, 'f', 2, 64), harvest,
			r.BatchNo, r.Conclusion, strconv.FormatFloat(r.ImpurityWeight, 'f', 2, 64), r.ImpurityReason,
		})
	}
	return out, nil
}
