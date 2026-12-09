package services

import (
	"testing"
	"time"

	"qm-erp/config"
	"qm-erp/database"
	"qm-erp/models"
)

// setupPurchaseTestDB 基础资料 + 收购/结算表。
func setupPurchaseTestDB(t *testing.T) {
	t.Helper()
	setupMasterTestDB(t)
	if err := database.DB.AutoMigrate(&models.Settlement{}, &models.SettlementItem{}); err != nil {
		t.Fatalf("迁移结算表失败: %v", err)
	}
}

// seedPurchaseFixtures 建供应商/鲜果物料/仓库/生效价。
func seedPurchaseFixtures(t *testing.T) (models.Supplier, models.Material, models.Warehouse) {
	t.Helper()
	farmer := models.Supplier{Name: "陈伯", Type: models.SupplierTypeFarmer, Origin: "普宁高埔",
		SettleType: models.SettleTypeCash, AssessmentStatus: models.SupplierAssessmentQualified,
		Contact: "陈伯", Phone: "13800000000", Address: "普宁高埔", Status: 1}
	if err := CreateSupplier(&farmer); err != nil {
		t.Fatalf("创建供应商失败: %v", err)
	}
	material := models.Material{Name: "青梅鲜果", Category: models.MaterialCategoryFresh,
		Variety: "青竹梅", BaseUnit: "kg", Status: 1}
	if err := CreateMaterial(&material); err != nil {
		t.Fatalf("创建物料失败: %v", err)
	}
	wh := models.Warehouse{Code: "WH01", Name: "原料库", Type: models.WarehouseTypeRaw, Status: 1}
	if err := database.DB.Create(&wh).Error; err != nil {
		t.Fatalf("创建仓库失败: %v", err)
	}
	head, err := CreatePurchasePrice(PriceInput{
		EffectiveDate: time.Now().AddDate(0, 0, -1),
		Items: []models.PurchasePriceItem{
			{Variety: "青竹梅", Grade: models.GradeFirst, UnitPrice: 5, DeviationThreshold: 10},
		},
	}, 1)
	if err != nil {
		t.Fatalf("创建价格表失败: %v", err)
	}
	if err := SubmitPurchasePrice(head.ID); err != nil {
		t.Fatalf("提交价格失败: %v", err)
	}
	if err := ApprovePurchasePrice(head.ID, 9); err != nil {
		t.Fatalf("审批价格失败: %v", err)
	}
	return farmer, material, wh
}

func baseReceiptInput(supplier models.Supplier, material models.Material, uuid string) ReceiptInput {
	return ReceiptInput{
		ClientUUID:  uuid,
		PurchasedAt: time.Now(),
		Point:       "高埔磅点",
		SupplierID:  supplier.ID,
		MaterialID:  material.ID,
		Grade:       models.GradeFirst,
		GrossWeight: 102,
		TareWeight:  2,
		SettleType:  models.SettleTypeCash,
	}
}

// Test_CreateReceiptNetAndPrice 净重=毛重-皮重-扣杂，价格自动取库。
func Test_CreateReceiptNetAndPrice(t *testing.T) {
	setupPurchaseTestDB(t)
	supplier, material, _ := seedPurchaseFixtures(t)

	in := baseReceiptInput(supplier, material, "uuid-1")
	in.ImpurityWeight = 2
	in.ImpurityReason = "枝叶"
	r, dup, err := CreatePurchaseReceipt(in, 7)
	if err != nil {
		t.Fatalf("开单失败: %v", err)
	}
	if dup {
		t.Fatal("首次开单不应是重复")
	}
	if r.NetWeight != 98 {
		t.Fatalf("净重应为 98，实际 %v", r.NetWeight)
	}
	if r.UnitPrice != 5 || r.PriceSource != "价格库" {
		t.Fatalf("应取到价格库 5 元，实际 %+v", r)
	}
	if r.Amount != 490 {
		t.Fatalf("金额应为 490，实际 %v", r.Amount)
	}
	if r.Status != models.ReceiptStatusWeighed || r.Conclusion != models.ConclusionPending {
		t.Fatalf("新单应为已过磅/待检，实际 %s/%s", r.Status, r.Conclusion)
	}
	if len(r.SerialNo) == 0 {
		t.Fatal("单据号不能为空")
	}

	// 扣杂不填原因要拒绝
	bad := baseReceiptInput(supplier, material, "uuid-2")
	bad.ImpurityWeight = 1
	if _, _, err := CreatePurchaseReceipt(bad, 7); err == nil {
		t.Fatal("有扣杂未填原因应报错")
	}
}

