package services

import (
	"strings"
	"testing"
	"time"

	"qm-erp/database"
	"qm-erp/models"
)

// setupMasterTestDB 在通用测试库上补齐基础资料相关表。
func setupMasterTestDB(t *testing.T) {
	t.Helper()
	setupTestDB(t)
	err := database.DB.AutoMigrate(
		&models.Material{},
		&models.Supplier{},
		&models.SupplierEvaluation{},
		&models.Warehouse{},
		&models.WarehouseLocation{},
		&models.Pool{},
		&models.PurchasePrice{},
		&models.PurchasePriceItem{},
		&models.ProcessTemplate{},
		&models.ProcessStep{},
		&models.ProcessParam{},
		&models.BatchMapping{},
		&models.PurchaseReceipt{},
		&models.InventoryBatch{},
		&models.InventoryTxn{},
	)
	if err != nil {
		t.Fatalf("迁移基础资料表失败: %v", err)
	}
}

// Test_MaterialCodeAndValidation 物料编码按大类前缀生成，成品缺执行标准要拦截。
func Test_MaterialCodeAndValidation(t *testing.T) {
	setupMasterTestDB(t)

	fresh := &models.Material{Name: "青梅鲜果", Category: models.MaterialCategoryFresh,
		Variety: "青竹梅", BaseUnit: "kg", Status: 1}
	if err := CreateMaterial(fresh); err != nil {
		t.Fatalf("创建鲜果物料失败: %v", err)
	}
	if !strings.HasPrefix(fresh.Code, "FG") || len(fresh.Code) != 8 {
		t.Fatalf("鲜果编码应为 FG+2 位子类+4 位流水，实际 %q", fresh.Code)
	}

	// 同大类第二件应连续递增
	second := &models.Material{Name: "青梅鲜果二级", Category: models.MaterialCategoryFresh,
		Variety: "青竹梅", BaseUnit: "kg", Status: 1}
	if err := CreateMaterial(second); err != nil {
		t.Fatalf("创建第二件鲜果失败: %v", err)
	}
	if second.Code == fresh.Code {
		t.Fatalf("两件物料编码不能相同: %q", second.Code)
	}

	// 成品缺执行标准/SC 类别必须拒绝
	bad := &models.Material{Name: "话梅", Category: models.MaterialCategoryFinished,
		Spec: "50g", BaseUnit: "袋", ShelfLifeDays: 365, Status: 1}
	if err := CreateMaterial(bad); err == nil {
		t.Fatal("成品缺执行标准时应报错")
	}

	// 非法大类必须拒绝
	badCat := &models.Material{Name: "未知", Category: "随便", BaseUnit: "kg", Status: 1}
	if err := CreateMaterial(badCat); err == nil {
		t.Fatal("非法物料大类应报错")
	}
}

// Test_SupplierRequiredFields 企业供应商必须填统一社会信用代码，农户必须填产地。
func Test_SupplierRequiredFields(t *testing.T) {
	setupMasterTestDB(t)

	farmer := &models.Supplier{Name: "陈伯", Type: models.SupplierTypeFarmer,
		SettleType: models.SettleTypeCash, AssessmentStatus: models.SupplierAssessmentQualified,
		Contact: "陈伯", Phone: "13800000000", Address: "普宁高埔", Status: 1}
	if err := CreateSupplier(farmer); err == nil {
		t.Fatal("农户缺产地应报错")
	}
	farmer.Origin = "普宁高埔"
	if err := CreateSupplier(farmer); err != nil {
		t.Fatalf("创建农户失败: %v", err)
	}
	if !strings.HasPrefix(farmer.Code, "SUP") {
		t.Fatalf("供应商编码应以 SUP 开头，实际 %q", farmer.Code)
	}

	company := &models.Supplier{Name: "某食品公司", Type: models.SupplierTypeCompany,
		SettleType: "账期", SettleDays: 30, AssessmentStatus: models.SupplierAssessmentObserving,
		Contact: "李经理", Phone: "13900000000", Address: "汕头", Status: 1}
	if err := CreateSupplier(company); err == nil {
		t.Fatal("企业供应商缺统一社会信用代码应报错")
	}
}

