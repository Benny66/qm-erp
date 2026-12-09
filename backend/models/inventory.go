package models

import "time"

// 检验状态与库存状态（PRD 8.1）。
const (
	QcStatusPending     = "待检"
	QcStatusQualified   = "合格"
	QcStatusUnqualified = "不合格"
	QcStatusConcession  = "让步接收"

	StockStatusNormal   = "正常"
	StockStatusFrozen   = "冻结"
	StockStatusPending  = "待处理"
	StockStatusScrapped = "已报废"
)

// 批次来源类型。
const (
	BatchSourcePurchase  = "收购入库"
	BatchSourceInitial   = "期初导入"
	BatchSourcePool      = "出池转梅坯"
	BatchSourceWorkOrder = "工单产出"
)

// InventoryBatch 统一批次台账（鲜果/梅坯/在制品/辅料/包材/成品/副产品）。
type InventoryBatch struct {
	BaseModel
	BatchNo          string     `gorm:"size:30;uniqueIndex;not null" json:"batch_no"`
	MaterialID       uint       `gorm:"index;not null" json:"material_id"`
	WarehouseID      uint       `gorm:"index;not null" json:"warehouse_id"`
	LocationID       uint       `gorm:"index" json:"location_id"`
	SupplierID       uint       `gorm:"index" json:"supplier_id"`
	SupplierBatchNo  string     `gorm:"size:50;index" json:"supplier_batch_no"`
	Qty              float64    `gorm:"type:decimal(14,2);not null" json:"qty"`
	AllocatedQty     float64    `gorm:"type:decimal(14,2);default:0" json:"allocated_qty"`
	AvailableQty     float64    `gorm:"type:decimal(14,2);default:0" json:"available_qty"`
	ProductionDate   *time.Time `json:"production_date"`
	ExpiryDate       *time.Time `gorm:"index" json:"expiry_date"`
	EarliestShipDate *time.Time `json:"earliest_ship_date"`
	QcStatus         string     `gorm:"size:10;index;not null" json:"qc_status"`
	StockStatus      string     `gorm:"size:10;index;not null" json:"stock_status"`
	SourceType       string     `gorm:"size:20" json:"source_type"`
	SourceID         uint       `json:"source_id"`
	SourceNo         string     `gorm:"size:30;index" json:"source_no"`
	IsHistory        bool       `gorm:"index" json:"is_history"`
	InDate           time.Time  `gorm:"index;not null" json:"in_date"`
	Grade            string     `gorm:"size:10" json:"grade"`
	Remark           string     `gorm:"size:255" json:"remark"`
}

// InventoryTxn 库存流水（只增不改）。
type InventoryTxn struct {
	BaseModel
	BatchID     uint      `gorm:"index;not null" json:"batch_id"`
	DocNo       string    `gorm:"size:30;index" json:"doc_no"`
	TxnType     string    `gorm:"size:20;not null" json:"txn_type"`
	Qty         float64   `gorm:"type:decimal(14,2);not null" json:"qty"`
	BeforeQty   float64   `gorm:"type:decimal(14,2);not null" json:"before_qty"`
	AfterQty    float64   `gorm:"type:decimal(14,2);not null" json:"after_qty"`
	WarehouseID uint      `gorm:"index" json:"warehouse_id"`
	SourceType  string    `gorm:"size:20" json:"source_type"`
	SourceNo    string    `gorm:"size:30" json:"source_no"`
	OperatorID  uint      `json:"operator_id"`
	OccurredAt  time.Time `gorm:"index" json:"occurred_at"`
	Remark      string    `gorm:"size:255" json:"remark"`
}

// BatchRelation 批次关系（追溯底层）。
type BatchRelation struct {
	BaseModel
	ParentBatchNo string  `gorm:"size:30;index;not null" json:"parent_batch_no"`
	ChildBatchNo  string  `gorm:"size:30;index;not null" json:"child_batch_no"`
	RelationType  string  `gorm:"size:30;not null" json:"relation_type"`
	Ratio         float64 `gorm:"type:decimal(8,4);default:0" json:"ratio"`
	SourceDocNo   string  `gorm:"size:30;index" json:"source_doc_no"`
}

// InventoryCheck 盘点单。
type InventoryCheck struct {
	BaseModel
	SerialNo    string     `gorm:"size:30;uniqueIndex;not null" json:"serial_no"`
	WarehouseID uint       `gorm:"index;not null" json:"warehouse_id"`
	Status      string     `gorm:"size:10;index;not null" json:"status"`
	CreatedBy   uint       `json:"created_by"`
	AuditedBy   uint       `json:"audited_by"`
	AuditedAt   *time.Time `json:"audited_at"`
	Remark      string     `gorm:"size:255" json:"remark"`
}

// InventoryCheckItem 盘点明细。
type InventoryCheckItem struct {
	BaseModel
	CheckID    uint    `gorm:"index;not null" json:"check_id"`
	BatchID    uint    `gorm:"index;not null" json:"batch_id"`
	BatchNo    string  `gorm:"size:30" json:"batch_no"`
	BookQty    float64 `gorm:"type:decimal(14,2);not null" json:"book_qty"`
	ActualQty  float64 `gorm:"type:decimal(14,2);not null" json:"actual_qty"`
	DiffQty    float64 `gorm:"type:decimal(14,2);not null" json:"diff_qty"`
	DiffReason string  `gorm:"size:255" json:"diff_reason"`
}
