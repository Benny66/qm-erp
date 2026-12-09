package services

import (
	"testing"
	"time"

	"qm-erp/database"
	"qm-erp/models"
)

func setupI2TestDB(t *testing.T) {
	t.Helper()
	setupMasterTestDB(t)
	if err := database.DB.AutoMigrate(
		&models.PoolBatch{}, &models.PoolBatchSource{}, &models.PoolOperation{}, &models.PoolAbnormal{}, &models.PoolOutbound{},
		&models.Recipe{}, &models.RecipeItem{}, &models.ProductionOrder{}, &models.MaterialIssue{}, &models.MaterialIssueItem{}, &models.WorkReport{},
		&models.QcItem{}, &models.QcScheme{}, &models.QcSchemeItem{}, &models.QcInspection{}, &models.QcInspectionValue{}, &models.Nonconformity{},
		&models.InboundOrder{}, &models.InboundOrderItem{}, &models.AuditChange{},
	); err != nil {
		t.Fatalf("迁移 I-2 表失败: %v", err)
	}
}

func i2Batch(t *testing.T, qc, stock string, expiry *time.Time, earliest *time.Time) models.InventoryBatch {
	t.Helper()
	mat := models.Material{Code: "FG" + time.Now().Format("150405.000000"), Name: "青梅鲜果", Category: models.MaterialCategoryFresh, BaseUnit: "kg", Status: 1}
	database.DB.Create(&mat)
	wh := models.Warehouse{Code: "W" + time.Now().Format("150405.000000"), Name: "原料库", Type: models.WarehouseTypeRaw, Status: 1}
	database.DB.Create(&wh)
	b := models.InventoryBatch{BatchNo: "XG" + time.Now().Format("150405.000000"), MaterialID: mat.ID, WarehouseID: wh.ID,
		Qty: 100, AvailableQty: 100, QcStatus: qc, StockStatus: stock, InDate: time.Now(), ExpiryDate: expiry, EarliestShipDate: earliest}
	if err := database.DB.Create(&b).Error; err != nil {
		t.Fatalf("创建批次失败: %v", err)
	}
	return b
}

// Test_CheckOutboundFourGuards 四类出库拦截：冻结、质检不合格、过期、陈化期未到。
func Test_CheckOutboundFourGuards(t *testing.T) {
	setupI2TestDB(t)
	future := time.Now().AddDate(0, 0, 30)
	past := time.Now().AddDate(0, 0, -1)

	cases := []struct {
		name     string
		qc       string
		stock    string
		expiry   *time.Time
		earliest *time.Time
	}{
		{"冻结", models.QcStatusQualified, models.StockStatusFrozen, nil, nil},
		{"质检不合格", models.QcStatusUnqualified, models.StockStatusNormal, nil, nil},
		{"已过期", models.QcStatusQualified, models.StockStatusNormal, &past, nil},
		{"陈化期未到", models.QcStatusQualified, models.StockStatusNormal, nil, &future},
	}
	ids := make([]uint, 0, len(cases))
	names := make([]string, 0, len(cases))
	for _, tc := range cases {
		b := i2Batch(t, tc.qc, tc.stock, tc.expiry, tc.earliest)
		ids = append(ids, b.ID)
		names = append(names, tc.name)
	}
	ok := i2Batch(t, models.QcStatusQualified, models.StockStatusNormal, nil, nil)
	tx := database.DB.Begin()
	defer tx.Rollback()
	for i, id := range ids {
		if _, err := CheckOutbound(tx, id, 10, OutboundContext{Purpose: "领料", DocNo: "T1", OperatorID: 1}); err == nil {
			t.Fatalf("%s 应被拦截", names[i])
		}
	}
	if _, err := CheckOutbound(tx, ok.ID, 10, OutboundContext{Purpose: "领料", DocNo: "T1", OperatorID: 1}); err != nil {
		t.Fatalf("正常批次被误拦：%v", err)
	}
}

// Test_ConsumeBatchWritesTxn 扣减必须落流水且可用量同步。
func Test_ConsumeBatchWritesTxn(t *testing.T) {
	setupI2TestDB(t)
	b := i2Batch(t, models.QcStatusQualified, models.StockStatusNormal, nil, nil)
	tx := database.DB.Begin()
	defer tx.Rollback()
	if err := ConsumeBatch(tx, &b, 30, OutboundContext{Purpose: "领料", DocNo: "LL001", OperatorID: 7}); err != nil {
		t.Fatalf("扣减失败: %v", err)
	}
	var got models.InventoryBatch
	tx.First(&got, b.ID)
	if got.Qty != 70 || got.AvailableQty != 70 {
		t.Fatalf("扣减后数量错误：%+v", got)
	}
	var count int64
	tx.Model(&models.InventoryTxn{}).Where("batch_id = ? AND doc_no = ?", b.ID, "LL001").Count(&count)
	if count != 1 {
		t.Fatalf("应写 1 条流水，实际 %d", count)
	}
}

