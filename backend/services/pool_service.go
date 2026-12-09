package services

import (
	"errors"
	"fmt"
	"time"

	"qm-erp/database"
	"qm-erp/models"

	"gorm.io/gorm"
)

// PoolBatchInput 入池。
type PoolBatchInput struct {
	PoolID        uint      `json:"pool_id"`
	FreshBatchIDs []uint    `json:"fresh_batch_ids"`
	Qtys          []float64 `json:"qtys"`
	SaltQty       float64   `json:"salt_qty"`
	SaltRatio     float64   `json:"salt_ratio"`
	LimeQty       float64   `json:"lime_qty"`
	AlumQty       float64   `json:"alum_qty"`
	Pressed       bool      `json:"pressed"`
	StoneWeight   float64   `json:"stone_weight"`
	InAt          string    `json:"in_at"`
	ExpectedOutAt string    `json:"expected_out_at"`
	Remark        string    `json:"remark"`
}

// PoolBatchRow 列表行。
type PoolBatchRow struct {
	models.PoolBatch
	PoolCode      string `json:"pool_code"`
	Zone          string `json:"zone"`
	DaysInPool    int    `json:"days_in_pool"`
	SourceSummary string `json:"source_summary"`
	OpenAbnormal  int64  `json:"open_abnormal"`
}

// PoolOperationInput 池内作业。
type PoolOperationInput struct {
	Type       string  `json:"type"`
	OperatedAt string  `json:"operated_at"`
	Params     string  `json:"params"`
	SaltDegree float64 `json:"salt_degree"`
	PH         float64 `json:"ph"`
	LiquidOK   *bool   `json:"liquid_ok"`
	Abnormal   bool    `json:"abnormal"`
	Remark     string  `json:"remark"`
}

// CreatePoolBatch 鲜果入池：校验来源批次、扣减鲜果库存、建池批次与来源、写追溯关系。
func CreatePoolBatch(in PoolBatchInput, operator uint) (*models.PoolBatch, error) {
	if in.PoolID == 0 || len(in.FreshBatchIDs) == 0 {
		return nil, errors.New("池位与来源鲜果批次不能为空")
	}
	if len(in.Qtys) != len(in.FreshBatchIDs) {
		return nil, errors.New("来源批次与数量必须一一对应")
	}
	total := 0.0
	for _, q := range in.Qtys {
		if q <= 0 {
			return nil, errors.New("入池数量必须大于 0")
		}
		total += q
	}
	var pool models.Pool
	if err := database.DB.First(&pool, in.PoolID).Error; err != nil {
		return nil, errors.New("池位不存在")
	}
	if pool.EnabledDate != nil && pool.EnabledDate.After(time.Now()) {
		return nil, errors.New("池位尚未启用")
	}
	if pool.Status != "" && pool.Status != "空闲" && pool.Status != "启用" && pool.Status != "正常" {
		return nil, fmt.Errorf("池位当前状态为 %s，不能入池", pool.Status)
	}
	if pool.CapacityKg > 0 && pool.CurrentQtyKg+total > pool.CapacityKg+0.001 {
		return nil, fmt.Errorf("池位容量 %.2f kg，当前 %.2f kg，本次入池 %.2f kg 超出容量", pool.CapacityKg, pool.CurrentQtyKg, total)
	}

	var created models.PoolBatch
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		_, err := NextOrRetry(tx, EntityPoolBatch, time.Now(), func(no string) error {
			b := models.PoolBatch{
				SerialNo: no, PoolID: pool.ID, Status: models.PoolBatchStatusIn,
				InputQty: total, SaltQty: in.SaltQty, SaltRatio: in.SaltRatio,
				LimeQty: in.LimeQty, AlumQty: in.AlumQty, Pressed: in.Pressed,
				StoneWeight: in.StoneWeight, RemainingQty: total, Remark: in.Remark,
			}
			if t, err := parseDate(in.InAt); err == nil {
				b.InAt = t
			} else {
				b.InAt = time.Now()
			}
			if in.ExpectedOutAt != "" {
				if t, err := parseDate(in.ExpectedOutAt); err == nil {
					b.ExpectedOutAt = &t
				}
			}
			if err := tx.Create(&b).Error; err != nil {
				return err
			}
			for i, fid := range in.FreshBatchIDs {
				var fb models.InventoryBatch
				if err := tx.First(&fb, fid).Error; err != nil {
					return fmt.Errorf("鲜果批次 %d 不存在", fid)
				}
				qty := in.Qtys[i]
				if _, err := CheckOutbound(tx, fb.ID, qty, OutboundContext{Purpose: "入池", DocNo: no, OperatorID: operator}); err != nil {
					return err
				}
				if err := ConsumeBatch(tx, &fb, qty, OutboundContext{Purpose: "入池", DocNo: no, OperatorID: operator}); err != nil {
					return err
				}
				ratio := 0.0
				if total > 0 {
					ratio = qty / total
				}
				if err := tx.Create(&models.PoolBatchSource{
					PoolBatchID: b.ID, FreshBatchID: fb.ID, FreshBatchNo: fb.BatchNo, Qty: qty, Ratio: ratio,
				}).Error; err != nil {
					return err
				}
				if err := tx.Create(&models.BatchRelation{
					ParentBatchNo: fb.BatchNo, ChildBatchNo: no, RelationType: "入池", Ratio: ratio, SourceDocNo: no,
				}).Error; err != nil {
					return err
				}
			}
			pool.CurrentPoolBatch = no
			pool.CurrentQtyKg = round2(pool.CurrentQtyKg + total)
			if pool.Status == "" || pool.Status == "空闲" {
				pool.Status = "在用"
			}
			if err := tx.Save(&pool).Error; err != nil {
				return err
			}
			created = b
			return nil
		})
		if err != nil {
			return err
		}
		return RecordAuditTx(tx, "pool_batch", created.ID, created.SerialNo, "鲜果入池", ChangeOperator{ID: operator})
	})
	return &created, err
}