// Test_ReceiptIdempotent 同一 client_uuid 重复上传返回原单。
func Test_ReceiptIdempotent(t *testing.T) {
	setupPurchaseTestDB(t)
	supplier, material, _ := seedPurchaseFixtures(t)

	in := baseReceiptInput(supplier, material, "uuid-dup")
	first, _, err := CreatePurchaseReceipt(in, 7)
	if err != nil {
		t.Fatalf("首单失败: %v", err)
	}
	second, dup, err := CreatePurchaseReceipt(in, 7)
	if err != nil {
		t.Fatalf("重复上传不应报错: %v", err)
	}
	if !dup || second.ID != first.ID {
		t.Fatalf("重复上传应返回原单 %d，实际 %d dup=%v", first.ID, second.ID, dup)
	}
}

// Test_ReceiptDeviationNeedsApproval 改价偏离超阈值必须填原因并标记待审。
func Test_ReceiptDeviationNeedsApproval(t *testing.T) {
	setupPurchaseTestDB(t)
	supplier, material, _ := seedPurchaseFixtures(t)

	in := baseReceiptInput(supplier, material, "uuid-dev")
	in.UnitPrice = 6 // 偏离 20%
	if _, _, err := CreatePurchaseReceipt(in, 7); err == nil {
		t.Fatal("偏离超阈值且未填原因应报错")
	}
	in.PriceReason = "果径大，加价"
	r, _, err := CreatePurchaseReceipt(in, 7)
	if err != nil {
		t.Fatalf("填了原因仍失败: %v", err)
	}
	if !r.PricePendingApproval || r.DeviationRatio != 20 {
		t.Fatalf("应标记待审批且偏离 20%%，实际 %+v", r)
	}

	// 非管理员不能验收待审批单
	_, err = InspectReceipt(r.ID, InspectInput{Conclusion: models.ConclusionQualified, WarehouseID: 1}, 8, "qc", false)
	if err == nil {
		t.Fatal("改价待审批的单据非管理员不应能验收")
	}
}

// Test_InspectCreatesBatch 验收合格生成鲜果批次 + 入库流水；制单≠验收。
func Test_InspectCreatesBatch(t *testing.T) {
	setupPurchaseTestDB(t)
	supplier, material, wh := seedPurchaseFixtures(t)

	in := baseReceiptInput(supplier, material, "uuid-inspect")
	r, _, err := CreatePurchaseReceipt(in, 7)
	if err != nil {
		t.Fatalf("开单失败: %v", err)
	}

	// 制单人与验收人相同（非超管）应拒绝
	if _, err := InspectReceipt(r.ID, InspectInput{Conclusion: models.ConclusionQualified, WarehouseID: wh.ID}, 7, "weigher", false); err == nil {
		t.Fatal("制单人不能验收自己的单")
	}

	out, err := InspectReceipt(r.ID, InspectInput{Conclusion: models.ConclusionQualified, WarehouseID: wh.ID}, 8, "qc", false)
	if err != nil {
		t.Fatalf("验收失败: %v", err)
	}
	if out.Status != models.ReceiptStatusInStock || out.BatchNo == "" {
		t.Fatalf("验收后应为已入库且有批次号，实际 %+v", out)
	}

	var batch models.InventoryBatch
	if err := database.DB.Where("batch_no = ?", out.BatchNo).First(&batch).Error; err != nil {
		t.Fatalf("未生成批次: %v", err)
	}
	if batch.Qty != r.NetWeight || batch.WarehouseID != wh.ID || batch.SourceNo != r.SerialNo {
		t.Fatalf("批次字段不正确: %+v", batch)
	}
	var txn models.InventoryTxn
	if err := database.DB.Where("batch_id = ?", batch.ID).First(&txn).Error; err != nil {
		t.Fatalf("未生成入库流水: %v", err)
	}
	if txn.AfterQty != r.NetWeight || txn.TxnType != "收购入库" {
		t.Fatalf("流水不正确: %+v", txn)
	}
}

