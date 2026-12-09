package models

import "time"

// ==================== 物料主数据 ====================

// 物料大类。取值直接作为界面与 Excel 的枚举文本，避免中英映射多一层出错点。
const (
	MaterialCategoryFresh      = "鲜果"
	MaterialCategoryPlumBillet = "梅坯"
	MaterialCategoryWIP        = "在制品"
	MaterialCategoryFinished   = "成品"
	MaterialCategoryAuxiliary  = "辅料"
	MaterialCategoryAdditive   = "食品添加剂"
	MaterialCategoryPackaging  = "包材"
	MaterialCategoryByproduct  = "副产品"
	MaterialCategoryOther      = "其他"
)

// Material 物料主数据。
type Material struct {
	BaseModel
	Code             string  `gorm:"size:20;uniqueIndex;not null" json:"code"`
	Name             string  `gorm:"size:100;not null" json:"name"`
	Category         string  `gorm:"size:20;index;not null" json:"category"`
	SubCode          string  `gorm:"size:2" json:"sub_code"` // 物料编码子类段，默认 00
	SubCategory      string  `gorm:"size:50" json:"sub_category"`
	Variety          string  `gorm:"size:50;index" json:"variety"`
	Brand            string  `gorm:"size:100" json:"brand"`
	Spec             string  `gorm:"size:100" json:"spec"`
	BaseUnit         string  `gorm:"size:20;not null" json:"base_unit"`
	AuxUnit          string  `gorm:"size:20" json:"aux_unit"`
	AuxRatio         float64 `gorm:"type:decimal(14,4);default:0" json:"aux_ratio"`
	ShelfLifeDays    int     `json:"shelf_life_days"`
	AgingDays        int     `json:"aging_days"`
	StorageCondition string  `gorm:"size:30" json:"storage_condition"`
	BatchManaged     bool    `gorm:"default:true" json:"batch_managed"`
	ExpiryManaged    bool    `gorm:"default:true" json:"expiry_managed"`
	ExecStandard     string  `gorm:"size:100" json:"exec_standard"`
	SCCategory       string  `gorm:"size:50" json:"sc_category"`
	GeoAuth          string  `gorm:"size:100" json:"geo_indication_auth"`
	Status           int     `gorm:"default:1;index" json:"status"`
	Remark           string  `gorm:"size:255" json:"remark"`
}

// ==================== 供应商 / 客户 ====================

// 供应商类型与评估状态。
const (
	SupplierTypeFarmer  = "农户"
	SupplierTypeCoop    = "合作社"
	SupplierTypeBroker  = "中间商"
	SupplierTypeCompany = "企业供应商"

	SupplierAssessmentQualified = "合格"
	SupplierAssessmentObserving = "观察"
	SupplierAssessmentSuspended = "暂停"
	SupplierAssessmentBlacklist = "黑名单"

	SettleTypeCash = "现款"
	SettleTypeCoop = "合作社代结"
)

// Supplier 供应商 / 农户。
type Supplier struct {
	BaseModel
	Code             string `gorm:"size:20;uniqueIndex;not null" json:"code"`
	Name             string `gorm:"size:100;not null" json:"name"`
	Type             string `gorm:"size:20;not null" json:"type"`
	CreditCode       string `gorm:"size:30" json:"credit_code"`
	IDCard           string `gorm:"size:30" json:"id_card"`
	Contact          string `gorm:"size:50" json:"contact"`
	Phone            string `gorm:"size:30" json:"phone"`
	Address          string `gorm:"size:255" json:"address"`
	Origin           string `gorm:"size:100" json:"origin"`
	Varieties        string `gorm:"size:200" json:"varieties"`
	SettleType       string `gorm:"size:20;not null" json:"settle_type"`
	SettleDays       int    `json:"settle_days"`
	BankAccount      string `gorm:"size:100" json:"bank_account"`
	AssessmentStatus string `gorm:"size:20;index;not null" json:"assessment_status"`
	Status           int    `gorm:"default:1;index" json:"status"`
	Remark           string `gorm:"size:255" json:"remark"`
}

