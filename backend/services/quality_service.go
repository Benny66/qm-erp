package services

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"qm-erp/database"
	"qm-erp/models"

	"gorm.io/gorm"
)

// ==================== 检验项目库 ====================

type QcItemInput struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	Category      string `json:"category"`
	Unit          string `json:"unit"`
	StandardValue string `json:"standard_value"`
	Method        string `json:"method"`
	Basis         string `json:"basis"`
	Status        int    `json:"status"`
}

func ListQcItems(category, keyword string) ([]models.QcItem, error) {
	q := database.DB.Model(&models.QcItem{})
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if keyword != "" {
		q = q.Where("code LIKE ? OR name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	var rows []models.QcItem
	err := q.Order("category, code").Find(&rows).Error
	return rows, err
}

func CreateQcItem(in QcItemInput) (*models.QcItem, error) {
	if in.Code == "" || in.Name == "" || in.Category == "" {
		return nil, errors.New("检验项目编码、名称、类别不能为空")
	}
	if in.Status == 0 {
		in.Status = 1
	}
	m := models.QcItem{Code: in.Code, Name: in.Name, Category: in.Category, Unit: in.Unit,
		StandardValue: in.StandardValue, Method: in.Method, Basis: in.Basis, Status: in.Status}
	if err := database.DB.Create(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func UpdateQcItem(id uint, in QcItemInput) error {
	var m models.QcItem
	if err := database.DB.First(&m, id).Error; err != nil {
		return err
	}
	return database.DB.Model(&m).Updates(map[string]interface{}{
		"name": in.Name, "category": in.Category, "unit": in.Unit, "standard_value": in.StandardValue,
		"method": in.Method, "basis": in.Basis, "status": in.Status,
	}).Error
}

// ==================== 检验方案 ====================

type QcSchemeItemInput struct {
	ItemID    uint    `json:"item_id"`
	Required  bool    `json:"required"`
	Frequency string  `json:"frequency"`
	RuleType  string  `json:"rule_type"`
	MinValue  float64 `json:"min_value"`
	MaxValue  float64 `json:"max_value"`
	TextRule  string  `json:"text_rule"`
}

type QcSchemeInput struct {
	Code             string              `json:"code"`
	Name             string              `json:"name"`
	MaterialCategory string              `json:"material_category"`
	InspectionType   string              `json:"inspection_type"`
	Remark           string              `json:"remark"`
	Items            []QcSchemeItemInput `json:"items"`
}

func ListQcSchemes(inspectionType, status string, page, size int) ([]models.QcScheme, int64, error) {
	q := database.DB.Model(&models.QcScheme{})
	if inspectionType != "" {
		q = q.Where("inspection_type = ?", inspectionType)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var total int64
	q.Count(&total)
	page, size = normalizePage(page, size)
	var rows []models.QcScheme
	err := q.Order("code, version DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error
	return rows, total, err
}

func CreateQcScheme(in QcSchemeInput, operator uint) (*models.QcScheme, error) {
	if in.Code == "" || in.Name == "" || in.InspectionType == "" {
		return nil, errors.New("方案编码、名称、检验类型不能为空")
	}
	if len(in.Items) == 0 {
		return nil, errors.New("检验方案至少一个项目")
	}
	var last models.QcScheme
	database.DB.Where("code = ?", in.Code).Order("version DESC").First(&last)
	var out models.QcScheme
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		out = models.QcScheme{
			Code: in.Code, Name: in.Name, MaterialCategory: in.MaterialCategory,
			InspectionType: in.InspectionType, Version: last.Version + 1,
			Status: models.QcSchemeDraft, CreatedBy: operator, Remark: in.Remark,
		}
		if err := tx.Create(&out).Error; err != nil {
			return err
		}
		for _, it := range in.Items {
			var item models.QcItem
			if err := tx.First(&item, it.ItemID).Error; err != nil {
				return fmt.Errorf("检验项目 %d 不存在", it.ItemID)
			}
			rule := it.RuleType
			if rule == "" {
				rule = "range"
			}
			if err := tx.Create(&models.QcSchemeItem{
				SchemeID: out.ID, ItemID: item.ID, ItemName: item.Name, Required: it.Required,
				Frequency: it.Frequency, RuleType: rule, MinValue: it.MinValue, MaxValue: it.MaxValue, TextRule: it.TextRule,
			}).Error; err != nil {
				return err
			}
		}
		return RecordAuditTx(tx, "qc_scheme", out.ID, out.Code, "新建检验方案 v"+fmt.Sprint(out.Version), ChangeOperator{ID: operator})
	})
	return &out, err
}

func SubmitQcScheme(id uint) error {
	var s models.QcScheme
	if err := database.DB.First(&s, id).Error; err != nil {
		return err
	}
	if s.Status != models.QcSchemeDraft {
		return errors.New("仅草稿方案可提交")
	}
	return database.DB.Model(&s).Update("status", models.QcSchemePending).Error
}

// ApproveQcScheme 审批生效后方案不可编辑；旧版本失效。
func ApproveQcScheme(id, approver uint) error {
	var s models.QcScheme
	if err := database.DB.First(&s, id).Error; err != nil {
		return err
	}
	if s.Status != models.QcSchemeDraft && s.Status != models.QcSchemePending {
		return errors.New("仅草稿/待审核方案可审批")
	}
	now := time.Now()
	return database.DB.Transaction(func(tx *gorm.DB) error {
		tx.Model(&models.QcScheme{}).Where("code = ? AND status = ? AND id <> ?", s.Code, models.QcSchemeEffective, s.ID).
			Update("status", models.QcSchemeDisabled)
		if err := tx.Model(&s).Updates(map[string]interface{}{
			"status": models.QcSchemeEffective, "audited_by": approver, "audited_at": now, "effective_at": now,
		}).Error; err != nil {
			return err
		}
		return RecordAuditTx(tx, "qc_scheme", s.ID, s.Code, "检验方案生效", ChangeOperator{ID: approver})
	})
}

type QcSchemeDetail struct {
	Scheme models.QcScheme       `json:"scheme"`
	Items  []models.QcSchemeItem `json:"items"`
}

func GetQcScheme(id uint) (*QcSchemeDetail, error) {
	var s models.QcScheme
	if err := database.DB.First(&s, id).Error; err != nil {
		return nil, err
	}
	d := &QcSchemeDetail{Scheme: s}
	database.DB.Where("scheme_id = ?", id).Order("id").Find(&d.Items)
	return d, nil
}

func findScheme(db *gorm.DB, inspectionType, category string) *models.QcScheme {
	q := db.Where("inspection_type = ? AND status = ?", inspectionType, models.QcSchemeEffective)
	if category != "" {
		q = q.Where("(material_category = ? OR material_category = '' OR material_category IS NULL)", category)
	}
	var s models.QcScheme
	if err := q.Order("id DESC").First(&s).Error; err != nil {
		return nil
	}
	return &s
}

// ==================== 检验单 ====================

type InspectionInput struct {
	Type       string `json:"type"`
	SourceType string `json:"source_type"`
	SourceID   uint   `json:"source_id"`
	SourceNo   string `json:"source_no"`
	BatchID    uint   `json:"batch_id"`
	BatchNo    string `json:"batch_no"`
	SchemeID   uint   `json:"scheme_id"`
	Remark     string `json:"remark"`
}

// CreateInspection 手工/系统发起检验。方案版本在发起时锁定。
func CreateInspection(in InspectionInput, operator uint) (*models.QcInspection, error) {
	var out *models.QcInspection
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var e error
		out, e = createInspectionTx(tx, in, operator)
		return e
	})
	return out, err
}

func createInspectionTx(tx *gorm.DB, in InspectionInput, operator uint) (*models.QcInspection, error) {
	if in.Type == "" || in.SourceType == "" || in.SourceID == 0 {
		return nil, errors.New("检验类型、来源类型与来源单据不能为空")
	}
	var scheme *models.QcScheme
	if in.SchemeID > 0 {
		var s models.QcScheme
		if err := tx.First(&s, in.SchemeID).Error; err != nil {
			return nil, errors.New("检验方案不存在")
		}
		if s.Status != models.QcSchemeEffective {
			return nil, errors.New("仅生效方案可用于检验")
		}
		scheme = &s
	} else {
		category := ""
		if in.BatchID > 0 {
			var b models.InventoryBatch
			if err := tx.First(&b, in.BatchID).Error; err == nil {
				var m models.Material
				if err := tx.First(&m, b.MaterialID).Error; err == nil {
					category = m.Category
				}
			}
		}
		scheme = findScheme(tx, in.Type, category)
	}
	var out models.QcInspection
	{
		_, err := NextOrRetry(tx, EntityQCReport, time.Now(), func(no string) error {
			out = models.QcInspection{
				SerialNo: no, Type: in.Type, SourceType: in.SourceType, SourceID: in.SourceID, SourceNo: in.SourceNo,
				BatchID: in.BatchID, BatchNo: in.BatchNo, Status: models.InspectionPending,
				InspectorID: operator, Remark: in.Remark,
			}
			if scheme != nil {
				out.SchemeID, out.SchemeVersion = scheme.ID, scheme.Version
			}
			return tx.Create(&out).Error
		})
		if err != nil {
			return nil, err
		}
		if scheme != nil {
			var items []models.QcSchemeItem
			tx.Where("scheme_id = ?", scheme.ID).Order("id").Find(&items)
			for _, it := range items {
				if err := tx.Create(&models.QcInspectionValue{
					InspectionID: out.ID, ItemID: it.ItemID, ItemName: it.ItemName,
				}).Error; err != nil {
					return nil, err
				}
			}
		}
	}
	return &out, nil
}

func createWorkOrderInspection(wo *models.ProductionOrder, operator uint) error {
	var exists int64
	database.DB.Model(&models.QcInspection{}).Where("source_type = ? AND source_id = ?", "work_order", wo.ID).Count(&exists)
	if exists > 0 {
		return nil
	}
	_, err := CreateInspection(InspectionInput{
		Type: models.QcTypeProcess, SourceType: "work_order", SourceID: wo.ID, SourceNo: wo.SerialNo,
		Remark: "完工自动发起过程检验",
	}, operator)
	return err
}

// CreatePoolInspection 在池/出池前过程检验。
func CreatePoolInspection(poolBatchID uint, operator uint) (*models.QcInspection, error) {
	var b models.PoolBatch
	if err := database.DB.First(&b, poolBatchID).Error; err != nil {
		return nil, err
	}
	var exists int64
	database.DB.Model(&models.QcInspection{}).Where("source_type = ? AND source_id = ?", "pool_batch", b.ID).Count(&exists)
	if exists > 0 {
		var existing models.QcInspection
		database.DB.Where("source_type = ? AND source_id = ?", "pool_batch", b.ID).Order("id DESC").First(&existing)
		return &existing, nil
	}
	return CreateInspection(InspectionInput{
		Type: models.QcTypeProcess, SourceType: "pool_batch", SourceID: b.ID, SourceNo: b.SerialNo,
	}, operator)
}

type InspectionValueInput struct {
	ItemID        uint   `json:"item_id"`
	MeasuredValue string `json:"measured_value"`
	Conclusion    string `json:"conclusion"`
	Remark        string `json:"remark"`
}

type InspectionSaveInput struct {
	Values []InspectionValueInput `json:"values"`
	Remark string                 `json:"remark"`
}

func judgeValue(rule models.QcSchemeItem, value string) string {
	v := strings.TrimSpace(value)
	if v == "" {
		return ""
	}
	if rule.RuleType == "text" {
		if rule.TextRule != "" && v == rule.TextRule {
			return models.QcStatusQualified
		}
		return models.QcStatusUnqualified
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return models.QcStatusUnqualified
	}
	if f >= rule.MinValue && f <= rule.MaxValue {
		return models.QcStatusQualified
	}
	return models.QcStatusUnqualified
}

// SaveInspection 保存实测值；检验单锁定版本，项目只能来自发起时快照。
func SaveInspection(id uint, in InspectionSaveInput, operator uint) error {
	var ins models.QcInspection
	if err := database.DB.First(&ins, id).Error; err != nil {
		return err
	}
	if ins.Status == models.InspectionQualified || ins.Status == models.InspectionUnqualified || ins.Status == models.InspectionConcession {
		return errors.New("检验单已完成，不可修改")
	}
	schemeItems := map[uint]models.QcSchemeItem{}
	var items []models.QcSchemeItem
	if ins.SchemeID > 0 {
		database.DB.Where("scheme_id = ?", ins.SchemeID).Find(&items)
		for _, it := range items {
			schemeItems[it.ItemID] = it
		}
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		for _, v := range in.Values {
			var row models.QcInspectionValue
			q := tx.Where("inspection_id = ? AND item_id = ?", id, v.ItemID).First(&row)
			if q.Error != nil {
				return fmt.Errorf("检验项目 %d 不在本单快照中", v.ItemID)
			}
			conclusion := v.Conclusion
			if rule, ok := schemeItems[v.ItemID]; ok && rule.Required && strings.TrimSpace(v.MeasuredValue) == "" {
				return fmt.Errorf("项目 %s 为必检项，不能留空", row.ItemName)
			}
			if conclusion == "" {
				if rule, ok := schemeItems[v.ItemID]; ok {
					conclusion = judgeValue(rule, v.MeasuredValue)
				}
			}
			if err := tx.Model(&row).Updates(map[string]interface{}{
				"measured_value": v.MeasuredValue, "conclusion": conclusion, "remark": v.Remark,
			}).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&ins).Updates(map[string]interface{}{"status": models.InspectionInProgress, "remark": in.Remark}).Error; err != nil {
			return err
		}
		return RecordAuditTx(tx, "qc_inspection", ins.ID, ins.SerialNo, "录入检验值", ChangeOperator{ID: operator})
	})
	return err
}

// CompleteInspection 汇总判定：必检项齐全且全部合格才合格；否则不合格并冻结批次。
func CompleteInspection(id, operator uint) (*models.QcInspection, error) {
	var ins models.QcInspection
	if err := database.DB.First(&ins, id).Error; err != nil {
		return nil, err
	}
	if ins.Status != models.InspectionPending && ins.Status != models.InspectionInProgress {
		return nil, errors.New("检验单已完成")
	}
	var values []models.QcInspectionValue
	database.DB.Where("inspection_id = ?", id).Find(&values)
	if len(values) == 0 {
		return nil, errors.New("检验单无项目，无法判定")
	}
	var required []models.QcSchemeItem
	database.DB.Where("scheme_id = ? AND required = ?", ins.SchemeID, true).Find(&required)
	requiredMap := map[uint]bool{}
	for _, r := range required {
		requiredMap[r.ItemID] = true
	}
	conclusion := models.QcStatusQualified
	for _, v := range values {
		if requiredMap[v.ItemID] && strings.TrimSpace(v.MeasuredValue) == "" {
			return nil, fmt.Errorf("必检项 %s 未填实测值", v.ItemName)
		}
		if v.Conclusion == models.QcStatusUnqualified {
			conclusion = models.QcStatusUnqualified
		}
	}
	status := models.InspectionQualified
	if conclusion == models.QcStatusUnqualified {
		status = models.InspectionUnqualified
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&ins).Updates(map[string]interface{}{
			"status": status, "conclusion": conclusion, "inspector_id": operator,
		}).Error; err != nil {
			return err
		}
		if ins.BatchID > 0 {
			reason := "检验单 " + ins.SerialNo + " 判定" + conclusion
			if err := FreezeByInspection(tx, ins.BatchID, conclusion, reason); err != nil {
				return err
			}
		}
		if conclusion == models.QcStatusUnqualified && ins.BatchID > 0 {
			var b models.InventoryBatch
			tx.First(&b, ins.BatchID)
			_, err := NextOrRetry(tx, EntityNonconformity, time.Now(), func(no string) error {
				return tx.Create(&models.Nonconformity{
					SerialNo: no, BatchID: ins.BatchID, BatchNo: b.BatchNo, Qty: b.Qty,
					Reason: "检验不合格：" + ins.SerialNo, Disposal: models.DisposalRework,
					Status: models.NonconformityPending,
				}).Error
			})
			if err != nil {
				return err
			}
		}
		return RecordAuditTx(tx, "qc_inspection", ins.ID, ins.SerialNo, "检验判定 "+conclusion, ChangeOperator{ID: operator})
	})
	return &ins, err
}

