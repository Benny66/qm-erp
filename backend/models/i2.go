package models

import "time"

// ==================== 池与在制品 ====================

const (
	PoolBatchStatusIn       = "在池"
	PoolBatchStatusAbnormal = "异常"
	PoolBatchStatusOut      = "已出池"

	PoolOpTurn   = "翻池"
	PoolOpSalt   = "补盐"
	PoolOpPatrol = "巡池"
	PoolOpClean  = "清洗消毒"

	PoolAbnormalOpen   = "待处置"
	PoolAbnormalClosed = "已关闭"

	PoolOutDestinationSun   = "曝晒区"
	PoolOutDestinationPack  = "直接包装"
	PoolOutDestinationOther = "其他"
)

// PoolBatch 在池批次。一个池可先后承接多个在池批次，一个鲜果批也可分进多个池。
type PoolBatch struct {
	BaseModel
	SerialNo      string     `gorm:"size:30;uniqueIndex;not null" json:"serial_no"`
	PoolID        uint       `gorm:"index;not null" json:"pool_id"`
	Status        string     `gorm:"size:10;index;not null" json:"status"`
	InputQty      float64    `gorm:"type:decimal(14,2);not null" json:"input_qty"`
	SaltQty       float64    `gorm:"type:decimal(14,2);not null" json:"salt_qty"`
	SaltRatio     float64    `gorm:"type:decimal(6,2);not null" json:"salt_ratio"`
	LimeQty       float64    `gorm:"type:decimal(14,2);default:0" json:"lime_qty"`
	AlumQty       float64    `gorm:"type:decimal(14,2);default:0" json:"alum_qty"`
	Pressed       bool       `json:"pressed"`
	StoneWeight   float64    `gorm:"type:decimal(14,2);default:0" json:"stone_weight"`
	InAt          time.Time  `gorm:"index;not null" json:"in_at"`
	ExpectedOutAt *time.Time `json:"expected_out_at"`
	RemainingQty  float64    `gorm:"type:decimal(14,2);not null" json:"remaining_qty"`
	OutQty        float64    `gorm:"type:decimal(14,2);default:0" json:"out_qty"`
	ReviewedBy    uint       `json:"reviewed_by"`
	ReviewedAt    *time.Time `json:"reviewed_at"`
	Remark        string     `gorm:"size:255" json:"remark"`
}

// PoolBatchSource 在池批次的鲜果来源与占比。
type PoolBatchSource struct {
	BaseModel
	PoolBatchID  uint    `gorm:"index;not null" json:"pool_batch_id"`
	FreshBatchID uint    `gorm:"index;not null" json:"fresh_batch_id"`
	FreshBatchNo string  `gorm:"size:30;not null" json:"fresh_batch_no"`
	Qty          float64 `gorm:"type:decimal(14,2);not null" json:"qty"`
	Ratio        float64 `gorm:"type:decimal(8,4);not null" json:"ratio"`
}

// PoolOperation 池内作业记录。
type PoolOperation struct {
	BaseModel
	PoolBatchID uint      `gorm:"index;not null" json:"pool_batch_id"`
	PoolID      uint      `gorm:"index;not null" json:"pool_id"`
	Type        string    `gorm:"size:20;index;not null" json:"type"`
	OperatedAt  time.Time `gorm:"index;not null" json:"operated_at"`
	OperatorID  uint      `json:"operator_id"`
	ReviewerID  uint      `json:"reviewer_id"`
	Params      string    `gorm:"type:text" json:"params"`
	SaltDegree  float64   `gorm:"type:decimal(8,2);default:0" json:"salt_degree"`
	PH          float64   `gorm:"type:decimal(6,2);default:0" json:"ph"`
	LiquidOK    *bool     `json:"liquid_ok"`
	Abnormal    bool      `gorm:"index" json:"abnormal"`
	Remark      string    `gorm:"size:255" json:"remark"`
}

