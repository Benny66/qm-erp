package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"qm-erp/database"
	"qm-erp/models"

	"gorm.io/gorm"
)

// 盘点单状态。
const (
	CheckStatusDraft    = "草稿"
	CheckStatusApproved = "已审核"
)

// BatchQuery 批次台账查询条件。
type BatchQuery struct {
	Keyword     string
	MaterialID  uint
	WarehouseID uint
	QcStatus    string
	StockStatus string
	Expiry      string // 30 / 60 / 90 / expired
	Start       string
	End         string
	Page        int
	Size        int
}

// BatchRow 批次展示行：补主数据名、库龄与效期分档。
type BatchRow struct {
	models.InventoryBatch
	MaterialName  string `json:"material_name"`
	MaterialCode  string `json:"material_code"`
	MaterialUnit  string `json:"material_unit"`
	WarehouseName string `json:"warehouse_name"`
	LocationCode  string `json:"location_code"`
	AgeDays       int    `json:"age_days"`
	DaysToExpiry  *int   `json:"days_to_expiry"`
}

// ListBatches 批次台账分页。
func ListBatches(q BatchQuery, scope *models.DataScope) ([]BatchRow, int64, error) {
	query := database.DB.Model(&models.InventoryBatch{})
	query = ApplyDataScope(query, scope, ScopeColumns{Warehouse: "inventory_batches.warehouse_id"})
	query = FilterLike(query, []string{"batch_no", "source_no", "supplier_batch_no"}, q.Keyword)
	if q.MaterialID > 0 {
		query = query.Where("material_id = ?", q.MaterialID)
	}
	if q.WarehouseID > 0 {
		query = query.Where("warehouse_id = ?", q.WarehouseID)
	}
	query = FilterEq(query, "qc_status", q.QcStatus)
	query = FilterEq(query, "stock_status", q.StockStatus)
	if q.Start != "" {
		if t, err := parseDate(q.Start); err == nil {
			query = query.Where("in_date >= ?", t)
		}
	}
	if q.End != "" {
		if t, err := parseDate(q.End); err == nil {
			query = query.Where("in_date < ?", t.AddDate(0, 0, 1))
		}
	}
	if q.Expiry != "" {
		today := normalizeDate(time.Now())
		switch q.Expiry {
		case "expired":
			query = query.Where("expiry_date IS NOT NULL AND expiry_date < ?", today)
		case "30":
			query = query.Where("expiry_date >= ? AND expiry_date < ?", today, today.AddDate(0, 0, 30))
		case "60":
			query = query.Where("expiry_date >= ? AND expiry_date < ?", today, today.AddDate(0, 0, 60))
		case "90":
			query = query.Where("expiry_date >= ? AND expiry_date < ?", today, today.AddDate(0, 0, 90))
		}
	}
	query = query.Order("id DESC")

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, size := normalizePage(q.Page, q.Size)
	rows := make([]models.InventoryBatch, 0)
	if err := query.Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return decorateBatches(rows), total, nil
}

// AllBatches 导出用：不分页但有上限。
func AllBatches(q BatchQuery, scope *models.DataScope) ([]BatchRow, error) {
	q.Page, q.Size = 1, 5000
	rows, _, err := ListBatches(q, scope)
	return rows, err
}

func decorateBatches(rows []models.InventoryBatch) []BatchRow {
	if len(rows) == 0 {
		return []BatchRow{}
	}
	matIDs := make([]uint, 0, len(rows))
	whIDs := make([]uint, 0, len(rows))
	locIDs := make([]uint, 0, len(rows))
	for _, r := range rows {
		matIDs = append(matIDs, r.MaterialID)
		whIDs = append(whIDs, r.WarehouseID)
		if r.LocationID > 0 {
			locIDs = append(locIDs, r.LocationID)
		}
	}
	materials := make([]models.Material, 0)
	warehouses := make([]models.Warehouse, 0)
	locations := make([]models.WarehouseLocation, 0)
	database.DB.Where("id IN ?", matIDs).Find(&materials)
	database.DB.Where("id IN ?", whIDs).Find(&warehouses)
	if len(locIDs) > 0 {
		database.DB.Where("id IN ?", locIDs).Find(&locations)
	}
	matMap := make(map[uint]models.Material, len(materials))
	for _, m := range materials {
		matMap[m.ID] = m
	}
	whMap := make(map[uint]string, len(warehouses))
	for _, w := range warehouses {
		whMap[w.ID] = w.Name
	}
	locMap := make(map[uint]string, len(locations))
	for _, l := range locations {
		locMap[l.ID] = l.Code
	}
	today := normalizeDate(time.Now())
	out := make([]BatchRow, 0, len(rows))
	for _, r := range rows {
		row := BatchRow{
			InventoryBatch: r,
			MaterialName:   matMap[r.MaterialID].Name,
			MaterialCode:   matMap[r.MaterialID].Code,
			MaterialUnit:   matMap[r.MaterialID].BaseUnit,
			WarehouseName:  whMap[r.WarehouseID],
			LocationCode:   locMap[r.LocationID],
			AgeDays:        int(today.Sub(normalizeDate(r.InDate)).Hours() / 24),
		}
		if r.ExpiryDate != nil {
			days := int(normalizeDate(*r.ExpiryDate).Sub(today).Hours() / 24)
			row.DaysToExpiry = &days
		}
		out = append(out, row)
	}
	return out
}

