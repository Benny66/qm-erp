package services

import (
	"testing"
	"time"

	"qm-erp/database"
	"qm-erp/models"
)

func setupInventoryTestDB(t *testing.T) {
	t.Helper()
	setupMasterTestDB(t)
	if err := database.DB.AutoMigrate(&models.InventoryCheck{}, &models.InventoryCheckItem{}, &models.AuditChange{}); err != nil {
		t.Fatalf("迁移盘点表失败: %v", err)
	}
}

// seedBatch 直接建一个可盘点的批次。
func seedBatch(t *testing.T, qty float64) (models.InventoryBatch, models.Material, models.Warehouse) {
	t.Helper()
	mat := models.Material{Code: "FG000001", Name: "青梅鲜果", Category: models.MaterialCategoryFresh, BaseUnit: "kg", Status: 1}
	if err := database.DB.Create(&mat).Error; err != nil {
		t.Fatalf("创建物料失败: %v", err)
	}
	wh := models.Warehouse{Code: "WH01", Name: "原料库", Type: models.WarehouseTypeRaw, Status: 1}
	if err := database.DB.Create(&wh).Error; err != nil {
		t.Fatalf("创建仓库失败: %v", err)
	}
	b := models.InventoryBatch{
		BatchNo: "XG20260101001", MaterialID: mat.ID, WarehouseID: wh.ID,
		Qty: qty, AvailableQty: qty, QcStatus: models.QcStatusQualified,
		StockStatus: models.StockStatusNormal, InDate: time.Now(),
	}
	if err := database.DB.Create(&b).Error; err != nil {
		t.Fatalf("创建批次失败: %v", err)
	}
	return b, mat, wh
}

// Test_FreezeBatch 冻结需原因、可用量归零；解冻恢复；重复操作被拒。
func Test_FreezeBatch(t *testing.T) {
	setupInventoryTestDB(t)
	b, _, _ := seedBatch(t, 100)

	if err := FreezeBatch(b.ID, true, "", 1); err == nil {
		t.Fatal("冻结未填原因应报错")
	}
	if err := FreezeBatch(b.ID, true, "抽检异常", 1); err != nil {
		t.Fatalf("冻结失败: %v", err)
	}
	var got models.InventoryBatch
	database.DB.First(&got, b.ID)
	if got.StockStatus != models.StockStatusFrozen || got.AvailableQty != 0 {
		t.Fatalf("冻结后状态/可用量不正确: %+v", got)
	}
	if err := FreezeBatch(b.ID, true, "重复", 1); err == nil {
		t.Fatal("重复冻结应报错")
	}
	if err := FreezeBatch(b.ID, false, "复核通过", 1); err != nil {
		t.Fatalf("解冻失败: %v", err)
	}
	database.DB.First(&got, b.ID)
	if got.StockStatus != models.StockStatusNormal || got.AvailableQty != 100 {
		t.Fatalf("解冻后应恢复正常: %+v", got)
	}
}

// Test_CheckApprove 盘点：快照 → 录入差异 → 审核写调整流水；审核人≠录入人。
func Test_CheckApprove(t *testing.T) {
	setupInventoryTestDB(t)
	b, _, wh := seedBatch(t, 100)

	check, err := CreateCheck(wh.ID, 7, "月度盘点")
	if err != nil {
		t.Fatalf("创建盘点单失败: %v", err)
	}
	_, items, err := GetCheck(check.ID)
	if err != nil || len(items) != 1 {
		t.Fatalf("盘点明细应为 1 行: %v %d", err, len(items))
	}
	if items[0].BookQty != 100 {
		t.Fatalf("账面数量应为 100，实际 %v", items[0].BookQty)
	}

	// 差异未填原因应拒绝
	if err := SaveCheck(check.ID, CheckInput{Items: []CheckItemInput{{ID: items[0].ID, ActualQty: 95}}}, 7); err == nil {
		t.Fatal("有差异未填原因应报错")
	}
	if err := SaveCheck(check.ID, CheckInput{Items: []CheckItemInput{{ID: items[0].ID, ActualQty: 95, DiffReason: "破损"}}}, 7); err != nil {
		t.Fatalf("保存实盘失败: %v", err)
	}

	// 录入人自己审核应拒绝
	if err := ApproveCheck(check.ID, 7); err == nil {
		t.Fatal("审核人不能是录入人")
	}
	if err := ApproveCheck(check.ID, 8); err != nil {
		t.Fatalf("审核失败: %v", err)
	}

	var got models.InventoryBatch
	database.DB.First(&got, b.ID)
	if got.Qty != 95 {
		t.Fatalf("审核后批次数量应调整为 95，实际 %v", got.Qty)
	}
	var txn models.InventoryTxn
	if err := database.DB.Where("batch_id = ? AND txn_type = ?", b.ID, "盘点调整").First(&txn).Error; err != nil {
		t.Fatalf("未写调整流水: %v", err)
	}
	if txn.Qty != -5 || txn.AfterQty != 95 {
		t.Fatalf("调整流水不正确: %+v", txn)
	}
}

// Test_ListBatchesWarehouseScope 仓库范围收窄：非全量只能看到授权仓库。
func Test_ListBatchesWarehouseScope(t *testing.T) {
	setupInventoryTestDB(t)
	seedBatch(t, 10)
	wh2 := models.Warehouse{Code: "WH02", Name: "成品库", Type: models.WarehouseTypeFinished, Status: 1}
	database.DB.Create(&wh2)

	all, total, err := ListBatches(BatchQuery{Page: 1, Size: 10}, &models.DataScope{All: true})
	if err != nil || total != 1 || len(all) != 1 {
		t.Fatalf("全量应看到 1 个批次: %v %d", err, len(all))
	}
	none, total, err := ListBatches(BatchQuery{Page: 1, Size: 10}, &models.DataScope{WarehouseIDs: []uint{wh2.ID}})
	if err != nil {
		t.Fatalf("范围查询失败: %v", err)
	}
	if total != 0 || len(none) != 0 {
		t.Fatalf("授权其他仓库时应收窄为空，实际 %d", total)
	}
}

// Test_FreezeExpiredBatches 过期批次自动冻结，且不得人工解冻。
func Test_FreezeExpiredBatches(t *testing.T) {
	setupInventoryTestDB(t)
	b, _, _ := seedBatch(t, 50)
	yesterday := time.Now().AddDate(0, 0, -1)
	if err := database.DB.Model(&models.InventoryBatch{}).Where("id = ?", b.ID).
		Update("expiry_date", yesterday).Error; err != nil {
		t.Fatalf("设置过期日期失败: %v", err)
	}
	n, err := FreezeExpiredBatches(time.Now())
	if err != nil || n != 1 {
		t.Fatalf("应冻结 1 个过期批次: n=%d err=%v", n, err)
	}
	var got models.InventoryBatch
	database.DB.First(&got, b.ID)
	if got.StockStatus != models.StockStatusFrozen || got.AvailableQty != 0 {
		t.Fatalf("过期批次应冻结且可用量为 0: %+v", got)
	}
	if err := FreezeBatch(b.ID, false, "试着解冻", 1); err == nil {
		t.Fatal("过期批次不得解冻")
	}
}