// PoolAbnormal 池异常处理单。
type PoolAbnormal struct {
	BaseModel
	SerialNo     string     `gorm:"size:30;uniqueIndex;not null" json:"serial_no"`
	PoolBatchID  uint       `gorm:"index;not null" json:"pool_batch_id"`
	PoolID       uint       `gorm:"index;not null" json:"pool_id"`
	Type         string     `gorm:"size:30;index;not null" json:"type"`
	FoundAt      time.Time  `json:"found_at"`
	FoundBy      uint       `json:"found_by"`
	Description  string     `gorm:"type:text;not null" json:"description"`
	Disposal     string     `gorm:"size:30;not null" json:"disposal"`
	Result       string     `gorm:"type:text" json:"result"`
	Status       string     `gorm:"size:10;index;not null" json:"status"`
	QcApprovedBy uint       `json:"qc_approved_by"`
	QcApprovedAt *time.Time `json:"qc_approved_at"`
	Remark       string     `gorm:"size:255" json:"remark"`
}

// PoolOutbound 出池单。
type PoolOutbound struct {
	BaseModel
	SerialNo    string    `gorm:"size:30;uniqueIndex;not null" json:"serial_no"`
	PoolBatchID uint      `gorm:"index;not null" json:"pool_batch_id"`
	OutAt       time.Time `gorm:"index;not null" json:"out_at"`
	Qty         float64   `gorm:"type:decimal(14,2);not null" json:"qty"`
	SaltDegree  float64   `gorm:"type:decimal(8,2);default:0" json:"salt_degree"`
	FruitState  string    `gorm:"size:100" json:"fruit_state"`
	Destination string    `gorm:"size:30;not null" json:"destination"`
	OperatorID  uint      `json:"operator_id"`
	ReviewerID  uint      `json:"reviewer_id"`
	Remark      string    `gorm:"size:255" json:"remark"`
}

// ==================== 配方与生产 ====================

const (
	RecipeStatusDraft     = "草稿"
	RecipeStatusPending   = "待审核"
	RecipeStatusEffective = "已生效"
	RecipeStatusDisabled  = "已停用"

	SecrecyPublic   = "公开"
	SecrecyWorkshop = "车间"
	SecrecyQc       = "品控"
	SecrecyBoss     = "老板"

	WorkOrderDraft   = "草稿"
	WorkOrderIssued  = "已下达"
	WorkOrderIssuing = "领料中"
	WorkOrderWorking = "加工中"
	WorkOrderWaitQc  = "已完工待检"
	WorkOrderInStock = "已入库"
	WorkOrderClosed  = "已关闭"

	WorkOrderNormal = "正常"
	WorkOrderRework = "返工"
	WorkOrderTrial  = "试制"

	PriorityHigh   = "高"
	PriorityMedium = "中"
	PriorityLow    = "低"
)

// Recipe 配方头。版本化，引用既有工序模板。
type Recipe struct {
	BaseModel
	Code         string     `gorm:"size:30;uniqueIndex:uk_recipe_version;not null" json:"code"`
	Name         string     `gorm:"size:100;not null" json:"name"`
	ProductID    uint       `gorm:"index;not null" json:"product_id"`
	Version      int        `gorm:"uniqueIndex:uk_recipe_version;not null" json:"version"`
	Status       string     `gorm:"size:10;index;not null" json:"status"`
	StdBatchQty  float64    `gorm:"type:decimal(14,2);not null" json:"std_batch_qty"`
	StdYieldRate float64    `gorm:"type:decimal(6,2);not null" json:"std_yield_rate"`
	SecrecyLevel string     `gorm:"size:20;not null" json:"secrecy_level"`
	TemplateID   uint       `gorm:"index;not null" json:"template_id"`
	EffectiveAt  *time.Time `json:"effective_at"`
	CreatedBy    uint       `json:"created_by"`
	AuditedBy    uint       `json:"audited_by"`
	AuditedAt    *time.Time `json:"audited_at"`
	Remark       string     `gorm:"size:255" json:"remark"`
}

// RecipeItem 配方物料行。
type RecipeItem struct {
	BaseModel
	RecipeID    uint    `gorm:"index;not null" json:"recipe_id"`
	MaterialID  uint    `gorm:"index;not null" json:"material_id"`
	Qty         float64 `gorm:"type:decimal(14,2);not null" json:"qty"`
	Unit        string  `gorm:"size:20" json:"unit"`
	LossRate    float64 `gorm:"type:decimal(6,2);default:0" json:"loss_rate"`
	KeyMaterial bool    `json:"key_material"`
	StepID      uint    `json:"step_id"`
}