// GetBatch 批次详情 + 流水。
func GetBatch(id uint) (*BatchRow, []models.InventoryTxn, error) {
	var b models.InventoryBatch
	if err := database.DB.First(&b, id).Error; err != nil {
		return nil, nil, errors.New("批次不存在")
	}
	rows := decorateBatches([]models.InventoryBatch{b})
	txns := make([]models.InventoryTxn, 0)
	if err := database.DB.Where("batch_id = ?", id).Order("id DESC").Find(&txns).Error; err != nil {
		return nil, nil, err
	}
	return &rows[0], txns, nil
}

// FreezeBatch 冻结 / 解冻：冻结后可用量归零，解冻恢复为 qty-allocated。
func FreezeBatch(id uint, freeze bool, reason string, operator uint) error {
	var b models.InventoryBatch
	if err := database.DB.First(&b, id).Error; err != nil {
		return errors.New("批次不存在")
	}
	if freeze && b.StockStatus == models.StockStatusFrozen {
		return errors.New("批次已冻结")
	}
	if !freeze && b.StockStatus != models.StockStatusFrozen {
		return errors.New("批次未冻结")
	}
	if freeze && strings.TrimSpace(reason) == "" {
		return errors.New("冻结必须填写原因")
	}
	if !freeze && b.ExpiryDate != nil && b.ExpiryDate.Before(normalizeDate(time.Now())) {
		return errors.New("批次已过期，不能解冻；请按报废/处置流程处理")
	}
	if b.Qty <= 0 {
		return errors.New("批次已无库存，不能冻结")
	}
	target := models.StockStatusNormal
	available := b.Qty - b.AllocatedQty
	if freeze {
		target = models.StockStatusFrozen
		available = 0
	}
	err := database.DB.Model(&models.InventoryBatch{}).Where("id = ?", id).
		Updates(map[string]any{"stock_status": target, "available_qty": available}).Error
	if err != nil {
		return err
	}
	action := "解冻"
	if freeze {
		action = "冻结"
	}
	return RecordAudit("inventory_batch", id, b.BatchNo, action+":"+reason,
		ChangeOperator{ID: operator})
}

