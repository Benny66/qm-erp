package models

import "time"

// SupplierEvaluation 供应商评估记录（只增不改，历史留痕）。
//
// 评估结论沿用供应商的评估状态枚举（合格/观察/暂停/黑名单），但不自动改写
// Supplier.AssessmentStatus：当前状态由管理员显式维护，避免一条历史记录
// 意外改变开单资格。
type SupplierEvaluation struct {
	BaseModel
	SupplierID  uint      `gorm:"index;not null" json:"supplier_id"`
	EvaluatedAt time.Time `gorm:"index;not null" json:"evaluated_at"`
	EvaluatorID uint      `json:"evaluator_id"`
	Conclusion  string    `gorm:"size:20;not null" json:"conclusion"`
	Remark      string    `gorm:"size:255" json:"remark"`
	CreatedBy   uint      `json:"created_by"`
}