// ApproveInspection 品控经理复核检验单；复核后不可改。
func ApproveInspection(id, approver uint, concession bool) error {
	var ins models.QcInspection
	if err := database.DB.First(&ins, id).Error; err != nil {
		return err
	}
	if ins.Status != models.InspectionQualified && ins.Status != models.InspectionUnqualified {
		return errors.New("仅已判定检验单可复核")
	}
	target := ins.Status
	conclusion := ins.Conclusion
	if concession && ins.Status == models.InspectionUnqualified {
		target, conclusion = models.InspectionConcession, models.QcStatusConcession
	}
	now := time.Now()
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&ins).Updates(map[string]interface{}{
			"status": target, "conclusion": conclusion, "audited_by": approver, "audited_at": now,
		}).Error; err != nil {
			return err
		}
		if ins.BatchID > 0 && (conclusion == models.QcStatusConcession || conclusion == models.QcStatusQualified) {
			if err := FreezeByInspection(tx, ins.BatchID, conclusion, "检验复核放行"); err != nil {
				return err
			}
		}
		return RecordAuditTx(tx, "qc_inspection", ins.ID, ins.SerialNo, "检验复核 "+conclusion, ChangeOperator{ID: approver})
	})
}

func ListInspections(status, typ, keyword string, page, size int) ([]models.QcInspection, int64, error) {
	q := database.DB.Model(&models.QcInspection{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if typ != "" {
		q = q.Where("type = ?", typ)
	}
	if keyword != "" {
		q = q.Where("serial_no LIKE ? OR source_no LIKE ? OR batch_no LIKE ?", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	var total int64
	q.Count(&total)
	page, size = normalizePage(page, size)
	var rows []models.QcInspection
	err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error
	return rows, total, err
}

type InspectionDetail struct {
	Inspection      models.QcInspection        `json:"inspection"`
	Values          []models.QcInspectionValue `json:"values"`
	Scheme          *models.QcScheme           `json:"scheme"`
	Nonconformities []models.Nonconformity     `json:"nonconformities"`
}

func GetInspection(id uint) (*InspectionDetail, error) {
	var ins models.QcInspection
	if err := database.DB.First(&ins, id).Error; err != nil {
		return nil, err
	}
	d := &InspectionDetail{Inspection: ins}
	database.DB.Where("inspection_id = ?", id).Order("id").Find(&d.Values)
	if ins.SchemeID > 0 {
		var s models.QcScheme
		if err := database.DB.First(&s, ins.SchemeID).Error; err == nil {
			d.Scheme = &s
		}
	}
	if ins.BatchID > 0 {
		database.DB.Where("batch_id = ?", ins.BatchID).Order("id DESC").Find(&d.Nonconformities)
	}
	return d, nil
}

// ==================== 不合格品处置 ====================

func ListNonconformities(status string, page, size int) ([]models.Nonconformity, int64, error) {
	q := database.DB.Model(&models.Nonconformity{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var total int64
	q.Count(&total)
	page, size = normalizePage(page, size)
	var rows []models.Nonconformity
	err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error
	return rows, total, err
}

// ApproveNonconformity 不合格处置审批；报废销毁/退回供应商需二次审批。
func ApproveNonconformity(id, approver uint, disposal, result string) error {
	var n models.Nonconformity
	if err := database.DB.First(&n, id).Error; err != nil {
		return err
	}
	if n.Status == models.NonconformityClosed {
		return errors.New("处置单已关闭")
	}
	if disposal != "" {
		n.Disposal = disposal
	}
	now := time.Now()
	needSecond := n.Disposal == models.DisposalScrap || n.Disposal == models.DisposalReturn
	if needSecond && n.ApprovedBy == approver {
		return errors.New("报废销毁/退回供应商需由第二名审批人复核")
	}
	if needSecond && n.ApprovedBy != 0 && n.ApprovedBy != approver {
		return database.DB.Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(&n).Updates(map[string]interface{}{
				"disposal": n.Disposal, "second_approved_by": approver, "second_approved_at": now,
				"result": result, "status": models.NonconformityClosed,
			}).Error; err != nil {
				return err
			}
			if err := applyDisposal(tx, n.BatchID, n.Disposal); err != nil {
				return err
			}
			return RecordAuditTx(tx, "nonconformity", n.ID, n.SerialNo, "不合格二次审批："+n.Disposal, ChangeOperator{ID: approver})
		})
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		status := models.NonconformityApproved
		if needSecond {
			status = models.NonconformityPending
		}
		if err := tx.Model(&n).Updates(map[string]interface{}{
			"disposal": n.Disposal, "approved_by": approver, "approved_at": now,
			"result": result, "status": status,
		}).Error; err != nil {
			return err
		}
		if !needSecond {
			if err := applyDisposal(tx, n.BatchID, n.Disposal); err != nil {
				return err
			}
			if err := tx.Model(&n).Update("status", models.NonconformityClosed).Error; err != nil {
				return err
			}
		}
		return RecordAuditTx(tx, "nonconformity", n.ID, n.SerialNo, "不合格处置审批："+n.Disposal, ChangeOperator{ID: approver})
	})
	return err
}

func applyDisposal(tx *gorm.DB, batchID uint, disposal string) error {
	var b models.InventoryBatch
	if err := tx.First(&b, batchID).Error; err != nil {
		return err
	}
	switch disposal {
	case models.DisposalRework:
		// 返工：批次回到待处理，待重新检验合格后放行。
		b.QcStatus = models.QcStatusPending
		b.StockStatus = models.StockStatusPending
		b.AvailableQty = 0
	case models.DisposalDegrade:
		// 降级：按让步接收放行，允许用于降级用途。
		b.QcStatus = models.QcStatusConcession
		b.StockStatus = models.StockStatusNormal
		b.AvailableQty = round2(b.Qty - b.AllocatedQty)
		b.Grade = "降级"
	case models.DisposalScrap:
		b.StockStatus = models.StockStatusScrapped
		b.AvailableQty = 0
	case models.DisposalReturn:
		b.StockStatus = models.StockStatusFrozen
		b.AvailableQty = 0
	default:
		return fmt.Errorf("未知处置方式 %s", disposal)
	}
	return tx.Save(&b).Error
}

// BatchQcRecords 批次关联的检验与不合格处置，供批次详情反查。
type BatchQcRecords struct {
	Inspections     []models.QcInspection  `json:"inspections"`
	Nonconformities []models.Nonconformity `json:"nonconformities"`
}

func GetBatchQcRecords(batchID uint) (*BatchQcRecords, error) {
	var b models.InventoryBatch
	if err := database.DB.First(&b, batchID).Error; err != nil {
		return nil, errors.New("批次不存在")
	}
	out := &BatchQcRecords{Inspections: []models.QcInspection{}, Nonconformities: []models.Nonconformity{}}
	if err := database.DB.Where("batch_id = ?", batchID).Order("id DESC").Find(&out.Inspections).Error; err != nil {
		return nil, err
	}
	if err := database.DB.Where("batch_id = ?", batchID).Order("id DESC").Find(&out.Nonconformities).Error; err != nil {
		return nil, err
	}
	return out, nil
}
