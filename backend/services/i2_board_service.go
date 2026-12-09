package services

import (
	"errors"
	"fmt"
	"time"

	"qm-erp/database"
	"qm-erp/models"
)

// PoolBoardRow 池位看板行。
type PoolBoardRow struct {
	models.Pool
	BatchNo          string     `json:"batch_no"`
	BatchQty         float64    `json:"batch_qty"`
	DaysInPool       int        `json:"days_in_pool"`
	AbnormalOpen     int64      `json:"abnormal_open"`
	LastTurnAt       *time.Time `json:"last_turn_at"`
	LastSaltDegree   float64    `json:"last_salt_degree"`
	AlertOverdueTurn bool       `json:"alert_overdue_turn"`
	AlertLowSalt     bool       `json:"alert_low_salt"`
	AlertDueOut      bool       `json:"alert_due_out"`
}

func ListPoolBoard(alert string) ([]PoolBoardRow, error) {
	var pools []models.Pool
	if err := database.DB.Order("code").Find(&pools).Error; err != nil {
		return nil, err
	}
	out := make([]PoolBoardRow, 0, len(pools))
	for _, p := range pools {
		row := PoolBoardRow{Pool: p}
		var b models.PoolBatch
		if err := database.DB.Where("pool_id = ? AND status = ?", p.ID, models.PoolBatchStatusIn).Order("id DESC").First(&b).Error; err == nil {
			row.BatchNo, row.BatchQty, row.DaysInPool = b.SerialNo, b.RemainingQty, int(time.Since(b.InAt).Hours()/24)
			database.DB.Model(&models.PoolAbnormal{}).Where("pool_batch_id = ? AND status = ?", b.ID, models.PoolAbnormalOpen).Count(&row.AbnormalOpen)
			var lastTurn models.PoolOperation
			if err := database.DB.Where("pool_batch_id = ? AND type = ?", b.ID, models.PoolOpTurn).Order("operated_at DESC").First(&lastTurn).Error; err == nil {
				row.LastTurnAt = &lastTurn.OperatedAt
			}
			var lastPatrol models.PoolOperation
			if err := database.DB.Where("pool_batch_id = ? AND salt_degree > 0", b.ID).Order("operated_at DESC").First(&lastPatrol).Error; err == nil {
				row.LastSaltDegree = lastPatrol.SaltDegree
			}
			turnBase := b.InAt
			if row.LastTurnAt != nil {
				turnBase = *row.LastTurnAt
			}
			row.AlertOverdueTurn = time.Since(turnBase) > 7*24*time.Hour
			row.AlertLowSalt = row.LastSaltDegree > 0 && row.LastSaltDegree < 18
			row.AlertDueOut = b.ExpectedOutAt != nil && !b.ExpectedOutAt.After(time.Now())
		}
		if alert == "" {
			out = append(out, row)
			continue
		}
		hit := map[string]bool{
			"overdue_turn": row.AlertOverdueTurn, "low_salt": row.AlertLowSalt,
			"due_out": row.AlertDueOut, "abnormal": row.AbnormalOpen > 0,
		}
		if hit[alert] {
			out = append(out, row)
		}
	}
	return out, nil
}

// CreateWorkOrderInbound 工单产出入库：必须过程检验合格，生成梅坯批次并结单。
func CreateWorkOrderInbound(workOrderID, warehouseID, materialID uint, qty float64, operator uint) (*models.InboundOrder, error) {
	var wo models.ProductionOrder
	if err := database.DB.First(&wo, workOrderID).Error; err != nil {
		return nil, err
	}
	if wo.Status != models.WorkOrderWaitQc && wo.Status != models.WorkOrderWorking {
		return nil, fmt.Errorf("工单状态 %s 不可入库", wo.Status)
	}
	if qty <= 0 {
		qty = wo.ActualOutput
	}
	if qty <= 0 {
		return nil, errors.New("工单无产出数量")
	}
	if materialID == 0 {
		materialID = wo.ProductID
	}
	order, err := CreateInbound(InboundInput{
		Type: models.InboundBillet, WarehouseID: warehouseID, SourceWorkOrderID: wo.ID,
		Remark: "工单 " + wo.SerialNo + " 产出入库",
		Items:  []InboundItemInput{{MaterialID: materialID, Qty: qty}},
	}, operator)
	if err != nil {
		return nil, err
	}
	return ConfirmInbound(order.ID, operator)
}
