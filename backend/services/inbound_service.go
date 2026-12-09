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

type InboundItemInput struct {
	MaterialID      uint    `json:"material_id"`
	Qty             float64 `json:"qty"`
	BagCount        int     `json:"bag_count"`
	Grade           string  `json:"grade"`
	Moisture        float64 `json:"moisture"`
	YieldRate       float64 `json:"yield_rate"`
	SupplierBatchNo string  `json:"supplier_batch_no"`
	ProductionDate  string  `json:"production_date"`
	ExpiryDate      string  `json:"expiry_date"`
}

type InboundInput struct {
	Type              string             `json:"type"`
	SupplierID        uint               `json:"supplier_id"`
	SupplierBatchNo   string             `json:"supplier_batch_no"`
	WarehouseID       uint               `json:"warehouse_id"`
	LocationID        uint               `json:"location_id"`
	SourcePoolBatchID uint               `json:"source_pool_batch_id"`
	SourceWorkOrderID uint               `json:"source_work_order_id"`
	InAt              string             `json:"in_at"`
	Remark            string             `json:"remark"`
	Items             []InboundItemInput `json:"items"`
}

func CreateInbound(in InboundInput, operator uint) (*models.InboundOrder, error) {
	if in.Type != models.InboundAuxiliary && in.Type != models.InboundBillet {
		return nil, errors.New("入库类型仅支持辅料包材/梅坯")
	}
	if in.WarehouseID == 0 || len(in.Items) == 0 {
		return nil, errors.New("仓库与入库明细不能为空")
	}
	for _, it := range in.Items {
		if it.MaterialID == 0 || it.Qty <= 0 {
			return nil, errors.New("物料与数量不能为空")
		}
		if in.Type == models.InboundAuxiliary && strings.TrimSpace(it.SupplierBatchNo) == "" {
			return nil, errors.New("辅料/包材入库必须填写供应商批号")
		}
	}
	var out models.InboundOrder
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		_, err := NextOrRetry(tx, EntityInboundOrder, time.Now(), func(no string) error {
			out = models.InboundOrder{
				SerialNo: no, Type: in.Type, SupplierID: in.SupplierID, SupplierBatchNo: in.SupplierBatchNo,
				WarehouseID: in.WarehouseID, LocationID: in.LocationID, SourcePoolBatchID: in.SourcePoolBatchID,
				SourceWorkOrderID: in.SourceWorkOrderID, Status: models.InboundDraft, CreatedBy: operator, Remark: in.Remark,
			}
			if t, err := parseDate(in.InAt); err == nil {
				out.InAt = t
			} else {
				out.InAt = time.Now()
			}
			if err := tx.Create(&out).Error; err != nil {
				return err
			}
			for _, it := range in.Items {
				row := models.InboundOrderItem{
					InboundID: out.ID, MaterialID: it.MaterialID, Qty: it.Qty, BagCount: it.BagCount,
					Grade: it.Grade, Moisture: it.Moisture, YieldRate: it.YieldRate, SupplierBatchNo: it.SupplierBatchNo,
				}
				if t, err := parseDate(it.ProductionDate); err == nil {
					row.ProductionDate = &t
				}
				if t, err := parseDate(it.ExpiryDate); err == nil {
					row.ExpiryDate = &t
				}
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
			}
			return nil
		})
		return err
	})
	return &out, err
}

func GetInbound(id uint) (*models.InboundOrder, []models.InboundOrderItem, error) {
	var o models.InboundOrder
	if err := database.DB.First(&o, id).Error; err != nil {
		return nil, nil, err
	}
	var items []models.InboundOrderItem
	database.DB.Where("inbound_id = ?", id).Order("id").Find(&items)
	return &o, items, nil
}

