package services

import (
	"encoding/json"
	"fmt"
	"strings"

	"qm-erp/database"
	"qm-erp/models"

	"gorm.io/gorm"
)

// FieldChange 一次字段变更。Old/New 由调用方转成字符串，service 统一落库。
type FieldChange struct {
	Field  string
	Old    any
	New    any
	Reason string
}

// ChangeOperator 变更人信息（从 controller 透传，service 不碰 gin.Context）。
type ChangeOperator struct {
	ID   uint
	Name string
	IP   string
}

// RecordChanges 在事务内写入字段变更记录。相等值自动跳过，nil 与空串视为同一空值。
//
// 不用 GORM 钩子：钩子拿不到操作人、IP 与单据号，批量更新时还会整批漏记。
func RecordChanges(tx *gorm.DB, entity string, entityID uint, docNo string, changes []FieldChange, op ChangeOperator) error {
	if tx == nil {
		return fmt.Errorf("RecordChanges 必须在事务内调用")
	}
	rows := make([]models.AuditChange, 0, len(changes))
	for _, ch := range changes {
		if ch.Field == "" {
			continue
		}
		oldStr := stringifyValue(ch.Old)
		newStr := stringifyValue(ch.New)
		if oldStr == newStr {
			continue
		}
		rows = append(rows, models.AuditChange{
			Entity:       entity,
			EntityID:     entityID,
			DocNo:        docNo,
			Field:        ch.Field,
			OldValue:     oldStr,
			NewValue:     newStr,
			Reason:       ch.Reason,
			OperatorID:   op.ID,
			OperatorName: op.Name,
			IP:           op.IP,
		})
	}
	if len(rows) == 0 {
		return nil
	}
	return tx.Create(&rows).Error
}

func stringifyValue(v any) string {
	switch val := v.(type) {
	case nil:
		return ""
	case string:
		return val
	case []byte:
		return string(val)
	case float64:
		return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.4f", val), "0"), ".")
	default:
		b, err := json.Marshal(val)
		if err != nil {
			return fmt.Sprintf("%v", val)
		}
		return string(b)
	}
}

// AuditChangeQuery 审计查询条件。
type AuditChangeQuery struct {
	Entity   string
	DocNo    string
	Field    string
	Operator string
	Start    string
	End      string
	Page     int
	Size     int
}

// ListAuditChanges 分页查询字段变更记录。
func ListAuditChanges(q AuditChangeQuery) ([]models.AuditChange, int64, error) {
	query := database.DB.Model(&models.AuditChange{})
	query = FilterEq(query, "entity", q.Entity)
	query = FilterEq(query, "doc_no", q.DocNo)
	query = FilterEq(query, "field", q.Field)
	query = FilterLike(query, []string{"operator_name", "doc_no"}, q.Operator)
	if q.Start != "" {
		query = query.Where("created_at >= ?", q.Start)
	}
	if q.End != "" {
		query = query.Where("created_at < ?", q.End)
	}
	query = query.Order("id DESC")
	return Paginate[models.AuditChange](query, q.Page, q.Size)
}

// RecordAudit 独立事务外也能写的审计入口：用于服务已自行提交、控制器再补记单据动作。
// 同一单据的多次动作各自成行；失败只返回错误，不阻断业务（由调用方决定是否忽略）。
func RecordAudit(entity string, entityID uint, docNo, action string, op ChangeOperator) error {
	if entityID == 0 {
		return fmt.Errorf("RecordAudit: entityID 不能为空")
	}
	return RecordChanges(database.DB, entity, entityID, docNo,
		[]FieldChange{{Field: "operation", Old: nil, New: action}}, op)
}

// RecordAuditTx 事务内审计。禁止在事务内调用 RecordAudit（会另开连接触发 SQLite 锁）。
func RecordAuditTx(tx *gorm.DB, entity string, entityID uint, docNo, action string, op ChangeOperator) error {
	if tx == nil {
		return fmt.Errorf("RecordAuditTx 必须在事务内调用")
	}
	if entityID == 0 {
		return fmt.Errorf("RecordAuditTx: entityID 不能为空")
	}
	return RecordChanges(tx, entity, entityID, docNo, []FieldChange{{Field: "operation", Old: nil, New: action}}, op)
}