// Test_PriceApproveAndResolve 价格表审批后旧价失效，取价支持价格库/手工偏离待审批。
func Test_PriceApproveAndResolve(t *testing.T) {
	setupMasterTestDB(t)

	day := time.Now()
	in := PriceInput{
		EffectiveDate: day,
		Items: []models.PurchasePriceItem{
			{Variety: "青竹梅", Grade: models.GradeFirst, UnitPrice: 5, DeviationThreshold: 10},
		},
	}
	head, err := CreatePurchasePrice(in, 1)
	if err != nil {
		t.Fatalf("创建价格表失败: %v", err)
	}
	if head.Status != models.PriceStatusDraft {
		t.Fatalf("新价格表应为草稿，实际 %q", head.Status)
	}
	// 未生效时不应取到价格库价
	if _, err := ResolvePrice("青竹梅", models.GradeFirst, day, 0, 0); err == nil {
		t.Fatal("草稿价格不应参与取价")
	}

	if err := SubmitPurchasePrice(head.ID); err != nil {
		t.Fatalf("提交审核失败: %v", err)
	}
	if err := ApprovePurchasePrice(head.ID, 9); err != nil {
		t.Fatalf("审批失败: %v", err)
	}

	quote, err := ResolvePrice("青竹梅", models.GradeFirst, day, 0, 0)
	if err != nil {
		t.Fatalf("取价失败: %v", err)
	}
	if quote.Source != "价格库" || quote.UnitPrice != 5 {
		t.Fatalf("应取到价格库 5 元，实际 %+v", quote)
	}

	// 客户端以 UTC 时间戳开单（移动端 ISO Z），仍应按本地业务日取到当天价格。
	utcNoon := time.Date(day.Year(), day.Month(), day.Day(), 12, 0, 0, 0, time.Local).UTC()
	if _, err := ResolvePrice("青竹梅", models.GradeFirst, utcNoon, 0, 0); err != nil {
		t.Fatalf("UTC 时间戳取价失败: %v", err)
	}

	// 手工价偏离 20% > 阈值 10% → 待审批
	manual, err := ResolvePrice("青竹梅", models.GradeFirst, day, 6, 0)
	if err != nil {
		t.Fatalf("手工取价失败: %v", err)
	}
	if !manual.PendingApproval || manual.DeviationRatio != 20 || manual.Source != "手工" {
		t.Fatalf("手工价应标记待审批且偏离 20%%，实际 %+v", manual)
	}

	// 手工价在阈值内 → 不待审批
	ok, _ := ResolvePrice("青竹梅", models.GradeFirst, day, 5.2, 0)
	if ok.PendingApproval {
		t.Fatalf("偏离 4%% 不应待审批: %+v", ok)
	}

	// 无参照价的手工价一律待审批
	none, err := ResolvePrice("未知品种", models.GradeFirst, day, 3, 0)
	if err != nil {
		t.Fatalf("无参照价手工取价应放行: %v", err)
	}
	if !none.PendingApproval {
		t.Fatal("无参照价的手工价必须待审批")
	}
}

// Test_PoolCodeAndCapacity 池号按 P-区+库位-流水 生成，装池不能超容量。
func Test_PoolCodeAndCapacity(t *testing.T) {
	setupMasterTestDB(t)

	p := &models.Pool{Zone: "a", LocationCode: "01", ContainerType: "水泥池",
		Workshop: "盐渍一车间", CapacityKg: 1000, Status: models.PoolStatusIdle}
	if err := CreatePool(p); err != nil {
		t.Fatalf("创建腌制池失败: %v", err)
	}
	if p.Code != "P-A01-001" {
		t.Fatalf("池号应为 P-A01-001，实际 %q", p.Code)
	}

	p2 := &models.Pool{Zone: "A", LocationCode: "01", ContainerType: "水泥池",
		Workshop: "盐渍一车间", CapacityKg: 1000, Status: models.PoolStatusIdle}
	if err := CreatePool(p2); err != nil {
		t.Fatalf("创建第二个池失败: %v", err)
	}
	if p2.Code != "P-A01-002" {
		t.Fatalf("同区同库位第二个池应为 002，实际 %q", p2.Code)
	}

	if err := PoolCapacityLine(p2, 1200); err == nil {
		t.Fatal("超过容量应报错")
	}
	if err := PoolCapacityLine(p2, 500); err != nil {
		t.Fatalf("容量内应放行: %v", err)
	}
}

