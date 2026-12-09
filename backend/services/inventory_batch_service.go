package services

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"qm-erp/database"
	"qm-erp/models"

	"gorm.io/gorm"
)

// 期初批次导入列（表头顺序即模板顺序）。
var initialBatchHeaders = []string{"物料编码", "仓库编码", "库位编码", "数量", "生产日期", "有效期至", "旧批次号"}

// InitialBatchHeaders 返回期初导入模板表头。
func InitialBatchHeaders() []string {
	return append([]string{}, initialBatchHeaders...)
}

// initialBatchRow 已校验的一行。
type initialBatchRow struct {
	material   models.Material
	warehouse  models.Warehouse
	location   models.WarehouseLocation
	qty        float64
	production *time.Time
	expiry     *time.Time
	oldBatchNo string
}

// ImportInitialBatches 期初批次导入：建立历史库存批次（is_history=true）并生成旧号→新号映射。
func ImportInitialBatches(rows [][]string, operator uint) (int, []ImportIssue, error) {
	if len(rows) < 2 {
		return 0, nil, errors.New("Excel 至少需要表头与一行数据")
	}
	idx := HeaderIndex(rows[0])
	if _, ok := idx["物料编码"]; !ok {
		return 0, nil, errors.New("模板缺少「物料编码」列")
	}

	issues := make([]ImportIssue, 0)
	parsed := make([]initialBatchRow, 0, len(rows)-1)
	for i, row := range rows[1:] {
		rowNo := i + 2
		if strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		item := initialBatchRow{oldBatchNo: Cell(row, idx, "旧批次号")}

		if err := database.DB.Where("code = ?", Cell(row, idx, "物料编码")).First(&item.material).Error; err != nil {
			issues = append(issues, ImportIssue{Row: rowNo, Message: "物料编码不存在"})
			continue
		}
		if err := database.DB.Where("code = ?", Cell(row, idx, "仓库编码")).First(&item.warehouse).Error; err != nil {
			issues = append(issues, ImportIssue{Row: rowNo, Message: "仓库编码不存在"})
			continue
		}
		if code := Cell(row, idx, "库位编码"); code != "" {
			if err := database.DB.Where("warehouse_id = ? AND code = ?", item.warehouse.ID, code).
				First(&item.location).Error; err != nil {
				issues = append(issues, ImportIssue{Row: rowNo, Message: "库位编码在该仓库下不存在"})
				continue
			}
		}
		qty, err := strconv.ParseFloat(Cell(row, idx, "数量"), 64)
		if err != nil || qty <= 0 {
			issues = append(issues, ImportIssue{Row: rowNo, Message: "数量必须是大于 0 的数字"})
			continue
		}
		item.qty = qty
		if d := Cell(row, idx, "生产日期"); d != "" {
			t, err := parseDate(d)
			if err != nil {
				issues = append(issues, ImportIssue{Row: rowNo, Message: "生产日期格式应为 YYYY-MM-DD"})
				continue
			}
			item.production = &t
		}
		if d := Cell(row, idx, "有效期至"); d != "" {
			t, err := parseDate(d)
			if err != nil {
				issues = append(issues, ImportIssue{Row: rowNo, Message: "有效期格式应为 YYYY-MM-DD"})
				continue
			}
			item.expiry = &t
		}
		if item.production != nil && item.expiry != nil && item.expiry.Before(*item.production) {
			issues = append(issues, ImportIssue{Row: rowNo, Message: "有效期不能早于生产日期"})
			continue
		}
		parsed = append(parsed, item)
	}
	if len(issues) > 0 {
		return 0, issues, nil
	}

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		for _, row := range parsed {
			code, err := masterCode(tx, "inventory_batches", "batch_no", "INIT", 6)
			if err != nil {
				return err
			}
			batch := &models.InventoryBatch{
				BatchNo:        code,
				MaterialID:     row.material.ID,
				WarehouseID:    row.warehouse.ID,
				LocationID:     row.location.ID,
				Qty:            row.qty,
				AvailableQty:   row.qty,
				ProductionDate: row.production,
				ExpiryDate:     row.expiry,
				QcStatus:       models.QcStatusQualified,
				StockStatus:    models.StockStatusNormal,
				SourceType:     models.BatchSourceInitial,
				IsHistory:      true,
				InDate:         time.Now(),
				Remark:         "期初库存导入",
			}
			if err := tx.Create(batch).Error; err != nil {
				return err
			}
			txn := &models.InventoryTxn{
				BatchID:     batch.ID,
				DocNo:       batch.BatchNo,
				TxnType:     "期初导入",
				Qty:         row.qty,
				BeforeQty:   0,
				AfterQty:    row.qty,
				WarehouseID: row.warehouse.ID,
				SourceType:  models.BatchSourceInitial,
				SourceNo:    batch.BatchNo,
				OperatorID:  operator,
				OccurredAt:  time.Now(),
			}
			if err := tx.Create(txn).Error; err != nil {
				return err
			}
			if row.oldBatchNo != "" {
				mapping := &models.BatchMapping{
					OldBatchNo:     row.oldBatchNo,
					NewBatchNo:     batch.BatchNo,
					MaterialID:     row.material.ID,
					Qty:            row.qty,
					ProductionDate: row.production,
					ExpiryDate:     row.expiry,
					Source:         "期初导入",
					ImportedBy:     operator,
				}
				if err := tx.Create(mapping).Error; err != nil {
					return fmt.Errorf("旧批次号 %s 映射失败（可能重复）: %w", row.oldBatchNo, err)
				}
			}
		}
		return nil
	})
	if err != nil {
		return 0, nil, err
	}
	return len(parsed), nil, nil
}