// ProductionOrder 生产工单。
type ProductionOrder struct {
	BaseModel
	SerialNo        string     `gorm:"size:30;uniqueIndex;not null" json:"serial_no"`
	ProductID       uint       `gorm:"index;not null" json:"product_id"`
	RecipeID        uint       `gorm:"index;not null" json:"recipe_id"`
	RecipeVersion   int        `json:"recipe_version"`
	TemplateID      uint       `json:"template_id"`
	PlanQty         float64    `gorm:"type:decimal(14,2);not null" json:"plan_qty"`
	PlanStart       *time.Time `json:"plan_start"`
	PlanEnd         *time.Time `json:"plan_end"`
	SalesOrderID    uint       `json:"sales_order_id"`
	OrderType       string     `gorm:"size:10;not null" json:"order_type"`
	Priority        string     `gorm:"size:10;not null" json:"priority"`
	Status          string     `gorm:"size:20;index;not null" json:"status"`
	ActualInput     float64    `gorm:"type:decimal(14,2);default:0" json:"actual_input"`
	ActualOutput    float64    `gorm:"type:decimal(14,2);default:0" json:"actual_output"`
	ActualYield     float64    `gorm:"type:decimal(6,2);default:0" json:"actual_yield"`
	DeviationReason string     `gorm:"size:255" json:"deviation_reason"`
	CreatedBy       uint       `json:"created_by"`
	AuditedBy       uint       `json:"audited_by"`
	AuditedAt       *time.Time `json:"audited_at"`
	Remark          string     `gorm:"size:255" json:"remark"`
}

// MaterialIssue 领料单头。
type MaterialIssue struct {
	BaseModel
	SerialNo    string    `gorm:"size:30;uniqueIndex;not null" json:"serial_no"`
	WorkOrderID uint      `gorm:"index;not null" json:"work_order_id"`
	WarehouseID uint      `gorm:"index;not null" json:"warehouse_id"`
	IssuedBy    uint      `json:"issued_by"`
	ReceivedBy  uint      `json:"received_by"`
	Status      string    `gorm:"size:10;index;not null" json:"status"`
	IssuedAt    time.Time `json:"issued_at"`
	Remark      string    `gorm:"size:255" json:"remark"`
}

// MaterialIssueItem 领料明细。
type MaterialIssueItem struct {
	BaseModel
	IssueID        uint    `gorm:"index;not null" json:"issue_id"`
	MaterialID     uint    `gorm:"index;not null" json:"material_id"`
	BatchID        uint    `gorm:"index;not null" json:"batch_id"`
	BatchNo        string  `gorm:"size:30;not null" json:"batch_no"`
	Qty            float64 `gorm:"type:decimal(14,2);not null" json:"qty"`
	Recommended    bool    `json:"recommended"`
	OverrideReason string  `gorm:"size:255" json:"override_reason"`
}

// WorkReport 工序报工。
type WorkReport struct {
	BaseModel
	SerialNo    string     `gorm:"size:30;uniqueIndex;not null" json:"serial_no"`
	WorkOrderID uint       `gorm:"index;not null" json:"work_order_id"`
	StepID      uint       `gorm:"index;not null" json:"step_id"`
	StepName    string     `gorm:"size:100" json:"step_name"`
	InputQty    float64    `gorm:"type:decimal(14,2);not null" json:"input_qty"`
	OutputQty   float64    `gorm:"type:decimal(14,2);not null" json:"output_qty"`
	LossQty     float64    `gorm:"type:decimal(14,2);not null" json:"loss_qty"`
	LossReason  string     `gorm:"size:50" json:"loss_reason"`
	Params      string     `gorm:"type:text" json:"params"`
	Equipment   string     `gorm:"size:100" json:"equipment"`
	Team        string     `gorm:"size:50" json:"team"`
	OperatorID  uint       `json:"operator_id"`
	StartedAt   *time.Time `json:"started_at"`
	EndedAt     *time.Time `json:"ended_at"`
	TriggerQc   bool       `json:"trigger_qc"`
	Remark      string     `gorm:"size:255" json:"remark"`
}

