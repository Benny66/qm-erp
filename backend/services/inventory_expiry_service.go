package services

import (
	"log"
	"time"

	"qm-erp/database"
	"qm-erp/models"
)

// FreezeExpiredBatches 把已过期且仍在正常/待处理状态的批次置为冻结（PRD BR-M5-03）。
// 返回本次冻结的批次数。数量不变，只改库存状态与可用量，不写库存流水。
func FreezeExpiredBatches(now time.Time) (int64, error) {
	today := normalizeDate(now)
	batches := make([]models.InventoryBatch, 0)
	if err := database.DB.
		Where("expiry_date IS NOT NULL AND expiry_date < ? AND stock_status IN ?",
			today, []string{models.StockStatusNormal, models.StockStatusPending}).
		Find(&batches).Error; err != nil {
		return 0, err
	}
	var count int64
	for _, b := range batches {
		if err := database.DB.Model(&models.InventoryBatch{}).Where("id = ?", b.ID).
			Updates(map[string]any{
				"stock_status":  models.StockStatusFrozen,
				"available_qty": 0,
			}).Error; err != nil {
			return count, err
		}
		_ = RecordAudit("inventory_batch", b.ID, b.BatchNo, "过期自动冻结",
			ChangeOperator{ID: 0, Name: "系统"})
		count++
	}
	return count, nil
}

// StartExpiryWatcher 启动时立即扫一次，之后每 24 小时扫一次。
// 失败只记日志，不影响服务启动。
func StartExpiryWatcher(interval time.Duration) {
	run := func() {
		n, err := FreezeExpiredBatches(time.Now())
		if err != nil {
			log.Printf("[过期冻结] 执行失败: %v", err)
			return
		}
		if n > 0 {
			log.Printf("[过期冻结] 已冻结 %d 个过期批次", n)
		}
	}
	run()
	if interval <= 0 {
		interval = 24 * time.Hour
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			run()
		}
	}()
}
