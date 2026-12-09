package services

import (
	"fmt"
	"time"

	"qm-erp/database"
	"qm-erp/models"
)

// CockpitInventoryRow 驾驶舱库存分类汇总。
type CockpitInventoryRow struct {
	Category   string  `json:"category"`
	Qty        float64 `json:"qty"`
	BatchCount int64   `json:"batch_count"`
}

// Cockpit 老板驾驶舱（只聚合 I-1 已上线数据）。
//
// 未上线的「在池量」「订单量」用 Available=false 标记，前端显示「I-2/I-3 上线后开放」，
// 不用 0 冒充真实业务值。
type Cockpit struct {
	Date string `json:"date"`

	TodayCount      int64   `json:"today_count"`
	TodayNetWeight  float64 `json:"today_net_weight"`
	TodayAmount     float64 `json:"today_amount"`
	TodayRejectRate float64 `json:"today_reject_rate"`

	SeasonStart     string  `json:"season_start"`
	SeasonEnd       string  `json:"season_end"`
	SeasonCount     int64   `json:"season_count"`
	SeasonNetWeight float64 `json:"season_net_weight"`
	SeasonAmount    float64 `json:"season_amount"`

	Inventory         []CockpitInventoryRow `json:"inventory"`
	ExpiredBatchCount int64                 `json:"expired_batch_count"`

	PendingPriceCount       int64 `json:"pending_price_count"`
	PendingLargeWeightCount int64 `json:"pending_large_weight_count"`
	PendingSettlementCount  int64 `json:"pending_settlement_count"`

	InPoolAvailable bool `json:"in_pool_available"`
	OrdersAvailable bool `json:"orders_available"`

	Warnings []string `json:"warnings"`
}

// BuildCockpit 聚合驾驶舱指标。单个指标失败只记 warning，不整页 500。
func BuildCockpit(now time.Time) *Cockpit {
	out := &Cockpit{
		Date:            now.Format("2006-01-02"),
		Inventory:       make([]CockpitInventoryRow, 0, 3),
		InPoolAvailable: false,
		OrdersAvailable: false,
		Warnings:        make([]string, 0),
	}
	warn := func(label string, err error) {
		if err != nil {
			out.Warnings = append(out.Warnings, fmt.Sprintf("%s统计失败", label))
		}
	}

	// 今日收购
	start, end := DayRange(now)
	var today struct {
		Cnt   int64
		Net   float64
		Total float64
	}
	err := database.DB.Model(&models.PurchaseReceipt{}).
		Select("COUNT(*) AS cnt, COALESCE(SUM(net_weight),0) AS net, COALESCE(SUM(amount),0) AS total").
		Where("purchased_at >= ? AND purchased_at < ?", start, end).Scan(&today).Error
	warn("今日收购", err)
	out.TodayCount, out.TodayNetWeight, out.TodayAmount = today.Cnt, money(today.Net), money(today.Total)

	var todayReject int64
	err = database.DB.Model(&models.PurchaseReceipt{}).
		Where("purchased_at >= ? AND purchased_at < ? AND conclusion = ?", start, end, models.ConclusionRejected).
		Count(&todayReject).Error
	warn("今日拒收", err)
	if today.Cnt > 0 {
		out.TodayRejectRate = float64(todayReject) / float64(today.Cnt) * 100
	}

	// 本季（自然年 4 月 1 日–6 月 30 日；若当前早于 4 月则沿用上一季）
	seasonStart := time.Date(now.Year(), 4, 1, 0, 0, 0, 0, time.Local)
	if now.Before(seasonStart) {
		seasonStart = time.Date(now.Year()-1, 4, 1, 0, 0, 0, 0, time.Local)
	}
	seasonEnd := seasonStart.AddDate(0, 3, 0)
	out.SeasonStart, out.SeasonEnd = seasonStart.Format("2006-01-02"), seasonEnd.Format("2006-01-02")
	var season struct {
		Cnt   int64
		Net   float64
		Total float64
	}
	err = database.DB.Model(&models.PurchaseReceipt{}).
		Select("COUNT(*) AS cnt, COALESCE(SUM(net_weight),0) AS net, COALESCE(SUM(amount),0) AS total").
		Where("purchased_at >= ? AND purchased_at < ?", seasonStart, seasonEnd).Scan(&season).Error
	warn("本季收购", err)
	out.SeasonCount, out.SeasonNetWeight, out.SeasonAmount = season.Cnt, money(season.Net), money(season.Total)

	// 库存分类（排除已报废）
	for _, category := range []string{models.MaterialCategoryFresh, models.MaterialCategoryPlumBillet, models.MaterialCategoryFinished} {
		var row struct {
			Qty float64
			Cnt int64
		}
		err := database.DB.Table("inventory_batches AS b").
			Joins("JOIN materials AS m ON m.id = b.material_id").
			Select("COALESCE(SUM(b.qty),0) AS qty, COUNT(*) AS cnt").
			Where("m.category = ? AND b.stock_status <> ? AND b.qty > 0", category, models.StockStatusScrapped).
			Scan(&row).Error
		warn(category+"库存", err)
		out.Inventory = append(out.Inventory, CockpitInventoryRow{Category: category, Qty: money(row.Qty), BatchCount: row.Cnt})
	}

	// 过期批次：含已冻结（自动冻结后仍需处置），排除已报废与零库存。
	todayDate := normalizeDate(now)
	err = database.DB.Model(&models.InventoryBatch{}).
		Where("expiry_date IS NOT NULL AND expiry_date < ? AND stock_status <> ? AND qty > 0", todayDate,
			models.StockStatusScrapped).
		Count(&out.ExpiredBatchCount).Error
	warn("过期批次", err)

	// 待办
	err = database.DB.Model(&models.PurchasePrice{}).Where("status = ?", models.PriceStatusPending).Count(&out.PendingPriceCount).Error
	warn("待审价格表", err)
	err = database.DB.Model(&models.PurchaseReceipt{}).Where("large_weight_pending = ?", true).Count(&out.PendingLargeWeightCount).Error
	warn("大额待审收购单", err)
	err = database.DB.Model(&models.Settlement{}).
		Where("audit_status = ? OR audit_status = '' OR audit_status IS NULL", models.SettlementAuditPending).
		Count(&out.PendingSettlementCount).Error
	warn("待审结算单", err)

	return out
}