// Test_ProcessPublishAndVersion 工序模板发布后旧版本停用，新版本从草稿开始。
func Test_ProcessPublishAndVersion(t *testing.T) {
	setupMasterTestDB(t)

	steps := []ProcessStepInput{
		{Seq: 1, Name: "清洗", KeyStep: true, StdHours: 0.5,
			Params: []ProcessParamInput{{Name: "水压", Unit: "MPa", MinValue: 0.2, MaxValue: 0.4, Required: true}}},
		{Seq: 2, Name: "盐渍", TriggerQC: true, StdHours: 24},
	}
	tpl, err := CreateProcessTemplate(ProcessInput{Name: "盐渍梅坯标准工艺", Line: models.LinePlumBillet, Steps: steps})
	if err != nil {
		t.Fatalf("创建工序模板失败: %v", err)
	}
	if tpl.Version != 1 || tpl.Status != models.ProcessStatusDraft {
		t.Fatalf("新模板应为 v1 草稿，实际 v%d %s", tpl.Version, tpl.Status)
	}
	if err := PublishProcessTemplate(tpl.ID); err != nil {
		t.Fatalf("发布模板失败: %v", err)
	}

	v2, err := NewProcessVersion(tpl.ID)
	if err != nil {
		t.Fatalf("新建版本失败: %v", err)
	}
	if v2.Version != 2 || v2.Code != tpl.Code || v2.Status != models.ProcessStatusDraft {
		t.Fatalf("新版本应同为 %s 的 v2 草稿，实际 %+v", tpl.Code, v2)
	}
	detail, err := GetProcessTemplate(v2.ID)
	if err != nil {
		t.Fatalf("读取新版本详情失败: %v", err)
	}
	if len(detail.Steps) != 2 || len(detail.Steps[0].Params) != 1 {
		t.Fatalf("新版本应复制工序与参数，实际 %+v", detail.Steps)
	}
}

// Test_BatchMappingDuplicate 同物料下旧批次号不能重复映射。
func Test_BatchMappingDuplicate(t *testing.T) {
	setupMasterTestDB(t)

	material := &models.Material{Name: "梅坯", Category: models.MaterialCategoryPlumBillet,
		BaseUnit: "kg", ShelfLifeDays: 365, Status: 1}
	if err := CreateMaterial(material); err != nil {
		t.Fatalf("创建梅坯失败: %v", err)
	}

	m := &models.BatchMapping{OldBatchNo: "OLD-001", NewBatchNo: "MP260101001",
		MaterialID: material.ID, Qty: 100, Source: "期初导入"}
	if err := CreateBatchMapping(m); err != nil {
		t.Fatalf("创建映射失败: %v", err)
	}
	dup := &models.BatchMapping{OldBatchNo: "OLD-001", NewBatchNo: "MP260101002",
		MaterialID: material.ID, Qty: 50, Source: "期初导入"}
	if err := CreateBatchMapping(dup); err == nil {
		t.Fatal("同物料旧批次号重复应报错")
	}
	got, err := ResolveBatchMapping("OLD-001")
	if err != nil || got.NewBatchNo != "MP260101001" {
		t.Fatalf("按旧号查新号失败: %+v, %v", got, err)
	}
}

// Test_PriceBulkFallback 分等级无价时回落统果价。
func Test_PriceBulkFallback(t *testing.T) {
	setupMasterTestDB(t)

	in := PriceInput{
		EffectiveDate: time.Now(),
		Items: []models.PurchasePriceItem{
			{Variety: "青竹梅", Grade: models.GradeBulk, UnitPrice: 3.5, DeviationThreshold: 10},
		},
	}
	head, err := CreatePurchasePrice(in, 1)
	if err != nil {
		t.Fatalf("创建统果价失败: %v", err)
	}
	if err := SubmitPurchasePrice(head.ID); err != nil {
		t.Fatalf("提交失败: %v", err)
	}
	if err := ApprovePurchasePriceAs(head.ID, 1, false); err == nil {
		t.Fatal("制单人不能审批自己创建的价格表")
	}
	if err := ApprovePurchasePriceAs(head.ID, 2, false); err != nil {
		t.Fatalf("审批失败: %v", err)
	}

	quote, err := ResolvePrice("青竹梅", models.GradeSpecial, time.Now(), 0, 0)
	if err != nil {
		t.Fatalf("一级无价应回落统果，实际报错: %v", err)
	}
	if quote.UnitPrice != 3.5 || quote.Source != "价格库" {
		t.Fatalf("应取统果价 3.5，实际 %+v", quote)
	}
}

