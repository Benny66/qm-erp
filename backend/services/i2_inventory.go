package services

import (
	"errors"
	"fmt"
	"time"

	"qm-erp/models"

	"gorm.io/gorm"
)

// 库存统一变更入口。所有 I-2 业务（领料、报工产出、梅坯/辅料入库）都必须经过本文件，
// 不允许控制器直接改 InventoryBatch.Qty / AvailableQty。

// OutboundContext 出库拦截上下文。四类拦截任一命中即拒绝。
type OutboundContext struct {
	Purpose      string // 领料 / 出池 / 销售 / 其他
	DocNo        string
	OperatorID   uint
	Override     bool // 陈化期未到，是否持审批放行
	OverrideBy   uint
	OverrideNote string
}

// StockInInput 新增或加固批次库存。
type StockInInput struct {
	Batch       models.InventoryBatch
	TxnType     string
	DocNo       string
	OperatorID  uint
	Relation    []models.BatchRelation
	AuditEntity string
	AuditID     uint
	AuditAction string
}

// CheckOutbound 四类出库拦截：冻结/待处理、质检不合格、已过期、陈化期未到。
// 返回批次用于后续扣减；不修改数据，调用方必须在同一事务内消费。
func CheckOutbound(tx *gorm.DB, batchID uint, qty float64, ctx OutboundContext) (*models.InventoryBatch, error) {
	if qty <= 0 {
		return nil, errors.New("出库数量必须大于 0")
	}
	var b models.InventoryBatch
	if err := tx.First(&b, batchID).Error; err != nil {
		return nil, fmt.Errorf("批次不存在：%w", err)
	}
	if b.StockStatus == models.StockStatusFrozen || b.StockStatus == models.StockStatusPending {
		return nil, fmt.Errorf("批次 %s 已%s，禁止出库", b.BatchNo, b.StockStatus)
	}
	if b.StockStatus == models.StockStatusScrapped {
		return nil, fmt.Errorf("批次 %s 已报废，禁止出库", b.BatchNo)
	}
	if b.QcStatus != models.QcStatusQualified && b.QcStatus != models.QcStatusConcession {
		return nil, fmt.Errorf("批次 %s 质检状态为%s，禁止出库", b.BatchNo, b.QcStatus)
	}
	today := normalizeDate(time.Now())
	if b.ExpiryDate != nil && b.ExpiryDate.Before(today) {
		return nil, fmt.Errorf("批次 %s 已过期，禁止出库", b.BatchNo)
	}
	if b.EarliestShipDate != nil && b.EarliestShipDate.After(today) {
		if !ctx.Override || ctx.OverrideBy == 0 {
			return nil, fmt.Errorf("批次 %s 陈化期至 %s，未到可出库日期", b.BatchNo, b.EarliestShipDate.Format("2006-01-02"))
		}
		if err := RecordChanges(tx, "inventory_batch", b.ID, b.BatchNo, []FieldChange{{Field: "early_outbound", Old: nil, New: ctx.OverrideNote}}, ChangeOperator{ID: ctx.OverrideBy}); err != nil {
			return nil, err
		}
	}
	if b.AvailableQty+0.0001 < qty {
		return nil, fmt.Errorf("批次 %s 可用量 %.2f 不足，申请 %.2f", b.BatchNo, b.AvailableQty, qty)
	}
	return &b, nil
}

// ConsumeBatch 扣减批次并写流水。必须在事务内、且在 CheckOutbound 之后调用。
func ConsumeBatch(tx *gorm.DB, b *models.InventoryBatch, qty float64, ctx OutboundContext) error {
	before := b.Qty
	after := round2(before - qty)
	if after < -0.0001 {
		return fmt.Errorf("批次 %s 库存不足", b.BatchNo)
	}
	b.Qty = after
	b.AvailableQty = round2(b.AvailableQty - qty)
	if b.AvailableQty < 0 {
		b.AvailableQty = 0
	}
	if err := tx.Save(b).Error; err != nil {
		return err
	}
	return tx.Create(&models.InventoryTxn{
		BatchID: b.ID, DocNo: ctx.DocNo, TxnType: ctx.Purpose, Qty: -qty,
		BeforeQty: before, AfterQty: after, WarehouseID: b.WarehouseID,
		SourceType: ctx.Purpose, SourceNo: ctx.DocNo, OperatorID: ctx.OperatorID,
		OccurredAt: time.Now(),
	}).Error
}