// Test_RequirementPreview 按配方与批量展开需求。
func Test_RequirementPreview(t *testing.T) {
	setupI2TestDB(t)
	mat := models.Material{Code: "AU000001", Name: "食盐", Category: "辅料", BaseUnit: "kg", Status: 1}
	database.DB.Create(&mat)
	tpl := models.ProcessTemplate{Code: "PT01", Name: "标准工序", Line: "一车间", Version: 1, Status: "已生效"}
	database.DB.Create(&tpl)
	r := models.Recipe{Code: "R01", Name: "演示配方", ProductID: 1, Version: 1, Status: models.RecipeStatusEffective, StdBatchQty: 1000, TemplateID: tpl.ID}
	database.DB.Create(&r)
	database.DB.Create(&models.RecipeItem{RecipeID: r.ID, MaterialID: mat.ID, Qty: 50, LossRate: 10})
	rows, err := RequirementPreview(r.ID, 2000)
	if err != nil || len(rows) != 1 {
		t.Fatalf("展开失败：%v %+v", err, rows)
	}
	if rows[0].RequiredQty != 110 {
		t.Fatalf("需求应为 110kg，实际 %.2f", rows[0].RequiredQty)
	}
}

// Test_ApproveNonconformityTwoPerson 报废销毁需两名不同审批人。
func Test_ApproveNonconformityTwoPerson(t *testing.T) {
	setupI2TestDB(t)
	b := i2Batch(t, models.QcStatusUnqualified, models.StockStatusFrozen, nil, nil)
	n := models.Nonconformity{SerialNo: "BH001", BatchID: b.ID, Qty: b.Qty, Status: models.NonconformityPending, Disposal: models.DisposalScrap, ApprovedBy: 1}
	if err := database.DB.Create(&n).Error; err != nil {
		t.Fatal(err)
	}
	if err := ApproveNonconformity(n.ID, 1, models.DisposalScrap, "复核"); err == nil {
		t.Fatal("同一审批人二次复核应被拒绝")
	}
	if err := ApproveNonconformity(n.ID, 2, models.DisposalScrap, "同意"); err != nil {
		t.Fatalf("第二名审批人应通过：%v", err)
	}
	var got models.Nonconformity
	database.DB.First(&got, n.ID)
	if got.Status != models.NonconformityClosed || got.SecondApprovedBy != 2 {
		t.Fatalf("两级审批未关闭：%+v", got)
	}
}

// Test_DegradeReleasesBatch 降级处置按让步接收放行。
func Test_DegradeReleasesBatch(t *testing.T) {
	setupI2TestDB(t)
	b := i2Batch(t, models.QcStatusUnqualified, models.StockStatusFrozen, nil, nil)
	n := models.Nonconformity{SerialNo: "BH002", BatchID: b.ID, Qty: b.Qty, Status: models.NonconformityPending}
	database.DB.Create(&n)
	if err := ApproveNonconformity(n.ID, 7, models.DisposalDegrade, "降为二级"); err != nil {
		t.Fatalf("降级审批失败：%v", err)
	}
	var got models.InventoryBatch
	database.DB.First(&got, b.ID)
	if got.QcStatus != models.QcStatusConcession || got.StockStatus != models.StockStatusNormal || got.AvailableQty != 100 {
		t.Fatalf("降级后批次状态错误：%+v", got)
	}
}

// Test_CreateInboundAuxRequiresSupplierBatch 辅料/包材入库必须有供应商批号。
func Test_CreateInboundAuxRequiresSupplierBatch(t *testing.T) {
	setupI2TestDB(t)
	mat := models.Material{Code: "AUX01", Name: "食盐", Category: "辅料", BaseUnit: "kg", Status: 1}
	database.DB.Create(&mat)
	_, err := CreateInbound(InboundInput{Type: models.InboundAuxiliary, WarehouseID: 1, Items: []InboundItemInput{{MaterialID: mat.ID, Qty: 10}}}, 1)
	if err == nil {
		t.Fatal("缺供应商批号应报错")
	}
}
