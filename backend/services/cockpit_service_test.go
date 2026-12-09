package services

import (
	"testing"
	"time"

	"qm-erp/database"
	"qm-erp/models"
)

// Test_BuildCockpit 驾驶舱聚合今日/本季/库存/待办，未上线指标标记 false。
func Test_BuildCockpit(t *testing.T) {
	setupPurchaseTestDB(t)
	supplier, material, wh := seedPurchaseFixtures(t)

	r, _, err := CreatePurchaseReceipt(baseReceiptInput(supplier, material, "uuid-cockpit"), 7)
	if err != nil {
		t.Fatalf("开单失败: %v", err)
	}
	// 把首单放进本季，验证「本季」与「今日」是两个口径。
	seasonStart := time.Date(time.Now().Year(), 4, 1, 0, 0, 0, 0, time.Local)
	if time.Now().Before(seasonStart) {
		seasonStart = seasonStart.AddDate(-1, 0, 0)
	}
	database.DB.Model(&models.PurchaseReceipt{}).Where("id = ?", r.ID).
		Update("purchased_at", seasonStart.AddDate(0, 0, 1))
	if _, err := InspectReceipt(r.ID, InspectInput{Conclusion: models.ConclusionQualified, WarehouseID: wh.ID}, 8, "qc", false); err != nil {
		t.Fatalf("验收失败: %v", err)
	}

	large := baseReceiptInput(supplier, material, "uuid-cockpit-large")
	large.GrossWeight = 6002
	large.TareWeight = 2
	if _, _, err := CreatePurchaseReceipt(large, 7); err != nil {
		t.Fatalf("大额开单失败: %v", err)
	}

	cp := BuildCockpit(time.Now())
	if cp.TodayCount != 1 || cp.PendingLargeWeightCount != 1 {
		t.Fatalf("今日单数/大额待审不正确: %+v", cp)
	}
	if cp.SeasonCount != 1 {
		t.Fatalf("本季单数应为 1，实际 %d", cp.SeasonCount)
	}
	if len(cp.Inventory) != 3 {
		t.Fatalf("库存应返回三类，实际 %+v", cp.Inventory)
	}
	if cp.Inventory[0].Category != models.MaterialCategoryFresh || cp.Inventory[0].Qty != r.NetWeight {
		t.Fatalf("鲜果库存不正确: %+v", cp.Inventory[0])
	}
	if cp.InPoolAvailable || cp.OrdersAvailable {
		t.Fatal("I-2/I-3 指标必须标记未上线")
	}
	if len(cp.Warnings) != 0 {
		t.Fatalf("不应有统计警告: %v", cp.Warnings)
	}
}