// StockIn 新增批次库存并写流水。已存在批次时只加量。
func StockIn(tx *gorm.DB, in StockInInput) (*models.InventoryBatch, error) {
	if in.Batch.BatchNo == "" || in.Batch.MaterialID == 0 || in.Batch.WarehouseID == 0 {
		return nil, errors.New("批次号、物料、仓库不能为空")
	}
	if in.Batch.Qty <= 0 {
		return nil, errors.New("入库数量必须大于 0")
	}
	var b models.InventoryBatch
	err := tx.Where("batch_no = ?", in.Batch.BatchNo).First(&b).Error
	if err == nil {
		before := b.Qty
		b.Qty = round2(b.Qty + in.Batch.Qty)
		b.AvailableQty = round2(b.AvailableQty + in.Batch.Qty)
		if err := tx.Save(&b).Error; err != nil {
			return nil, err
		}
		if err := tx.Create(&models.InventoryTxn{
			BatchID: b.ID, DocNo: in.DocNo, TxnType: in.TxnType, Qty: in.Batch.Qty,
			BeforeQty: before, AfterQty: b.Qty, WarehouseID: b.WarehouseID,
			SourceType: in.TxnType, SourceNo: in.DocNo, OperatorID: in.OperatorID, OccurredAt: time.Now(),
		}).Error; err != nil {
			return nil, err
		}
		return &b, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if in.Batch.AvailableQty == 0 {
		in.Batch.AvailableQty = in.Batch.Qty
	}
	if in.Batch.InDate.IsZero() {
		in.Batch.InDate = time.Now()
	}
	if err := tx.Create(&in.Batch).Error; err != nil {
		return nil, err
	}
	if err := tx.Create(&models.InventoryTxn{
		BatchID: in.Batch.ID, DocNo: in.DocNo, TxnType: in.TxnType, Qty: in.Batch.Qty,
		BeforeQty: 0, AfterQty: in.Batch.Qty, WarehouseID: in.Batch.WarehouseID,
		SourceType: in.TxnType, SourceNo: in.DocNo, OperatorID: in.OperatorID, OccurredAt: time.Now(),
	}).Error; err != nil {
		return nil, err
	}
	for i := range in.Relation {
		in.Relation[i].ChildBatchNo = in.Batch.BatchNo
		if in.Relation[i].SourceDocNo == "" {
			in.Relation[i].SourceDocNo = in.DocNo
		}
		if err := tx.Create(&in.Relation[i]).Error; err != nil {
			return nil, err
		}
	}
	if in.AuditEntity != "" && in.AuditID > 0 {
		if err := RecordAuditTx(tx, in.AuditEntity, in.AuditID, in.Batch.BatchNo, in.AuditAction, ChangeOperator{ID: in.OperatorID}); err != nil {
			return nil, err
		}
	}
	return &in.Batch, nil
}

// FreezeByInspection 质检不合格即冻结；合格则恢复（仅对因质检冻结的批次）。
func FreezeByInspection(tx *gorm.DB, batchID uint, conclusion, reason string) error {
	var b models.InventoryBatch
	if err := tx.First(&b, batchID).Error; err != nil {
		return err
	}
	b.QcStatus = conclusion
	if conclusion == models.QcStatusUnqualified {
		b.StockStatus = models.StockStatusFrozen
		b.AvailableQty = 0
	} else if conclusion == models.QcStatusQualified || conclusion == models.QcStatusConcession {
		if b.StockStatus == models.StockStatusFrozen || b.StockStatus == models.StockStatusPending {
			b.StockStatus = models.StockStatusNormal
			b.AvailableQty = round2(b.Qty - b.AllocatedQty)
		}
	}
	if err := tx.Save(&b).Error; err != nil {
		return err
	}
	if conclusion == models.QcStatusUnqualified {
		return tx.Create(&models.InventoryTxn{
			BatchID: b.ID, DocNo: "", TxnType: "质检冻结", Qty: 0,
			BeforeQty: b.Qty, AfterQty: b.Qty, WarehouseID: b.WarehouseID,
			SourceType: "质检", SourceNo: b.BatchNo, OccurredAt: time.Now(), Remark: reason,
		}).Error
	}
	return nil
}