// CreateCheck 盘点单：按仓库快照账面数量，实盘默认等于账面。
func CreateCheck(warehouseID uint, operator uint, remark string) (*models.InventoryCheck, error) {
	if warehouseID == 0 {
		return nil, errors.New("请选择盘点仓库")
	}
	var wh models.Warehouse
	if err := database.DB.First(&wh, warehouseID).Error; err != nil {
		return nil, errors.New("仓库不存在")
	}
	check := models.InventoryCheck{
		WarehouseID: warehouseID, Status: CheckStatusDraft,
		CreatedBy: operator, Remark: remark,
	}
	batches := make([]models.InventoryBatch, 0)
	if err := database.DB.Where("warehouse_id = ? AND qty > 0", warehouseID).Find(&batches).Error; err != nil {
		return nil, err
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		serial, e := Next(tx, EntityStocktake, time.Now())
		if e != nil {
			return e
		}
		check.SerialNo = serial
		if err := tx.Create(&check).Error; err != nil {
			return err
		}
		for _, b := range batches {
			item := models.InventoryCheckItem{
				CheckID: check.ID, BatchID: b.ID, BatchNo: b.BatchNo,
				BookQty: b.Qty, ActualQty: b.Qty, DiffQty: 0,
			}
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &check, nil
}

// CheckInput 实盘保存。
type CheckInput struct {
	Items []CheckItemInput `json:"items"`
}

// CheckItemInput 单行实盘。
type CheckItemInput struct {
	ID         uint    `json:"id"`
	ActualQty  float64 `json:"actual_qty"`
	DiffReason string  `json:"diff_reason"`
}

// SaveCheck 录入实盘（仅草稿可改）。
func SaveCheck(id uint, in CheckInput, operator uint) error {
	var check models.InventoryCheck
	if err := database.DB.First(&check, id).Error; err != nil {
		return errors.New("盘点单不存在")
	}
	if check.Status != CheckStatusDraft {
		return errors.New("只有草稿盘点单可以录入")
	}
	for _, it := range in.Items {
		if it.ActualQty < 0 {
			return errors.New("实盘数量不能为负数")
		}
		var item models.InventoryCheckItem
		if err := database.DB.Where("id = ? AND check_id = ?", it.ID, id).First(&item).Error; err != nil {
			return errors.New("盘点明细不存在")
		}
		diff := round2(it.ActualQty - item.BookQty)
		if diff != 0 && strings.TrimSpace(it.DiffReason) == "" {
			return errors.New("存在差异的明细必须填写原因")
		}
		if err := database.DB.Model(&item).Updates(map[string]any{
			"actual_qty": it.ActualQty, "diff_qty": diff, "diff_reason": it.DiffReason,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

// GetCheck 盘点单 + 明细。
func GetCheck(id uint) (*models.InventoryCheck, []models.InventoryCheckItem, error) {
	var check models.InventoryCheck
	if err := database.DB.First(&check, id).Error; err != nil {
		return nil, nil, errors.New("盘点单不存在")
	}
	items := make([]models.InventoryCheckItem, 0)
	if err := database.DB.Where("check_id = ?", id).Order("id ASC").Find(&items).Error; err != nil {
		return nil, nil, err
	}
	return &check, items, nil
}

// ListChecks 盘点单分页。
func ListChecks(warehouseID uint, status string, page, size int) ([]models.InventoryCheck, int64, error) {
	q := database.DB.Model(&models.InventoryCheck{})
	if warehouseID > 0 {
		q = q.Where("warehouse_id = ?", warehouseID)
	}
	q = FilterEq(q, "status", status)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	p, s := normalizePage(page, size)
	rows := make([]models.InventoryCheck, 0)
	err := q.Order("id DESC").Offset((p - 1) * s).Limit(s).Find(&rows).Error
	return rows, total, err
}

// ApproveCheck 审核盘点：审核人≠录入人，差异写调整流水并更新批次余额。
func ApproveCheck(id uint, operator uint) error {
	var check models.InventoryCheck
	if err := database.DB.First(&check, id).Error; err != nil {
		return errors.New("盘点单不存在")
	}
	if check.Status != CheckStatusDraft {
		return errors.New("只有草稿盘点单可以审核")
	}
	if check.CreatedBy == operator {
		return errors.New("审核人不能是录入人")
	}
	items := make([]models.InventoryCheckItem, 0)
	if err := database.DB.Where("check_id = ?", id).Find(&items).Error; err != nil {
		return err
	}
	now := time.Now()
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			if item.DiffQty == 0 {
				continue
			}
			var b models.InventoryBatch
			if err := tx.First(&b, item.BatchID).Error; err != nil {
				return fmt.Errorf("批次 %s 不存在", item.BatchNo)
			}
			after := round2(b.Qty + item.DiffQty)
			if after < 0 {
				return fmt.Errorf("批次 %s 调整后为负，请先核对", b.BatchNo)
			}
			txn := models.InventoryTxn{
				BatchID: b.ID, DocNo: check.SerialNo, TxnType: "盘点调整",
				Qty: item.DiffQty, BeforeQty: b.Qty, AfterQty: after,
				WarehouseID: b.WarehouseID, SourceType: "盘点单", SourceNo: check.SerialNo,
				OperatorID: operator, OccurredAt: now, Remark: item.DiffReason,
			}
			if err := tx.Create(&txn).Error; err != nil {
				return err
			}
			if err := tx.Model(&b).Updates(map[string]any{
				"qty": after, "available_qty": after - b.AllocatedQty,
			}).Error; err != nil {
				return err
			}
		}
		return tx.Model(&check).Updates(map[string]any{
			"status": CheckStatusApproved, "audited_by": operator, "audited_at": &now,
		}).Error
	})
	if err != nil {
		return err
	}
	return RecordAudit("inventory_check", id, check.SerialNo, "审核盘点", ChangeOperator{ID: operator})
}

func round2(v float64) float64 {
	return float64(int64(v*100+0.5*sign(v))) / 100
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}