// Customer 客户。
type Customer struct {
	BaseModel
	Code               string `gorm:"size:20;uniqueIndex;not null" json:"code"`
	Name               string `gorm:"size:100;not null" json:"name"`
	Type               string `gorm:"size:20;not null" json:"type"` // 内销经销商/商超/电商/出口贸易商/直营
	Contact            string `gorm:"size:50" json:"contact"`
	Phone              string `gorm:"size:30" json:"phone"`
	Address            string `gorm:"size:255" json:"address"`
	TradeTerm          string `gorm:"size:30" json:"trade_term"`
	DestinationCountry string `gorm:"size:50" json:"destination_country"`
	Currency           string `gorm:"size:10;not null" json:"currency"`
	Status             int    `gorm:"default:1;index" json:"status"`
	Remark             string `gorm:"size:255" json:"remark"`
}

// ==================== 仓库 / 库位 / 池罐 ====================

// 仓库类型（须与 SC 要求的实际场所对应）。
const (
	WarehouseTypeRaw        = "原料库"
	WarehouseTypeAuxiliary  = "辅料包材库"
	WarehouseTypePlumBillet = "梅坯库"
	WarehouseTypeFinished   = "成品库"
	WarehouseTypeInspect    = "待检区"
	WarehouseTypeReject     = "不合格品隔离区"
	WarehouseTypeSunDry     = "晒场"
)

// 池状态。
const (
	PoolStatusIdle     = "空闲"
	PoolStatusOccupied = "已占用"
	PoolStatusAbnormal = "异常"
	PoolStatusToClean  = "待清洗"
	PoolStatusCleaning = "清洗中"
	PoolStatusRepair   = "维修"
	PoolStatusDisabled = "停用"
)

// Warehouse 仓库。
type Warehouse struct {
	BaseModel
	Code            string `gorm:"size:20;uniqueIndex;not null" json:"code"`
	Name            string `gorm:"size:100;not null" json:"name"`
	Type            string `gorm:"size:20;not null" json:"type"`
	Address         string `gorm:"size:255" json:"address"`
	LocationManaged bool   `gorm:"default:false" json:"location_managed"`
	Status          int    `gorm:"default:1;index" json:"status"`
	Remark          string `gorm:"size:255" json:"remark"`
}

// WarehouseLocation 库区 / 货位（两级：仓库下直接挂库位）。
type WarehouseLocation struct {
	BaseModel
	WarehouseID uint   `gorm:"uniqueIndex:uk_location_code;not null" json:"warehouse_id"`
	Code        string `gorm:"size:30;uniqueIndex:uk_location_code;not null" json:"code"`
	Name        string `gorm:"size:100" json:"name"`
	Status      int    `gorm:"default:1" json:"status"`
}

// Pool 池 / 罐台账。
type Pool struct {
	BaseModel
	Code             string     `gorm:"size:20;uniqueIndex;not null" json:"code"`
	Zone             string     `gorm:"size:1;index" json:"zone"`    // 池区字母，池号 P-<区><库位>-<序号>
	LocationCode     string     `gorm:"size:2" json:"location_code"` // 区内库位编号 2 位
	ContainerType    string     `gorm:"size:20;not null" json:"container_type"`
	Workshop         string     `gorm:"size:50;not null" json:"workshop"`
	CapacityKg       float64    `gorm:"type:decimal(14,2);not null" json:"capacity_kg"`
	CurrentQtyKg     float64    `gorm:"type:decimal(14,2);default:0" json:"current_qty_kg"`
	Status           string     `gorm:"size:20;not null" json:"status"`
	CurrentPoolBatch string     `gorm:"size:30" json:"current_pool_batch"`
	LastCleanDate    *time.Time `json:"last_clean_date"`
	EnabledDate      *time.Time `json:"enabled_date"`
	Remark           string     `gorm:"size:255" json:"remark"`
}

// ==================== 收购价格表 ====================

// 价格表状态与等级。
const (
	PriceStatusDraft     = "草稿"
	PriceStatusPending   = "待审核"
	PriceStatusEffective = "已生效"
	PriceStatusVoid      = "已失效"

	GradeSpecial = "特级"
	GradeFirst   = "一级"
	GradeSecond  = "二级"
	GradeBulk    = "统果"
)

