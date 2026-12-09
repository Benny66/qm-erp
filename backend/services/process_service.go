package services

import (
	"errors"
	"fmt"
	"strings"

	"qm-erp/database"
	"qm-erp/models"

	"gorm.io/gorm"
)

// ProcessQuery 工序模板列表条件。
type ProcessQuery struct {
	Keyword string
	Line    string
	Status  string
	Page    int
	Size    int
}

// ProcessTemplateRow 列表行（带工序行数）。
type ProcessTemplateRow struct {
	models.ProcessTemplate
	StepCount int64 `json:"step_count"`
}

// ListProcessTemplates 分页查询工序模板。
func ListProcessTemplates(q ProcessQuery) ([]ProcessTemplateRow, int64, error) {
	query := database.DB.Model(&models.ProcessTemplate{})
	query = FilterLike(query, []string{"code", "name"}, q.Keyword)
	query = FilterEq(query, "line", q.Line)
	query = FilterEq(query, "status", q.Status)
	query = query.Order("code ASC, version DESC")

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, size := normalizePage(q.Page, q.Size)
	list := make([]ProcessTemplateRow, 0)
	err := query.Select("process_templates.*").Offset((page - 1) * size).Limit(size).Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	for i := range list {
		var n int64
		database.DB.Model(&models.ProcessStep{}).Where("template_id = ?", list[i].ID).Count(&n)
		list[i].StepCount = n
	}
	return list, total, nil
}

// ProcessStepView 工序行 + 参数。
type ProcessStepView struct {
	models.ProcessStep
	Params []models.ProcessParam `json:"params"`
}

// ProcessDetail 模板详情。
type ProcessDetail struct {
	models.ProcessTemplate
	Steps []ProcessStepView `json:"steps"`
}

// GetProcessTemplate 查询模板详情。
func GetProcessTemplate(id uint) (*ProcessDetail, error) {
	var t models.ProcessTemplate
	if err := database.DB.First(&t, id).Error; err != nil {
		return nil, errors.New("工序模板不存在")
	}
	steps := make([]models.ProcessStep, 0)
	database.DB.Where("template_id = ?", id).Order("seq ASC").Find(&steps)
	params := make([]models.ProcessParam, 0)
	database.DB.Where("template_id = ?", id).Order("id ASC").Find(&params)

	byStep := make(map[uint][]models.ProcessParam)
	loose := make([]models.ProcessParam, 0)
	for _, p := range params {
		if p.StepID == 0 {
			loose = append(loose, p)
			continue
		}
		byStep[p.StepID] = append(byStep[p.StepID], p)
	}
	views := make([]ProcessStepView, 0, len(steps))
	for _, s := range steps {
		views = append(views, ProcessStepView{ProcessStep: s, Params: byStep[s.ID]})
	}
	if len(loose) > 0 {
		views = append(views, ProcessStepView{Params: loose})
	}
	return &ProcessDetail{ProcessTemplate: t, Steps: views}, nil
}

// ProcessStepInput 工序行入参。
type ProcessStepInput struct {
	Seq       int                 `json:"seq"`
	Name      string              `json:"name"`
	KeyStep   bool                `json:"key_step"`
	TriggerQC bool                `json:"trigger_qc"`
	StdHours  float64             `json:"std_hours"`
	Params    []ProcessParamInput `json:"params"`
}

// ProcessParamInput 工序参数入参。
type ProcessParamInput struct {
	Name                   string  `json:"name"`
	Unit                   string  `json:"unit"`
	MinValue               float64 `json:"min_value"`
	MaxValue               float64 `json:"max_value"`
	Required               bool    `json:"required"`
	OverLimitNeedsApproval bool    `json:"over_limit_needs_approval"`
}

// ProcessInput 新建/修改模板入参。
type ProcessInput struct {
	Name   string             `json:"name"`
	Line   string             `json:"line"`
	Remark string             `json:"remark"`
	Steps  []ProcessStepInput `json:"steps"`
}