// ==================== 质检 ====================

const (
	QcTypeMaterial = "原料辅料"
	QcTypeProcess  = "过程检验"
	QcTypeFinished = "成品出厂"

	QcSchemeDraft     = "草稿"
	QcSchemePending   = "待审核"
	QcSchemeEffective = "已生效"
	QcSchemeDisabled  = "已失效"

	InspectionPending     = "待检"
	InspectionInProgress  = "检验中"
	InspectionQualified   = "合格"
	InspectionUnqualified = "不合格"
	InspectionConcession  = "让步接收"

	NonconformityPending  = "待审批"
	NonconformityApproved = "已批准"
	NonconformityClosed   = "已关闭"

	DisposalRework  = "返工"
	DisposalDegrade = "降级"
	DisposalScrap   = "报废销毁"
	DisposalReturn  = "退回供应商"
)

// QcItem 检验项目库。
type QcItem struct {
	BaseModel
	Code          string `gorm:"size:30;uniqueIndex;not null" json:"code"`
	Name          string `gorm:"size:100;not null" json:"name"`
	Category      string `gorm:"size:30;index;not null" json:"category"`
	Unit          string `gorm:"size:20" json:"unit"`
	StandardValue string `gorm:"size:100" json:"standard_value"`
	Method        string `gorm:"size:100" json:"method"`
	Basis         string `gorm:"size:150" json:"basis"`
	Status        int    `gorm:"default:1" json:"status"`
}

// QcScheme 检验方案（版本化）。
type QcScheme struct {
	BaseModel
	Code             string     `gorm:"size:30;uniqueIndex:uk_scheme_version;not null" json:"code"`
	Name             string     `gorm:"size:100;not null" json:"name"`
	MaterialCategory string     `gorm:"size:30" json:"material_category"`
	InspectionType   string     `gorm:"size:20;index;not null" json:"inspection_type"`
	Version          int        `gorm:"uniqueIndex:uk_scheme_version;not null" json:"version"`
	Status           string     `gorm:"size:10;index;not null" json:"status"`
	EffectiveAt      *time.Time `json:"effective_at"`
	CreatedBy        uint       `json:"created_by"`
	AuditedBy        uint       `json:"audited_by"`
	AuditedAt        *time.Time `json:"audited_at"`
	Remark           string     `gorm:"size:255" json:"remark"`
}

// QcSchemeItem 方案项目行。
type QcSchemeItem struct {
	BaseModel
	SchemeID  uint    `gorm:"index;not null" json:"scheme_id"`
	ItemID    uint    `gorm:"index;not null" json:"item_id"`
	ItemName  string  `gorm:"size:100" json:"item_name"`
	Required  bool    `json:"required"`
	Frequency string  `gorm:"size:50" json:"frequency"`
	RuleType  string  `gorm:"size:20;default:'range'" json:"rule_type"`
	MinValue  float64 `gorm:"type:decimal(14,4);default:0" json:"min_value"`
	MaxValue  float64 `gorm:"type:decimal(14,4);default:0" json:"max_value"`
	TextRule  string  `gorm:"size:100" json:"text_rule"`
}

// QcInspection 检验单。
type QcInspection struct {
	BaseModel
	SerialNo      string     `gorm:"size:30;uniqueIndex;not null" json:"serial_no"`
	Type          string     `gorm:"size:20;index;not null" json:"type"`
	SourceType    string     `gorm:"size:20" json:"source_type"`
	SourceID      uint       `json:"source_id"`
	SourceNo      string     `gorm:"size:30" json:"source_no"`
	BatchID       uint       `gorm:"index" json:"batch_id"`
	BatchNo       string     `gorm:"size:30" json:"batch_no"`
	SchemeID      uint       `gorm:"index" json:"scheme_id"`
	SchemeVersion int        `json:"scheme_version"`
	Status        string     `gorm:"size:10;index;not null" json:"status"`
	Conclusion    string     `gorm:"size:10" json:"conclusion"`
	InspectorID   uint       `json:"inspector_id"`
	AuditedBy     uint       `json:"audited_by"`
	AuditedAt     *time.Time `json:"audited_at"`
	ReportNo      string     `gorm:"size:30;index" json:"report_no"`
	Remark        string     `gorm:"size:255" json:"remark"`
}