// PurchasePrice 收购价格表（头）。
type PurchasePrice struct {
	BaseModel
	Code          string     `gorm:"size:20;uniqueIndex;not null" json:"code"`
	EffectiveDate time.Time  `gorm:"index;not null" json:"effective_date"`
	Status        string     `gorm:"size:10;index;not null" json:"status"`
	Remark        string     `gorm:"size:255" json:"remark"`
	CreatedBy     uint       `json:"created_by"`
	AuditedBy     uint       `json:"audited_by"`
	AuditedAt     *time.Time `json:"audited_at"`
}

// PurchasePriceItem 价格表明细。
type PurchasePriceItem struct {
	BaseModel
	PriceID            uint    `gorm:"index;not null" json:"price_id"`
	Variety            string  `gorm:"size:50;not null" json:"variety"`
	Grade              string  `gorm:"size:10;not null" json:"grade"`
	UnitPrice          float64 `gorm:"type:decimal(12,2);not null" json:"unit_price"`
	DeviationThreshold float64 `gorm:"type:decimal(6,2);default:10" json:"deviation_threshold"`
}

// ==================== 工序模板 ====================

// 工序模板状态与产线。
const (
	ProcessStatusDraft     = "草稿"
	ProcessStatusEffective = "已生效"
	ProcessStatusDisabled  = "已停用"

	LinePlumBillet = "盐渍梅坯线"
	LinePreserved  = "凉果蜜饯线"
	LineWine       = "果酒线"
)

// ProcessTemplate 工序模板（版本化）。
type ProcessTemplate struct {
	BaseModel
	Code    string `gorm:"size:30;uniqueIndex:uk_template_version;not null" json:"code"`
	Name    string `gorm:"size:100;not null" json:"name"`
	Line    string `gorm:"size:30;not null" json:"line"`
	Version int    `gorm:"uniqueIndex:uk_template_version;not null" json:"version"`
	Status  string `gorm:"size:10;index;not null" json:"status"`
	Builtin bool   `gorm:"index" json:"builtin"`
	Remark  string `gorm:"size:255" json:"remark"`
}

// ProcessStep 工序行。
type ProcessStep struct {
	BaseModel
	TemplateID uint    `gorm:"index;not null" json:"template_id"`
	Seq        int     `gorm:"not null" json:"seq"`
	Name       string  `gorm:"size:100;not null" json:"name"`
	KeyStep    bool    `json:"key_step"`
	TriggerQC  bool    `json:"trigger_qc"`
	StdHours   float64 `gorm:"type:decimal(8,2);default:0" json:"std_hours"`
}

// ProcessParam 工序参数行。
type ProcessParam struct {
	BaseModel
	TemplateID             uint    `gorm:"index;not null" json:"template_id"`
	StepID                 uint    `gorm:"index" json:"step_id"`
	Name                   string  `gorm:"size:100;not null" json:"name"`
	Unit                   string  `gorm:"size:20" json:"unit"`
	MinValue               float64 `gorm:"type:decimal(14,4);default:0" json:"min_value"`
	MaxValue               float64 `gorm:"type:decimal(14,4);default:0" json:"max_value"`
	Required               bool    `json:"required"`
	OverLimitNeedsApproval bool    `json:"over_limit_needs_approval"`
}

// ==================== 历史批次映射 ====================

// BatchMapping 历史批次映射（旧号 → 新号），只用于查询与期初库存。
type BatchMapping struct {
	BaseModel
	OldBatchNo     string     `gorm:"size:50;uniqueIndex:uk_batch_mapping;not null" json:"old_batch_no"`
	NewBatchNo     string     `gorm:"size:50;not null" json:"new_batch_no"`
	MaterialID     uint       `gorm:"uniqueIndex:uk_batch_mapping;not null" json:"material_id"`
	Qty            float64    `gorm:"type:decimal(14,2);default:0" json:"qty"`
	ProductionDate *time.Time `json:"production_date"`
	ExpiryDate     *time.Time `json:"expiry_date"`
	Source         string     `gorm:"size:20;not null" json:"source"`
	ImportedBy     uint       `json:"imported_by"`
}