// Test_ImportInitialBatches 期初导入生成历史批次、流水与旧号映射。
func Test_ImportInitialBatches(t *testing.T) {
	setupMasterTestDB(t)

	material := &models.Material{Name: "盐渍梅坯", Category: models.MaterialCategoryPlumBillet,
		BaseUnit: "kg", ShelfLifeDays: 730, Status: 1}
	if err := CreateMaterial(material); err != nil {
		t.Fatalf("创建梅坯失败: %v", err)
	}
	wh := &models.Warehouse{Code: "WH01", Name: "梅坯库", Type: models.WarehouseTypePlumBillet,
		LocationManaged: true, Status: 1}
	if err := database.DB.Create(wh).Error; err != nil {
		t.Fatalf("创建仓库失败: %v", err)
	}
	loc := &models.WarehouseLocation{WarehouseID: wh.ID, Code: "A01", Name: "A01", Status: 1}
	if err := database.DB.Create(loc).Error; err != nil {
		t.Fatalf("创建库位失败: %v", err)
	}

	rows := [][]string{
		{"物料编码", "仓库编码", "库位编码", "数量", "生产日期", "有效期至", "旧批次号"},
		{material.Code, "WH01", "A01", "1200.5", "2025-06-01", "2027-06-01", "OLD-2025-001"},
	}
	count, issues, err := ImportInitialBatches(rows, 7)
	if err != nil || len(issues) > 0 {
		t.Fatalf("期初导入失败: count=%d issues=%v err=%v", count, issues, err)
	}
	if count != 1 {
		t.Fatalf("应导入 1 条，实际 %d", count)
	}

	var batch models.InventoryBatch
	if err := database.DB.Where("material_id = ?", material.ID).First(&batch).Error; err != nil {
		t.Fatalf("未生成批次: %v", err)
	}
	if !batch.IsHistory || batch.Qty != 1200.5 || batch.AvailableQty != 1200.5 {
		t.Fatalf("历史批次字段不正确: %+v", batch)
	}
	if !strings.HasPrefix(batch.BatchNo, "INIT") {
		t.Fatalf("期初批次号应以 INIT 开头，实际 %q", batch.BatchNo)
	}
	mapping, err := ResolveBatchMapping("OLD-2025-001")
	if err != nil || mapping.NewBatchNo != batch.BatchNo {
		t.Fatalf("旧号映射应指向新批次，实际 %+v %v", mapping, err)
	}

	// 错误行要回显行号
	bad := [][]string{
		{"物料编码", "仓库编码", "库位编码", "数量", "生产日期", "有效期至", "旧批次号"},
		{"NOT-EXIST", "WH01", "A01", "10", "", "", ""},
	}
	_, issues, err = ImportInitialBatches(bad, 7)
	if err != nil || len(issues) != 1 || issues[0].Row != 2 {
		t.Fatalf("错误行应回显第 2 行，实际 issues=%v err=%v", issues, err)
	}
}

// Test_SupplierEvaluation 评估记录只增历史，不改写供应商当前状态。
func Test_SupplierEvaluation(t *testing.T) {
	setupMasterTestDB(t)
	s := models.Supplier{Name: "陈伯", Type: models.SupplierTypeFarmer, Origin: "普宁高埔",
		SettleType: models.SettleTypeCash, AssessmentStatus: models.SupplierAssessmentQualified,
		Contact: "陈伯", Phone: "13800000000", Address: "普宁高埔", Status: 1}
	if err := CreateSupplier(&s); err != nil {
		t.Fatalf("创建供应商失败: %v", err)
	}
	rec, err := CreateSupplierEvaluation(s.ID, SupplierEvaluationInput{
		Conclusion: models.SupplierAssessmentObserving, Remark: "连续两批杂质偏高",
	}, 9)
	if err != nil || rec.ID == 0 {
		t.Fatalf("新增评估失败: %v", err)
	}
	list, err := ListSupplierEvaluations(s.ID)
	if err != nil || len(list) != 1 || list[0].Conclusion != models.SupplierAssessmentObserving {
		t.Fatalf("评估记录不正确: %+v %v", list, err)
	}
	var got models.Supplier
	database.DB.First(&got, s.ID)
	if got.AssessmentStatus != models.SupplierAssessmentQualified {
		t.Fatalf("评估记录不应自动改写当前状态，实际 %s", got.AssessmentStatus)
	}
}