func ListInboundOrders(typ, status string, page, size int) ([]models.InboundOrder, int64, error) {
	q := database.DB.Model(&models.InboundOrder{})
	if typ != "" {
		q = q.Where("type = ?", typ)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var total int64
	q.Count(&total)
	page, size = normalizePage(page, size)
	var rows []models.InboundOrder
	err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error
	return rows, total, err
}

// ConfirmInbound 确认入库：生成批次、写库存流水与追溯关系。
// 梅坯必须有合格的工单过程检验；辅料默认待检，检验合格后才可领用。
func ConfirmInbound(id, operator uint) (*models.InboundOrder, error) {
	var o models.InboundOrder
	if err := database.DB.First(&o, id).Error; err != nil {
		return nil, err
	}
	if o.Status == models.InboundConfirmed {
		return nil, errors.New("入库单已确认")
	}
	var items []models.InboundOrderItem
	database.DB.Where("inbound_id = ?", o.ID).Order("id").Find(&items)
	if len(items) == 0 {
		return nil, errors.New("入库单无明细")
	}
	if o.Type == models.InboundBillet {
		if o.SourceWorkOrderID == 0 && o.SourcePoolBatchID == 0 {
			return nil, errors.New("梅坯入库必须关联生产工单或池批次")
		}
		if o.SourceWorkOrderID > 0 {
			var wo models.ProductionOrder
			if err := database.DB.First(&wo, o.SourceWorkOrderID).Error; err != nil {
				return nil, errors.New("来源工单不存在")
			}
			if wo.Status != models.WorkOrderWaitQc && wo.Status != models.WorkOrderWorking {
				return nil, fmt.Errorf("工单状态 %s 不可入库", wo.Status)
			}
			var inspections []models.QcInspection
			database.DB.Where("source_type = ? AND source_id = ?", "work_order", wo.ID).Order("id DESC").Find(&inspections)
			ok := false
			for _, ins := range inspections {
				if ins.Status == models.InspectionQualified || ins.Status == models.InspectionConcession {
					ok = true
				}
			}
			if !ok {
				return nil, errors.New("工单成品检验未合格，禁止梅坯入库")
			}
		}
	}
	return confirmInbound(&o, items, operator)
}

func confirmInbound(o *models.InboundOrder, items []models.InboundOrderItem, operator uint) (*models.InboundOrder, error) {
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		for i := range items {
			it := items[i]
			var mat models.Material
			if err := tx.First(&mat, it.MaterialID).Error; err != nil {
				return fmt.Errorf("物料 %d 不存在", it.MaterialID)
			}
			entity := EntityAuxBatch
			if o.Type == models.InboundBillet {
				entity = EntityPlumBatch
			}
			_, err := NextOrRetry(tx, entity, time.Now(), func(no string) error {
				prod := o.InAt
				if it.ProductionDate != nil {
					prod = *it.ProductionDate
				}
				expiry := it.ExpiryDate
				if expiry == nil && mat.ShelfLifeDays > 0 {
					t := prod.AddDate(0, 0, mat.ShelfLifeDays)
					expiry = &t
				}
				var earliest *time.Time
				if mat.AgingDays > 0 {
					t := prod.AddDate(0, 0, mat.AgingDays)
					earliest = &t
				}
				qc, stock := models.QcStatusQualified, models.StockStatusNormal
				if o.Type == models.InboundAuxiliary {
					qc, stock = models.QcStatusPending, models.StockStatusPending
				}
				batch := models.InventoryBatch{
					BatchNo: no, MaterialID: it.MaterialID, WarehouseID: o.WarehouseID, LocationID: o.LocationID,
					SupplierID: o.SupplierID, SupplierBatchNo: it.SupplierBatchNo, Qty: it.Qty,
					ProductionDate: &prod, ExpiryDate: expiry, EarliestShipDate: earliest,
					QcStatus: qc, StockStatus: stock, SourceType: "入库单", SourceID: o.ID, SourceNo: o.SerialNo,
					InDate: o.InAt, Grade: it.Grade,
				}
				rels := []models.BatchRelation{}
				if o.SourcePoolBatchID > 0 {
					var pb models.PoolBatch
					if err := tx.First(&pb, o.SourcePoolBatchID).Error; err == nil {
						rels = append(rels, models.BatchRelation{ParentBatchNo: pb.SerialNo, RelationType: "出池", Ratio: 1})
					}
				}
				if o.SourceWorkOrderID > 0 {
					var wo models.ProductionOrder
					if err := tx.First(&wo, o.SourceWorkOrderID).Error; err == nil {
						rels = append(rels, models.BatchRelation{ParentBatchNo: wo.SerialNo, RelationType: "工单产出", Ratio: 1})
					}
				}
				b, err := StockIn(tx, StockInInput{
					Batch: batch, TxnType: "入库", DocNo: o.SerialNo, OperatorID: operator, Relation: rels,
				})
				if err != nil {
					return err
				}
				if err := tx.Model(&it).Updates(map[string]interface{}{"batch_id": b.ID, "batch_no": b.BatchNo}).Error; err != nil {
					return err
				}
				if o.Type == models.InboundAuxiliary {
					_, err := createInspectionTx(tx, InspectionInput{
						Type: models.QcTypeMaterial, SourceType: "inbound_item", SourceID: it.ID, SourceNo: o.SerialNo,
						BatchID: b.ID, BatchNo: b.BatchNo,
					}, operator)
					if err != nil {
						return err
					}
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
		if err := tx.Model(o).Update("status", models.InboundConfirmed).Error; err != nil {
			return err
		}
		if o.SourceWorkOrderID > 0 {
			if err := tx.Model(&models.ProductionOrder{}).Where("id = ?", o.SourceWorkOrderID).Update("status", models.WorkOrderInStock).Error; err != nil {
				return err
			}
		}
		return RecordAuditTx(tx, "inbound_order", o.ID, o.SerialNo, "确认入库", ChangeOperator{ID: operator})
	})
	o.Status = models.InboundConfirmed
	return o, err
}