// Test_SettlementNoDoublePay 结算防重复、部分付款状态流转。
func Test_SettlementNoDoublePay(t *testing.T) {
	setupPurchaseTestDB(t)
	supplier, material, wh := seedPurchaseFixtures(t)

	in := baseReceiptInput(supplier, material, "uuid-settle")
	r, _, err := CreatePurchaseReceipt(in, 7)
	if err != nil {
		t.Fatalf("开单失败: %v", err)
	}
	if _, err := InspectReceipt(r.ID, InspectInput{Conclusion: models.ConclusionQualified, WarehouseID: wh.ID}, 8, "qc", false); err != nil {
		t.Fatalf("验收失败: %v", err)
	}

	s, err := CreateSettlement(SettlementInput{
		SupplierID: supplier.ID, ReceiptIDs: []uint{r.ID}, PayMethod: "银行转账",
	}, 9)
	if err != nil {
		t.Fatalf("结算失败: %v", err)
	}
	if s.TotalAmount != r.Amount || s.Status != models.SettleStatusUnpaid || s.AuditStatus != models.SettlementAuditPending {
		t.Fatalf("新建结算应为待审核/未结算，实际 %+v", s)
	}
	// 未审核不得付款
	if err := AddSettlementPayment(s.ID, 100, "现金", ""); err == nil {
		t.Fatal("未审核结算不得付款")
	}
	if _, err := AuditSettlement(s.ID, 10, false, ""); err != nil {
		t.Fatalf("结算审核失败: %v", err)
	}
	if err := AddSettlementPayment(s.ID, 100, "银行转账", ""); err != nil {
		t.Fatalf("部分付款失败: %v", err)
	}
	database.DB.First(s, s.ID)
	if s.Status != models.SettleStatusPartial {
		t.Fatalf("部分付款状态应为部分结算，实际 %+v", s)
	}
	var partial models.PurchaseReceipt
	database.DB.First(&partial, r.ID)
	if partial.Status != models.ReceiptStatusInStock || partial.SettleStatus != models.SettleStatusPartial {
		t.Fatalf("部分付款时收购单应保持已入库/部分结算，实际 %s/%s", partial.Status, partial.SettleStatus)
	}

	// 同一张单再次结算必须拒绝
	if _, err := CreateSettlement(SettlementInput{SupplierID: supplier.ID, ReceiptIDs: []uint{r.ID}}, 9); err == nil {
		t.Fatal("重复结算应拒绝")
	}

	// 付款超额拒绝，补足后状态为已结算
	if err := AddSettlementPayment(s.ID, s.UnpaidAmount+1, "", ""); err == nil {
		t.Fatal("超额付款应拒绝")
	}
	if err := AddSettlementPayment(s.ID, s.UnpaidAmount, "现金", "PZ001"); err != nil {
		t.Fatalf("补足付款失败: %v", err)
	}
	var got models.Settlement
	database.DB.First(&got, s.ID)
	if got.Status != models.SettleStatusPaid || got.UnpaidAmount != 0 {
		t.Fatalf("付清后应为已结算，实际 %+v", got)
	}
	var receipt models.PurchaseReceipt
	database.DB.First(&receipt, r.ID)
	if receipt.SettleStatus != models.SettleStatusPaid {
		t.Fatalf("付清后收购单结算状态应为已结算，实际 %s", receipt.SettleStatus)
	}
}