// CreateProcessTemplate 新建模板（版本 1，草稿）。
func CreateProcessTemplate(input ProcessInput) (*models.ProcessTemplate, error) {
	if err := validateProcessInput(&input); err != nil {
		return nil, err
	}
	code, err := masterCode(nil, "process_templates", "code", "PT", 3)
	if err != nil {
		return nil, err
	}
	t := &models.ProcessTemplate{
		Code:    code,
		Name:    input.Name,
		Line:    input.Line,
		Version: 1,
		Status:  models.ProcessStatusDraft,
		Remark:  input.Remark,
	}
	if err := saveProcess(t, input.Steps); err != nil {
		return nil, err
	}
	return t, nil
}

// NewProcessVersion 基于已有模板创建新版本（草稿）。
func NewProcessVersion(id uint) (*models.ProcessTemplate, error) {
	detail, err := GetProcessTemplate(id)
	if err != nil {
		return nil, err
	}
	var maxVersion int
	database.DB.Model(&models.ProcessTemplate{}).Where("code = ?", detail.Code).
		Select("COALESCE(MAX(version), 0)").Scan(&maxVersion)

	steps := make([]ProcessStepInput, 0, len(detail.Steps))
	for _, s := range detail.Steps {
		in := ProcessStepInput{
			Seq: s.Seq, Name: s.Name, KeyStep: s.KeyStep, TriggerQC: s.TriggerQC, StdHours: s.StdHours,
		}
		for _, p := range s.Params {
			in.Params = append(in.Params, ProcessParamInput{
				Name: p.Name, Unit: p.Unit, MinValue: p.MinValue, MaxValue: p.MaxValue,
				Required: p.Required, OverLimitNeedsApproval: p.OverLimitNeedsApproval,
			})
		}
		steps = append(steps, in)
	}
	t := &models.ProcessTemplate{
		Code:    detail.Code,
		Name:    detail.Name,
		Line:    detail.Line,
		Version: maxVersion + 1,
		Status:  models.ProcessStatusDraft,
		Builtin: detail.Builtin,
		Remark:  detail.Remark,
	}
	if err := saveProcess(t, steps); err != nil {
		return nil, err
	}
	return t, nil
}

// UpdateProcessTemplate 修改草稿模板（整单替换工序）。
func UpdateProcessTemplate(id uint, input ProcessInput) error {
	var t models.ProcessTemplate
	if err := database.DB.First(&t, id).Error; err != nil {
		return errors.New("工序模板不存在")
	}
	if t.Status != models.ProcessStatusDraft {
		return errors.New("只有草稿状态的模板可以修改，请先新建版本")
	}
	if err := validateProcessInput(&input); err != nil {
		return err
	}
	t.Name = input.Name
	t.Line = input.Line
	t.Remark = input.Remark
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&t).Error; err != nil {
			return err
		}
		if err := tx.Where("template_id = ?", t.ID).Delete(&models.ProcessStep{}).Error; err != nil {
			return err
		}
		if err := tx.Where("template_id = ?", t.ID).Delete(&models.ProcessParam{}).Error; err != nil {
			return err
		}
		return writeSteps(tx, t.ID, input.Steps)
	})
}

// PublishProcessTemplate 发布：草稿 → 已生效，同编码旧版本置为已停用。
func PublishProcessTemplate(id uint) error {
	var t models.ProcessTemplate
	if err := database.DB.First(&t, id).Error; err != nil {
		return errors.New("工序模板不存在")
	}
	if t.Status != models.ProcessStatusDraft {
		return errors.New("只有草稿状态可以发布")
	}
	var steps int64
	database.DB.Model(&models.ProcessStep{}).Where("template_id = ?", id).Count(&steps)
	if steps == 0 {
		return errors.New("模板没有工序，不能发布")
	}
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.ProcessTemplate{}).
			Where("code = ? AND id <> ? AND status = ?", t.Code, t.ID, models.ProcessStatusEffective).
			Update("status", models.ProcessStatusDisabled).Error; err != nil {
			return err
		}
		return tx.Model(&t).Update("status", models.ProcessStatusEffective).Error
	})
}

