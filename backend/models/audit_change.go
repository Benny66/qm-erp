package models

// AuditChange 关键字段变更留痕。
//
// 只增不改：所有业务 service 在事务内显式调用 services.RecordChanges 写入，
// 不用 GORM 钩子（钩子拿不到操作人与单据号，且批量更新容易漏记）。
// 保存期限按 PRD 8.3 统一 ≥3 年，禁止物理删除。
type AuditChange struct {
	BaseModel
	Entity       string `gorm:"size:50;index:idx_audit_entity" json:"entity"`
	EntityID     uint   `gorm:"index:idx_audit_entity" json:"entity_id"`
	DocNo        string `gorm:"size:50;index" json:"doc_no"`
	Field        string `gorm:"size:50;not null" json:"field"`
	OldValue     string `gorm:"type:text" json:"old_value"`
	NewValue     string `gorm:"type:text" json:"new_value"`
	Reason       string `gorm:"size:255" json:"reason"`
	OperatorID   uint   `gorm:"index" json:"operator_id"`
	OperatorName string `gorm:"size:50" json:"operator_name"`
	IP           string `gorm:"size:64" json:"ip"`
}