// Test_LargeWeightApproval 单笔净重超阈值进入主管审核，验收前必须放行。
func Test_LargeWeightApproval(t *testing.T) {
	setupPurchaseTestDB(t)
	supplier, material, wh := seedPurchaseFixtures(t)

	in := baseReceiptInput(supplier, material, "uuid-large")
	in.GrossWeight = 6002
	in.TareWeight = 2
	r, _, err := CreatePurchaseReceipt(in, 7)
	if err != nil {
		t.Fatalf("开单失败: %v", err)
	}
	if !r.LargeWeightPending {
		t.Fatal("净重 6000kg 应进入大额待审")
	}
	if _, err := InspectReceipt(r.ID, InspectInput{Conclusion: models.ConclusionQualified, WarehouseID: wh.ID}, 8, "qc", false); err == nil {
		t.Fatal("大额待审未经主管审核不得验收")
	}
	if _, err := ApproveLargeWeight(r.ID, 7, false, ""); err == nil {
		t.Fatal("制单人不能审核自己的大额单")
	}
	if _, err := ApproveLargeWeight(r.ID, 9, false, "现场复核"); err != nil {
		t.Fatalf("主管审核失败: %v", err)
	}
	// 改单把净重降到阈值内，必须清空旧的大额审批痕迹。
	updated := baseReceiptInput(supplier, material, "uuid-large")
	updated.GrossWeight = 102
	updated.TareWeight = 2
	if err := UpdatePurchaseReceipt(r.ID, updated, 7); err != nil {
		t.Fatalf("改单失败: %v", err)
	}
	var got models.PurchaseReceipt
	if err := database.DB.First(&got, r.ID).Error; err != nil {
		t.Fatalf("读取改单结果失败: %v", err)
	}
	if got.LargeWeightPending || got.LargeWeightApprovedBy != 0 || got.LargeWeightApprovedAt != nil {
		t.Fatalf("净重变更后应清空大额审批: %+v", got)
	}
	out, err := InspectReceipt(r.ID, InspectInput{Conclusion: models.ConclusionQualified, WarehouseID: wh.ID}, 8, "qc", false)
	if err != nil || out.Status != models.ReceiptStatusInStock {
		t.Fatalf("审核后验收失败: %v %+v", err, out)
	}
}

// Test_RejectRequiresDisposal 拒收必须同时记录原因与处置方式。
func Test_RejectRequiresDisposal(t *testing.T) {
	setupPurchaseTestDB(t)
	supplier, material, _ := seedPurchaseFixtures(t)

	r, _, err := CreatePurchaseReceipt(baseReceiptInput(supplier, material, "uuid-reject"), 7)
	if err != nil {
		t.Fatalf("开单失败: %v", err)
	}
	if _, err := InspectReceipt(r.ID, InspectInput{Conclusion: models.ConclusionRejected, RejectReason: "霉变"}, 8, "qc", false); err == nil {
		t.Fatal("拒收未填处置方式应报错")
	}
	out, err := InspectReceipt(r.ID, InspectInput{Conclusion: models.ConclusionRejected, RejectReason: "霉变", Disposal: "退回农户"}, 8, "qc", false)
	if err != nil || out.Status != models.ReceiptStatusRejected {
		t.Fatalf("拒收失败: %v %+v", err, out)
	}
}

// Test_LargeWeightBoundary 阈值边界：等于阈值不触发，超过 1kg 触发。
func Test_LargeWeightBoundary(t *testing.T) {
	old := config.GlobalConfig.Purchase.LargeWeightKg
	config.GlobalConfig.Purchase.LargeWeightKg = 5000
	defer func() { config.GlobalConfig.Purchase.LargeWeightKg = old }()

	if largeWeightExceeded(5000) {
		t.Fatal("净重等于 5000kg 不应进入大额待审")
	}
	if !largeWeightExceeded(5001) {
		t.Fatal("净重 5001kg 应进入大额待审")
	}
}