// DisableProcessTemplate 停用模板。
func DisableProcessTemplate(id uint) error {
	var t models.ProcessTemplate
	if err := database.DB.First(&t, id).Error; err != nil {
		return errors.New("工序模板不存在")
	}
	if t.Status == models.ProcessStatusDisabled {
		return errors.New("模板已停用")
	}
	return database.DB.Model(&t).Update("status", models.ProcessStatusDisabled).Error
}

// DeleteProcessTemplate 删除草稿模板；内置模板不允许删除。
func DeleteProcessTemplate(id uint) error {
	var t models.ProcessTemplate
	if err := database.DB.First(&t, id).Error; err != nil {
		return errors.New("工序模板不存在")
	}
	if t.Builtin {
		return errors.New("内置模板不能删除，请停用")
	}
	if t.Status != models.ProcessStatusDraft {
		return errors.New("只有草稿模板可以删除")
	}
	return database.DB.Transaction(func(tx *gorm.DB) error {
		tx.Where("template_id = ?", id).Delete(&models.ProcessStep{})
		tx.Where("template_id = ?", id).Delete(&models.ProcessParam{})
		return tx.Delete(&t).Error
	})
}

func validateProcessInput(input *ProcessInput) error {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return errors.New("模板名称不能为空")
	}
	switch input.Line {
	case models.LinePlumBillet, models.LinePreserved, models.LineWine:
	default:
		return errors.New("产线不合法")
	}
	if len(input.Steps) == 0 {
		return errors.New("模板至少需要一道工序")
	}
	seenSeq := make(map[int]bool, len(input.Steps))
	for i := range input.Steps {
		s := &input.Steps[i]
		s.Name = strings.TrimSpace(s.Name)
		if s.Name == "" {
			return fmt.Errorf("第 %d 道工序名称不能为空", i+1)
		}
		if s.Seq <= 0 {
			return fmt.Errorf("第 %d 道工序的工序号必须大于 0", i+1)
		}
		if seenSeq[s.Seq] {
			return fmt.Errorf("工序号 %d 重复", s.Seq)
		}
		seenSeq[s.Seq] = true
		if s.StdHours < 0 {
			return fmt.Errorf("工序「%s」的标准工时不合法", s.Name)
		}
		for j := range s.Params {
			p := &s.Params[j]
			p.Name = strings.TrimSpace(p.Name)
			if p.Name == "" {
				return fmt.Errorf("工序「%s」第 %d 个参数名称不能为空", s.Name, j+1)
			}
			if p.MinValue > p.MaxValue {
				return fmt.Errorf("工序「%s」参数「%s」下限大于上限", s.Name, p.Name)
			}
		}
	}
	return nil
}

func saveProcess(t *models.ProcessTemplate, steps []ProcessStepInput) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(t).Error; err != nil {
			return err
		}
		return writeSteps(tx, t.ID, steps)
	})
}

func writeSteps(tx *gorm.DB, templateID uint, steps []ProcessStepInput) error {
	for _, in := range steps {
		step := &models.ProcessStep{
			TemplateID: templateID,
			Seq:        in.Seq,
			Name:       in.Name,
			KeyStep:    in.KeyStep,
			TriggerQC:  in.TriggerQC,
			StdHours:   in.StdHours,
		}
		if err := tx.Create(step).Error; err != nil {
			return err
		}
		for _, pi := range in.Params {
			param := &models.ProcessParam{
				TemplateID:             templateID,
				StepID:                 step.ID,
				Name:                   pi.Name,
				Unit:                   pi.Unit,
				MinValue:               pi.MinValue,
				MaxValue:               pi.MaxValue,
				Required:               pi.Required,
				OverLimitNeedsApproval: pi.OverLimitNeedsApproval,
			}
			if err := tx.Create(param).Error; err != nil {
				return err
			}
		}
	}
	return nil
}
