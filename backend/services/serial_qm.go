package services

// 青梅业务单据号登记（I-1）。
//
// 前缀与位宽来自 PRD 7.2：单据 2 位前缀 + 日期 + 4 位流水；批次 2 位前缀 + 日期 + 3 位流水。
// 表名与列名是 services.Next 查当日最大号的唯一依据，必须与模型字段一致。
func init() {
	RegisterSerialWidth(EntityPurchaseReceipt, "purchase_receipts", "serial_no", "SG", 4)
	RegisterSerialWidth(EntitySettlement, "settlements", "serial_no", "JS", 4)
	RegisterSerialWidth(EntityStockIn, "inventory_txns", "doc_no", "RK", 4)
	RegisterSerialWidth(EntityStocktake, "inventory_checks", "serial_no", "PD", 4)
	RegisterSerialWidth(EntityFreshBatch, "inventory_batches", "batch_no", "XG", 3)
	RegisterSerialWidth(EntityPoolBatch, "inventory_batches", "batch_no", "ZC", 3)
	RegisterSerialWidth(EntityPlumBatch, "inventory_batches", "batch_no", "MP", 3)
	RegisterSerialWidth(EntityFinishedBatch, "inventory_batches", "batch_no", "CP", 3)
	RegisterSerialWidth(EntityQCReport, "inspection_reports", "report_no", "QC", 4)
}
