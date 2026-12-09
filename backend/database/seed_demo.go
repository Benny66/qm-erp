package database

import (
	"log"
	"time"

	"qm-erp/config"
	"qm-erp/models"
)

// seedDemoMasterData 开发环境演示主数据：让开箱即用的收购链路有东西可点。
//
// 只在 server.mode=debug 时执行；每类数据按唯一编码判重，重复启动幂等。
// 生产环境不写：这些是「演示用」的假供应商与价格，混进真实账套会污染取价。
func seedDemoMasterData() {
	if config.GlobalConfig.Server.Mode != "debug" {
		return
	}

	materials := []models.Material{
		{Code: "FG000001", Name: "青梅鲜果", Category: models.MaterialCategoryFresh, SubCode: "01", SubCategory: "鲜果", Variety: "青竹梅", BaseUnit: "kg", Status: 1},
		{Code: "FG000002", Name: "青梅鲜果(白粉梅)", Category: models.MaterialCategoryFresh, SubCode: "01", SubCategory: "鲜果", Variety: "白粉梅", BaseUnit: "kg", Status: 1},
		{Code: "MP000001", Name: "盐渍梅坯", Category: models.MaterialCategoryPlumBillet, SubCode: "01", SubCategory: "梅坯", Variety: "青竹梅", BaseUnit: "kg", ShelfLifeDays: 540, Status: 1},
		{Code: "CP000001", Name: "蜜饯青梅 108g", Category: models.MaterialCategoryFinished, SubCode: "01", SubCategory: "蜜饯", Spec: "108g/袋", BaseUnit: "袋", ShelfLifeDays: 365, ExecStandard: "GB 14884", SCCategory: "1701", Status: 1},
		{Code: "AU000001", Name: "食用盐", Category: models.MaterialCategoryAuxiliary, SubCode: "01", SubCategory: "辅料", BaseUnit: "kg", Status: 1},
		{Code: "PK000001", Name: "自立袋", Category: models.MaterialCategoryPackaging, SubCode: "01", SubCategory: "包材", Spec: "108g", BaseUnit: "个", Status: 1},
		{Code: "BP000001", Name: "梅核", Category: models.MaterialCategoryByproduct, SubCode: "01", SubCategory: "副产品", BaseUnit: "kg", Status: 1},
	}
	for i := range materials {
		m := materials[i]
		var count int64
		DB.Model(&models.Material{}).Where("code = ?", m.Code).Count(&count)
		if count == 0 {
			if err := DB.Create(&m).Error; err != nil {
				log.Printf("演示物料 %s 写入失败: %v", m.Code, err)
			}
		}
	}

	warehouses := []models.Warehouse{
		{Code: "WH01", Name: "原料库", Type: models.WarehouseTypeRaw, Status: 1},
		{Code: "WH02", Name: "腌制车间", Type: models.WarehouseTypeRaw, Status: 1},
		{Code: "WH03", Name: "成品库", Type: models.WarehouseTypeFinished, Status: 1},
	}
	for i := range warehouses {
		w := warehouses[i]
		var count int64
		DB.Model(&models.Warehouse{}).Where("code = ?", w.Code).Count(&count)
		if count == 0 {
			if err := DB.Create(&w).Error; err != nil {
				log.Printf("演示仓库 %s 写入失败: %v", w.Code, err)
			}
		}
	}

	var raw models.Warehouse
	if err := DB.Where("code = ?", "WH01").First(&raw).Error; err == nil {
		locations := []models.WarehouseLocation{
			{WarehouseID: raw.ID, Code: "A01", Name: "A01 货位", Status: 1},
			{WarehouseID: raw.ID, Code: "A02", Name: "A02 货位", Status: 1},
		}
		for i := range locations {
			l := locations[i]
			var count int64
			DB.Model(&models.WarehouseLocation{}).Where("warehouse_id = ? AND code = ?", l.WarehouseID, l.Code).Count(&count)
			if count == 0 {
				_ = DB.Create(&l).Error
			}
		}
	}

	// 9 个腌制池：3 排 × 3 位，容量 8 吨
	for row := 0; row < 3; row++ {
		for col := 1; col <= 3; col++ {
			code := "P-" + string(rune('A'+row)) + "0" + string(rune('0'+col)) + "-001"
			var count int64
			DB.Model(&models.Pool{}).Where("code = ?", code).Count(&count)
			if count > 0 {
				continue
			}
			pool := models.Pool{
				Code: code, Zone: string(rune('A' + row)), LocationCode: "0" + string(rune('0'+col)),
				ContainerType: "水泥池", Workshop: "腌制车间",
				CapacityKg: 8000, Status: models.PoolStatusIdle,
			}
			if err := DB.Create(&pool).Error; err != nil {
				log.Printf("演示池罐 %s 写入失败: %v", code, err)
			}
		}
	}

	suppliers := []models.Supplier{
		{Code: "SUP0001", Name: "陈伯(高埔)", Type: models.SupplierTypeFarmer, Origin: "普宁高埔", Contact: "陈伯", Phone: "13800000001", SettleType: models.SettleTypeCash, AssessmentStatus: models.SupplierAssessmentQualified, Status: 1},
		{Code: "SUP0002", Name: "云落青梅合作社", Type: models.SupplierTypeCoop, Origin: "普宁云落", Contact: "郑社长", Phone: "13800000002", SettleType: models.SettleTypeCoop, AssessmentStatus: models.SupplierAssessmentQualified, Status: 1},
	}
	for i := range suppliers {
		s := suppliers[i]
		var count int64
		DB.Model(&models.Supplier{}).Where("code = ?", s.Code).Count(&count)
		if count == 0 {
			if err := DB.Create(&s).Error; err != nil {
				log.Printf("演示供应商 %s 写入失败: %v", s.Code, err)
			}
		}
	}

	// 当日生效价格：青竹梅/白粉梅 一级 5.2 元，统果 4.6 元
	var priceCount int64
	DB.Model(&models.PurchasePrice{}).Count(&priceCount)
	if priceCount == 0 {
		// 必须按本地日零点截断：Truncate(24h) 截的是 UTC 零点，在东八区会变成 08:00，
		// 导致「生效日 <= 今天 00:00」的取价判断当天取不到价。
		now := time.Now()
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
		head := models.PurchasePrice{
			Code:          "PR" + time.Now().Format("20060102") + "0001",
			EffectiveDate: today, Status: models.PriceStatusEffective, CreatedBy: 1,
		}
		if err := DB.Create(&head).Error; err != nil {
			log.Printf("演示价格表写入失败: %v", err)
			return
		}
		items := []models.PurchasePriceItem{
			{PriceID: head.ID, Variety: "青竹梅", Grade: models.GradeFirst, UnitPrice: 5.2, DeviationThreshold: 10},
			{PriceID: head.ID, Variety: "青竹梅", Grade: models.GradeBulk, UnitPrice: 4.6, DeviationThreshold: 10},
			{PriceID: head.ID, Variety: "白粉梅", Grade: models.GradeFirst, UnitPrice: 5.2, DeviationThreshold: 10},
		}
		for i := range items {
			if err := DB.Create(&items[i]).Error; err != nil {
				log.Printf("演示价格明细写入失败: %v", err)
			}
		}
	}
}
