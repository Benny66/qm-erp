package services

import (
	"errors"
	"strings"
	"time"

	"qm-erp/database"
	"qm-erp/models"
)

// SupplierEvaluationInput 新增评估记录入参。
type SupplierEvaluationInput struct {
	EvaluatedAt string `json:"evaluated_at"`
	EvaluatorID uint   `json:"evaluator_id"`
	Conclusion  string `json:"conclusion"`
	Remark      string `json:"remark"`
}

// SupplierEvaluationRow 评估记录行（带评估人姓名）。
type SupplierEvaluationRow struct {
	models.SupplierEvaluation
	EvaluatorName string `json:"evaluator_name"`
}

// ListSupplierEvaluations 查询某供应商的评估历史（新到旧）。
func ListSupplierEvaluations(supplierID uint) ([]SupplierEvaluationRow, error) {
	var supplier models.Supplier
	if err := database.DB.First(&supplier, supplierID).Error; err != nil {
		return nil, errors.New("供应商不存在")
	}
	rows := make([]models.SupplierEvaluation, 0)
	if err := database.DB.Where("supplier_id = ?", supplierID).
		Order("evaluated_at DESC, id DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		if r.EvaluatorID > 0 {
			ids = append(ids, r.EvaluatorID)
		}
	}
	users := make([]models.User, 0)
	if len(ids) > 0 {
		database.DB.Where("id IN ?", ids).Find(&users)
	}
	nameMap := make(map[uint]string, len(users))
	for _, u := range users {
		name := u.RealName
		if name == "" {
			name = u.Username
		}
		nameMap[u.ID] = name
	}
	out := make([]SupplierEvaluationRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, SupplierEvaluationRow{SupplierEvaluation: r, EvaluatorName: nameMap[r.EvaluatorID]})
	}
	return out, nil
}

// CreateSupplierEvaluation 新增评估记录；不自动改写供应商当前评估状态。
func CreateSupplierEvaluation(supplierID uint, input SupplierEvaluationInput, operator uint) (*models.SupplierEvaluation, error) {
	var supplier models.Supplier
	if err := database.DB.First(&supplier, supplierID).Error; err != nil {
		return nil, errors.New("供应商不存在")
	}
	switch input.Conclusion {
	case models.SupplierAssessmentQualified, models.SupplierAssessmentObserving,
		models.SupplierAssessmentSuspended, models.SupplierAssessmentBlacklist:
	default:
		return nil, errors.New("评估结论不合法")
	}
	evaluatedAt := time.Now()
	if raw := strings.TrimSpace(input.EvaluatedAt); raw != "" {
		parsed, err := time.ParseInLocation("2006-01-02", raw, time.Local)
		if err != nil {
			parsed, err = time.Parse(time.RFC3339, raw)
			if err != nil {
				return nil, errors.New("评估日期格式不正确")
			}
		}
		evaluatedAt = parsed
	}
	evaluator := input.EvaluatorID
	if evaluator == 0 {
		evaluator = operator
	}
	record := &models.SupplierEvaluation{
		SupplierID:  supplierID,
		EvaluatedAt: time.Date(evaluatedAt.Year(), evaluatedAt.Month(), evaluatedAt.Day(), 0, 0, 0, 0, time.Local),
		EvaluatorID: evaluator,
		Conclusion:  input.Conclusion,
		Remark:      strings.TrimSpace(input.Remark),
		CreatedBy:   operator,
	}
	if err := database.DB.Create(record).Error; err != nil {
		return nil, err
	}
	return record, nil
}