// QcInspectionValue 检验项目实测值。
type QcInspectionValue struct {
	BaseModel
	InspectionID  uint   `gorm:"index;not null" json:"inspection_id"`
	ItemID        uint   `gorm:"index" json:"item_id"`
	ItemName      string `gorm:"size:100" json:"item_name"`
	Unit          string `gorm:"size:20" json:"unit"`
	MeasuredValue string `gorm:"size:100" json:"measured_value"`
	Conclusion    string `gorm:"size:10" json:"conclusion"`
	Remark        string `gorm:"size:255" json:"remark"`
}

// Nonconformity 不合格品处置单。
type Nonconformity struct {
	BaseModel
	SerialNo         string     `gorm:"size:30;uniqueIndex;not null" json:"serial_no"`
	BatchID          uint       `gorm:"index;not null" json:"batch_id"`
	BatchNo          string     `gorm:"size:30;not null" json:"batch_no"`
	Qty              float64    `gorm:"type:decimal(14,2);not null" json:"qty"`
	Reason           string     `gorm:"size:255;not null" json:"reason"`
	Disposal         string     `gorm:"size:30;not null" json:"disposal"`
	Status           string     `gorm:"size:10;index;not null" json:"status"`
	ApprovedBy       uint       `json:"approved_by"`
	ApprovedAt       *time.Time `json:"approved_at"`
	SecondApprovedBy uint       `json:"second_approved_by"`
	SecondApprovedAt *time.Time `json:"second_approved_at"`
	Result           string     `gorm:"type:text" json:"result"`
	Remark           string     `gorm:"size:255" json:"remark"`
}

// ==================== 入库单 ====================

const (
	InboundAuxiliary = "辅料包材"
	InboundBillet    = "梅坯"
	InboundDraft     = "草稿"
	InboundConfirmed = "已入库"
)

// InboundOrder 入库单头。
type InboundOrder struct {
	BaseModel
	SerialNo          string    `gorm:"size:30;uniqueIndex;not null" json:"serial_no"`
	Type              string    `gorm:"size:20;index;not null" json:"type"`
	SupplierID        uint      `gorm:"index" json:"supplier_id"`
	SupplierBatchNo   string    `gorm:"size:50" json:"supplier_batch_no"`
	WarehouseID       uint      `gorm:"index;not null" json:"warehouse_id"`
	LocationID        uint      `json:"location_id"`
	SourcePoolBatchID uint      `gorm:"index" json:"source_pool_batch_id"`
	SourceWorkOrderID uint      `gorm:"index" json:"source_work_order_id"`
	Status            string    `gorm:"size:10;index;not null" json:"status"`
	InAt              time.Time `json:"in_at"`
	CreatedBy         uint      `json:"created_by"`
	Remark            string    `gorm:"size:255" json:"remark"`
}

// InboundOrderItem 入库明细。
type InboundOrderItem struct {
	BaseModel
	InboundID       uint       `gorm:"index;not null" json:"inbound_id"`
	MaterialID      uint       `gorm:"index;not null" json:"material_id"`
	BatchID         uint       `json:"batch_id"`
	BatchNo         string     `gorm:"size:30" json:"batch_no"`
	Qty             float64    `gorm:"type:decimal(14,2);not null" json:"qty"`
	BagCount        int        `json:"bag_count"`
	Grade           string     `gorm:"size:10" json:"grade"`
	Moisture        float64    `gorm:"type:decimal(6,2);default:0" json:"moisture"`
	YieldRate       float64    `gorm:"type:decimal(6,2);default:0" json:"yield_rate"`
	SupplierBatchNo string     `gorm:"size:50" json:"supplier_batch_no"`
	ProductionDate  *time.Time `json:"production_date"`
	ExpiryDate      *time.Time `json:"expiry_date"`
}
