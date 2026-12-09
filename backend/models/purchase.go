package models

import "time"

// 收购单状态（PRD 8.1）。
const (
	ReceiptStatusDraft     = "草稿"
	ReceiptStatusWeighed   = "已过磅"
	ReceiptStatusPendingQC = "待检"
	ReceiptStatusInStock   = "已入库"
	ReceiptStatusRejected  = "已拒收"
	ReceiptStatusSettled   = "已结算"
	ReceiptStatusVoid      = "已作废"
)

// 验收结论。
const (
	ConclusionPending   = "待检"
	ConclusionQualified = "合格"
	ConclusionDowngrade = "降级"
	ConclusionRejected  = "拒收"
)

// 结算状态。
const (
	SettleStatusUnpaid  = "未结算"
	SettleStatusPartial = "部分结算"
	SettleStatusPaid    = "已结算"
)

// 付款状态。
const (
	PayStatusUnpaid  = "未付"
	PayStatusPartial = "部分付"
	PayStatusPaid    = "已付"
)

// 结算审核状态（与付款状态分离，PRD M2.3 制单/审核/付款分离）。
const (
	SettlementAuditPending  = "待审核"
	SettlementAuditApproved = "已审核"
)

// PurchaseReceipt 鲜果收购单（一单一品种一等级，现场 30 秒开单）。
type PurchaseReceipt struct {
	BaseModel
	SerialNo    string    `gorm:"size:30;uniqueIndex;not null" json:"serial_no"`
	ClientUUID  string    `gorm:"size:64;uniqueIndex" json:"client_uuid"`
	PurchasedAt time.Time `gorm:"index;not null" json:"purchased_at"`
	Point       string    `gorm:"size:50" json:"point"`
	SupplierID  uint      `gorm:"index;not null" json:"supplier_id"`
	MaterialID  uint      `gorm:"index;not null" json:"material_id"`
	Variety     string    `gorm:"size:50" json:"variety"`
	Origin      string    `gorm:"size:100" json:"origin"`
	HarvestDate time.Time `json:"harvest_date"`
	Grade       string    `gorm:"size:10;not null" json:"grade"`

	GrossWeight    float64 `gorm:"type:decimal(14,2);not null" json:"gross_weight"`
	TareWeight     float64 `gorm:"type:decimal(14,2);default:0" json:"tare_weight"`
	ImpurityWeight float64 `gorm:"type:decimal(14,2);default:0" json:"impurity_weight"`
	ImpurityReason string  `gorm:"size:100" json:"impurity_reason"`
	NetWeight      float64 `gorm:"type:decimal(14,2);not null" json:"net_weight"`

	UnitPrice            float64 `gorm:"type:decimal(12,2);not null" json:"unit_price"`
	Amount               float64 `gorm:"type:decimal(14,2);not null" json:"amount"`
	PriceSource          string  `gorm:"size:20" json:"price_source"`
	DeviationRatio       float64 `gorm:"type:decimal(8,4);default:0" json:"deviation_ratio"`
	PriceReason          string  `gorm:"size:255" json:"price_reason"`
	PricePendingApproval bool    `json:"price_pending_approval"`

	// 大额收购审核：净重超过配置阈值时置待审，验收前必须由主管放行（PRD BR-M2-05）。
	LargeWeightPending    bool       `json:"large_weight_pending"`
	LargeWeightApprovedBy uint       `json:"large_weight_approved_by"`
	LargeWeightApprovedAt *time.Time `json:"large_weight_approved_at"`

	RotRate    float64 `gorm:"type:decimal(6,2);default:0" json:"rot_rate"`
	MoldRate   float64 `gorm:"type:decimal(6,2);default:0" json:"mold_rate"`
	InsectRate float64 `gorm:"type:decimal(6,2);default:0" json:"insect_rate"`

	Conclusion   string     `gorm:"size:10;index;not null" json:"conclusion"`
	InspectorID  uint       `json:"inspector_id"`
	InspectedAt  *time.Time `json:"inspected_at"`
	RejectReason string     `gorm:"size:255" json:"reject_reason"`
	Disposal     string     `gorm:"size:50" json:"disposal"`
	BatchNo      string     `gorm:"size:30;index" json:"batch_no"`

	SettleType   string `gorm:"size:20;not null" json:"settle_type"`
	SettleStatus string `gorm:"size:10;index;not null" json:"settle_status"`
	Status       string `gorm:"size:10;index;not null" json:"status"`

	CreatedBy  uint       `json:"created_by"`
	AuditedBy  uint       `json:"audited_by"`
	AuditedAt  *time.Time `json:"audited_at"`
	VoidReason string     `gorm:"size:255" json:"void_reason"`
	Remark     string     `gorm:"size:255" json:"remark"`
}

// Settlement 收购结算单。
type Settlement struct {
	BaseModel
	SerialNo     string     `gorm:"size:30;uniqueIndex;not null" json:"serial_no"`
	PeriodStart  *time.Time `json:"period_start"`
	PeriodEnd    *time.Time `json:"period_end"`
	SupplierID   uint       `gorm:"index;not null" json:"supplier_id"`
	TotalAmount  float64    `gorm:"type:decimal(14,2);not null" json:"total_amount"`
	PaidAmount   float64    `gorm:"type:decimal(14,2);default:0" json:"paid_amount"`
	UnpaidAmount float64    `gorm:"type:decimal(14,2);default:0" json:"unpaid_amount"`
	PayMethod    string     `gorm:"size:20" json:"pay_method"`
	VoucherNo    string     `gorm:"size:50" json:"voucher_no"`
	AuditStatus  string     `gorm:"size:10;index;not null;default:'待审核'" json:"audit_status"`
	Status       string     `gorm:"size:10;index;not null" json:"status"`
	CreatedBy    uint       `json:"created_by"`
	AuditedBy    uint       `json:"audited_by"`
	AuditedAt    *time.Time `json:"audited_at"`
	Remark       string     `gorm:"size:255" json:"remark"`
}

// SettlementItem 结算单明细（一张收购单只能结算一次）。
type SettlementItem struct {
	BaseModel
	SettlementID uint    `gorm:"index;not null" json:"settlement_id"`
	ReceiptID    uint    `gorm:"uniqueIndex;not null" json:"receipt_id"`
	ReceiptNo    string  `gorm:"size:30" json:"receipt_no"`
	Amount       float64 `gorm:"type:decimal(14,2);not null" json:"amount"`
}