// ListPoolBatches 在池批次列表。
func ListPoolBatches(status, keyword string, poolID uint, page, size int) ([]PoolBatchRow, int64, error) {
	q := database.DB.Model(&models.PoolBatch{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if poolID > 0 {
		q = q.Where("pool_id = ?", poolID)
	}
	if keyword != "" {
		q = q.Where("serial_no LIKE ?", "%"+keyword+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, size = normalizePage(page, size)
	var rows []models.PoolBatch
	if err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]PoolBatchRow, 0, len(rows))
	for _, r := range rows {
		item := PoolBatchRow{PoolBatch: r, DaysInPool: int(time.Since(r.InAt).Hours() / 24)}
		var p models.Pool
		if err := database.DB.First(&p, r.PoolID).Error; err == nil {
			item.PoolCode, item.Zone = p.Code, p.Zone
		}
		var srcs []models.PoolBatchSource
		database.DB.Where("pool_batch_id = ?", r.ID).Find(&srcs)
		for i, s := range srcs {
			if i > 0 {
				item.SourceSummary += "、"
			}
			item.SourceSummary += fmt.Sprintf("%s %.0fkg", s.FreshBatchNo, s.Qty)
		}
		database.DB.Model(&models.PoolAbnormal{}).Where("pool_batch_id = ? AND status = ?", r.ID, models.PoolAbnormalOpen).Count(&item.OpenAbnormal)
		out = append(out, item)
	}
	return out, total, nil
}

// PoolBatchDetail 详情聚合。
type PoolBatchDetail struct {
	Batch      models.PoolBatch         `json:"batch"`
	Pool       models.Pool              `json:"pool"`
	Sources    []models.PoolBatchSource `json:"sources"`
	Operations []models.PoolOperation   `json:"operations"`
	Abnormals  []models.PoolAbnormal    `json:"abnormals"`
	Outbounds  []models.PoolOutbound    `json:"outbounds"`
}

func GetPoolBatch(id uint) (*PoolBatchDetail, error) {
	var b models.PoolBatch
	if err := database.DB.First(&b, id).Error; err != nil {
		return nil, err
	}
	d := &PoolBatchDetail{Batch: b}
	database.DB.First(&d.Pool, b.PoolID)
	database.DB.Where("pool_batch_id = ?", id).Order("id").Find(&d.Sources)
	database.DB.Where("pool_batch_id = ?", id).Order("operated_at DESC").Find(&d.Operations)
	database.DB.Where("pool_batch_id = ?", id).Order("id DESC").Find(&d.Abnormals)
	database.DB.Where("pool_batch_id = ?", id).Order("id DESC").Find(&d.Outbounds)
	return d, nil
}

// AddPoolOperation 池内作业。异常作业自动开异常单；翻池/补盐必须复核。
func AddPoolOperation(poolBatchID uint, in PoolOperationInput, operator uint) (*models.PoolOperation, error) {
	var b models.PoolBatch
	if err := database.DB.First(&b, poolBatchID).Error; err != nil {
		return nil, err
	}
	if b.Status != models.PoolBatchStatusIn {
		return nil, errors.New("仅在场批次可登记作业")
	}
	switch in.Type {
	case models.PoolOpTurn, models.PoolOpSalt, models.PoolOpPatrol, models.PoolOpClean:
	default:
		return nil, errors.New("不支持的作业类型")
	}
	op := models.PoolOperation{
		PoolBatchID: b.ID, PoolID: b.PoolID, Type: in.Type, OperatorID: operator,
		Params: in.Params, SaltDegree: in.SaltDegree, PH: in.PH, LiquidOK: in.LiquidOK,
		Abnormal: in.Abnormal, Remark: in.Remark,
	}
	if t, err := parseDate(in.OperatedAt); err == nil {
		op.OperatedAt = t
	} else {
		op.OperatedAt = time.Now()
	}
	if in.Type == models.PoolOpSalt && (in.SaltDegree < 18 || in.SaltDegree > 24) {
		op.Abnormal = true
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&op).Error; err != nil {
			return err
		}
		if op.Abnormal {
			_, err := NextOrRetry(tx, EntityPoolAbnormal, time.Now(), func(no string) error {
				return tx.Create(&models.PoolAbnormal{
					SerialNo: no, PoolBatchID: b.ID, PoolID: b.PoolID, Type: "作业异常",
					FoundAt: op.OperatedAt, FoundBy: operator,
					Description: fmt.Sprintf("%s 作业异常：盐度 %.2f，pH %.2f，%s", in.Type, in.SaltDegree, in.PH, in.Remark),
					Disposal:    "待评估", Status: models.PoolAbnormalOpen,
				}).Error
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	return &op, err
}

// ReviewPoolOperation 复核作业（记录复核人）。
func ReviewPoolOperation(id, reviewer uint) error {
	return database.DB.Model(&models.PoolOperation{}).Where("id = ?", id).Update("reviewer_id", reviewer).Error
}

// CreatePoolAbnormal 手工登记池异常。
func CreatePoolAbnormal(poolBatchID uint, typ, description, disposal string, operator uint) (*models.PoolAbnormal, error) {
	var b models.PoolBatch
	if err := database.DB.First(&b, poolBatchID).Error; err != nil {
		return nil, err
	}
	var out models.PoolAbnormal
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		_, err := NextOrRetry(tx, EntityPoolAbnormal, time.Now(), func(no string) error {
			out = models.PoolAbnormal{
				SerialNo: no, PoolBatchID: b.ID, PoolID: b.PoolID, Type: typ,
				FoundAt: time.Now(), FoundBy: operator, Description: description,
				Disposal: disposal, Status: models.PoolAbnormalOpen,
			}
			return tx.Create(&out).Error
		})
		if err := tx.Model(&models.PoolBatch{}).Where("id = ?", b.ID).Update("status", models.PoolBatchStatusAbnormal).Error; err != nil {
			return err
		}
		return err
	})
	return &out, err
}

// ApprovePoolAbnormal 品控审批异常处置并关闭。
func ApprovePoolAbnormal(id, approver uint, result string) error {
	var a models.PoolAbnormal
	if err := database.DB.First(&a, id).Error; err != nil {
		return err
	}
	if a.Status != models.PoolAbnormalOpen {
		return errors.New("异常单已关闭")
	}
	now := time.Now()
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&a).Updates(map[string]interface{}{
			"status": models.PoolAbnormalClosed, "result": result,
			"qc_approved_by": approver, "qc_approved_at": now,
		}).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.PoolBatch{}).Where("id = ? AND status = ?", a.PoolBatchID, models.PoolBatchStatusAbnormal).
			Update("status", models.PoolBatchStatusIn).Error; err != nil {
			return err
		}
		return RecordAuditTx(tx, "pool_abnormal", a.ID, a.SerialNo, "异常处置审批："+result, ChangeOperator{ID: approver})
	})
	return err
}

// PoolOutboundInput 出池。
type PoolOutboundInput struct {
	Qty         float64 `json:"qty"`
	OutAt       string  `json:"out_at"`
	SaltDegree  float64 `json:"salt_degree"`
	FruitState  string  `json:"fruit_state"`
	Destination string  `json:"destination"`
	Remark      string  `json:"remark"`
	// 直接转梅坯库存时的仓库与物料；不填则只登记出池，由入库单补录。
	WarehouseID uint `json:"warehouse_id"`
	MaterialID  uint `json:"material_id"`
}

// CreatePoolOutbound 出池：校验无未关闭异常、数量不超剩余，直接生成梅坯批次与追溯关系。
func CreatePoolOutbound(poolBatchID uint, in PoolOutboundInput, operator uint) (*models.PoolOutbound, error) {
	if in.Qty <= 0 {
		return nil, errors.New("出池数量必须大于 0")
	}
	if in.Destination == "" {
		return nil, errors.New("出池去向不能为空")
	}
	var b models.PoolBatch
	if err := database.DB.First(&b, poolBatchID).Error; err != nil {
		return nil, err
	}
	if b.Status != models.PoolBatchStatusIn {
		return nil, errors.New("仅在场批次可出池")
	}
	if b.RemainingQty+0.001 < in.Qty {
		return nil, fmt.Errorf("剩余在池量 %.2f kg 不足", b.RemainingQty)
	}
	var open int64
	database.DB.Model(&models.PoolAbnormal{}).Where("pool_batch_id = ? AND status = ?", b.ID, models.PoolAbnormalOpen).Count(&open)
	if open > 0 {
		return nil, fmt.Errorf("存在 %d 张未关闭异常单，禁止出池", open)
	}
	var pending int64
	database.DB.Model(&models.QcInspection{}).Where("source_type = ? AND source_id = ? AND status IN ?", "pool_batch", b.ID, []string{models.InspectionPending, models.InspectionInProgress}).Count(&pending)
	if pending > 0 {
		return nil, errors.New("在池质检未完成，禁止出池")
	}
	var passed int64
	database.DB.Model(&models.QcInspection{}).Where("source_type = ? AND source_id = ? AND status IN ?", "pool_batch", b.ID, []string{models.InspectionQualified, models.InspectionConcession}).Count(&passed)
	if passed == 0 {
		return nil, errors.New("在池批次未完成质检，禁止出池")
	}
	var out models.PoolOutbound
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		outAt := time.Now()
		if t, err := parseDate(in.OutAt); err == nil {
			outAt = t
		}
		_, err := NextOrRetry(tx, EntityPoolOutbound, time.Now(), func(no string) error {
			out = models.PoolOutbound{
				SerialNo: no, PoolBatchID: b.ID, OutAt: outAt, Qty: in.Qty,
				SaltDegree: in.SaltDegree, FruitState: in.FruitState,
				Destination: in.Destination, OperatorID: operator, Remark: in.Remark,
			}
			return tx.Create(&out).Error
		})
		if err != nil {
			return err
		}
		b.OutQty = round2(b.OutQty + in.Qty)
		b.RemainingQty = round2(b.RemainingQty - in.Qty)
		if b.RemainingQty <= 0.001 {
			b.Status = models.PoolBatchStatusOut
			b.RemainingQty = 0
			var pool models.Pool
			if err := tx.First(&pool, b.PoolID).Error; err == nil {
				pool.CurrentPoolBatch = ""
				pool.CurrentQtyKg = 0
				pool.Status = "空闲"
				tx.Save(&pool)
			}
		}
		if err := tx.Save(&b).Error; err != nil {
			return err
		}
		if in.WarehouseID > 0 && in.MaterialID > 0 {
			_, err := NextOrRetry(tx, EntityPlumBatch, time.Now(), func(no string) error {
				mat := models.Material{}
				tx.First(&mat, in.MaterialID)
				prod := outAt
				var expiry *time.Time
				var earliest *time.Time
				if mat.ShelfLifeDays > 0 {
					t := outAt.AddDate(0, 0, mat.ShelfLifeDays)
					expiry = &t
				}
				if mat.AgingDays > 0 {
					t := outAt.AddDate(0, 0, mat.AgingDays)
					earliest = &t
				}
				_, err := StockIn(tx, StockInInput{
					Batch: models.InventoryBatch{
						BatchNo: no, MaterialID: in.MaterialID, WarehouseID: in.WarehouseID,
						Qty: in.Qty, ProductionDate: &prod, ExpiryDate: expiry, EarliestShipDate: earliest,
						QcStatus: models.QcStatusQualified, StockStatus: models.StockStatusNormal,
						SourceType: "出池转梅坯", SourceID: b.ID, SourceNo: b.SerialNo, InDate: outAt,
						Remark: "池批次 " + b.SerialNo + " 出池",
					},
					TxnType: "出池入库", DocNo: no, OperatorID: operator,
					Relation:    []models.BatchRelation{{ParentBatchNo: b.SerialNo, RelationType: "出池", Ratio: 1}},
					AuditEntity: "pool_batch", AuditID: b.ID, AuditAction: "出池入库 " + no,
				})
				return err
			})
			if err != nil {
				return err
			}
		}
		return RecordAuditTx(tx, "pool_batch", b.ID, b.SerialNo, fmt.Sprintf("出池 %.2fkg → %s", in.Qty, in.Destination), ChangeOperator{ID: operator})
	})
	return &out, err
}

// PoolAbnormalRow 异常单列表行，带池位与在池批次号。
type PoolAbnormalRow struct {
	models.PoolAbnormal
	PoolCode string `json:"pool_code"`
	BatchNo  string `json:"batch_no"`
}

// ListPoolAbnormals 异常单列表。
func ListPoolAbnormals(status string, page, size int) ([]PoolAbnormalRow, int64, error) {
	q := database.DB.Model(&models.PoolAbnormal{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, size = normalizePage(page, size)
	var rows []models.PoolAbnormal
	if err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]PoolAbnormalRow, 0, len(rows))
	for _, r := range rows {
		row := PoolAbnormalRow{PoolAbnormal: r}
		var p models.Pool
		if err := database.DB.First(&p, r.PoolID).Error; err == nil {
			row.PoolCode = p.Code
		}
		var b models.PoolBatch
		if err := database.DB.First(&b, r.PoolBatchID).Error; err == nil {
			row.BatchNo = b.SerialNo
		}
		out = append(out, row)
	}
	return out, total, nil
}
