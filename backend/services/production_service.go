package services

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"qm-erp/database"
	"qm-erp/models"

	"gorm.io/gorm"
)

// ==================== 配方 ====================

type RecipeItemInput struct {
	MaterialID  uint    `json:"material_id"`
	Qty         float64 `json:"qty"`
	Unit        string  `json:"unit"`
	LossRate    float64 `json:"loss_rate"`
	KeyMaterial bool    `json:"key_material"`
	StepID      uint    `json:"step_id"`
}

type RecipeInput struct {
	Code         string            `json:"code"`
	Name         string            `json:"name"`
	ProductID    uint              `json:"product_id"`
	StdBatchQty  float64           `json:"std_batch_qty"`
	StdYieldRate float64           `json:"std_yield_rate"`
	SecrecyLevel string            `json:"secrecy_level"`
	TemplateID   uint              `json:"template_id"`
	Remark       string            `json:"remark"`
	Items        []RecipeItemInput `json:"items"`
}

// ViewerLevel 由角色推导配方可见等级。
func ViewerLevel(uid uint) string {
	var codes []string
	database.DB.Table("roles").Joins("JOIN user_roles ON user_roles.role_id = roles.id").
		Where("user_roles.user_id = ?", uid).Pluck("roles.code", &codes)
	level := models.SecrecyPublic
	for _, c := range codes {
		switch c {
		case "boss", "admin":
			return models.SecrecyBoss
		case "qc_manager", "qc":
			level = models.SecrecyQc
		case "workshop_director", "pool_worker", "operator":
			if level != models.SecrecyQc {
				level = models.SecrecyWorkshop
			}
		}
	}
	return level
}

// SecrecyVisible 配方查看等级。
func SecrecyVisible(viewer, secrecy string) bool {
	rank := map[string]int{models.SecrecyPublic: 0, models.SecrecyWorkshop: 1, models.SecrecyQc: 2, models.SecrecyBoss: 3}
	return rank[viewer] >= rank[secrecy]
}

// CreateRecipe 新配方为草稿；同 code 版本号自增。
func CreateRecipe(in RecipeInput, operator uint) (*models.Recipe, error) {
	if in.Code == "" || in.Name == "" || in.ProductID == 0 || in.TemplateID == 0 {
		return nil, errors.New("配方编码、名称、成品、工序模板不能为空")
	}
	if in.StdBatchQty <= 0 {
		in.StdBatchQty = 1000
	}
	var tpl models.ProcessTemplate
	if err := database.DB.First(&tpl, in.TemplateID).Error; err != nil {
		return nil, errors.New("工序模板不存在")
	}
	var last models.Recipe
	database.DB.Where("code = ?", in.Code).Order("version DESC").First(&last)
	var out models.Recipe
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		out = models.Recipe{
			Code: in.Code, Name: in.Name, ProductID: in.ProductID, Version: last.Version + 1,
			Status: models.RecipeStatusDraft, StdBatchQty: in.StdBatchQty, StdYieldRate: in.StdYieldRate,
			SecrecyLevel: in.SecrecyLevel, TemplateID: in.TemplateID, CreatedBy: operator, Remark: in.Remark,
		}
		if out.SecrecyLevel == "" {
			out.SecrecyLevel = models.SecrecyWorkshop
		}
		if err := tx.Create(&out).Error; err != nil {
			return err
		}
		if len(in.Items) == 0 {
			return errors.New("配方至少一条物料")
		}
		for _, it := range in.Items {
			if it.MaterialID == 0 || it.Qty <= 0 {
				return errors.New("配方物料与用量不能为空")
			}
			if err := tx.Create(&models.RecipeItem{
				RecipeID: out.ID, MaterialID: it.MaterialID, Qty: it.Qty, Unit: it.Unit,
				LossRate: it.LossRate, KeyMaterial: it.KeyMaterial, StepID: it.StepID,
			}).Error; err != nil {
				return err
			}
		}
		return RecordAuditTx(tx, "recipe", out.ID, out.Code, "新建配方 v"+fmt.Sprint(out.Version), ChangeOperator{ID: operator})
	})
	return &out, err
}

// SubmitRecipe 提交审核；已生效配方不可改。
func SubmitRecipe(id, operator uint) error {
	var r models.Recipe
	if err := database.DB.First(&r, id).Error; err != nil {
		return err
	}
	if r.Status != models.RecipeStatusDraft && r.Status != models.RecipeStatusDisabled {
		return errors.New("仅草稿/停用配方可提交审核")
	}
	return database.DB.Model(&r).Update("status", models.RecipeStatusPending).Error
}

// ApproveRecipe 审批生效；旧生效版本自动停用。
func ApproveRecipe(id, approver uint) error {
	var r models.Recipe
	if err := database.DB.First(&r, id).Error; err != nil {
		return err
	}
	if r.Status != models.RecipeStatusPending {
		return errors.New("仅待审核配方可审批")
	}
	now := time.Now()
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Recipe{}).Where("code = ? AND status = ? AND id <> ?", r.Code, models.RecipeStatusEffective, r.ID).
			Update("status", models.RecipeStatusDisabled).Error; err != nil {
			return err
		}
		if err := tx.Model(&r).Updates(map[string]interface{}{
			"status": models.RecipeStatusEffective, "audited_by": approver, "audited_at": now, "effective_at": now,
		}).Error; err != nil {
			return err
		}
		return RecordAuditTx(tx, "recipe", r.ID, r.Code, "配方审批生效", ChangeOperator{ID: approver})
	})
}

// RecipeDetail 配方+物料（按查看等级脱敏）。
type RecipeDetail struct {
	models.Recipe
	Items  []RecipeItemRow `json:"items"`
	Masked bool            `json:"masked"`
}

type RecipeItemRow struct {
	models.RecipeItem
	MaterialCode string `json:"material_code"`
	MaterialName string `json:"material_name"`
	UnitName     string `json:"unit_name"`
}

func GetRecipe(id uint, viewer string) (*RecipeDetail, error) {
	var r models.Recipe
	if err := database.DB.First(&r, id).Error; err != nil {
		return nil, err
	}
	d := &RecipeDetail{Recipe: r}
	if !SecrecyVisible(viewer, r.SecrecyLevel) {
		d.Masked = true
		return d, nil
	}
	var items []models.RecipeItem
	database.DB.Where("recipe_id = ?", id).Order("id").Find(&items)
	for _, it := range items {
		row := RecipeItemRow{RecipeItem: it}
		var m models.Material
		if err := database.DB.First(&m, it.MaterialID).Error; err == nil {
			row.MaterialCode, row.MaterialName, row.UnitName = m.Code, m.Name, m.BaseUnit
		}
		d.Items = append(d.Items, row)
	}
	return d, nil
}

func ListRecipes(keyword, status string, page, size int) ([]models.Recipe, int64, error) {
	q := database.DB.Model(&models.Recipe{})
	if keyword != "" {
		q = q.Where("code LIKE ? OR name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var total int64
	q.Count(&total)
	page, size = normalizePage(page, size)
	var rows []models.Recipe
	err := q.Order("code, version DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error
	return rows, total, err
}

// ==================== 工单 ====================

type WorkOrderInput struct {
	ProductID    uint    `json:"product_id"`
	RecipeID     uint    `json:"recipe_id"`
	PlanQty      float64 `json:"plan_qty"`
	PlanStart    string  `json:"plan_start"`
	PlanEnd      string  `json:"plan_end"`
	SalesOrderID uint    `json:"sales_order_id"`
	OrderType    string  `json:"order_type"`
	Priority     string  `json:"priority"`
	Remark       string  `json:"remark"`
}

type MaterialRequirement struct {
	MaterialID   uint    `json:"material_id"`
	MaterialName string  `json:"material_name"`
	Unit         string  `json:"unit"`
	RequiredQty  float64 `json:"required_qty"`
	AvailableQty float64 `json:"available_qty"`
	Shortage     float64 `json:"shortage"`
}

func CreateWorkOrder(in WorkOrderInput, operator uint) (*models.ProductionOrder, error) {
	if in.ProductID == 0 || in.RecipeID == 0 || in.PlanQty <= 0 {
		return nil, errors.New("成品、配方与计划数量不能为空")
	}
	var r models.Recipe
	if err := database.DB.First(&r, in.RecipeID).Error; err != nil {
		return nil, errors.New("配方不存在")
	}
	if r.Status != models.RecipeStatusEffective {
		return nil, errors.New("仅生效配方可下工单")
	}
	if r.ProductID != in.ProductID {
		return nil, errors.New("配方成品与工单成品不一致")
	}
	if in.OrderType == "" {
		in.OrderType = models.WorkOrderNormal
	}
	if in.Priority == "" {
		in.Priority = models.PriorityMedium
	}
	var out models.ProductionOrder
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		_, err := NextOrRetry(tx, EntityProductionOrder, time.Now(), func(no string) error {
			out = models.ProductionOrder{
				SerialNo: no, ProductID: in.ProductID, RecipeID: r.ID, RecipeVersion: r.Version,
				TemplateID: r.TemplateID, PlanQty: in.PlanQty, SalesOrderID: in.SalesOrderID,
				OrderType: in.OrderType, Priority: in.Priority, Status: models.WorkOrderDraft,
				CreatedBy: operator, Remark: in.Remark,
			}
			if t, err := parseDate(in.PlanStart); err == nil {
				out.PlanStart = &t
			}
			if t, err := parseDate(in.PlanEnd); err == nil {
				out.PlanEnd = &t
			}
			return tx.Create(&out).Error
		})
		return err
	})
	return &out, err
}

// RequirementPreview 按配方展开领料需求与可用量。
func RequirementPreview(recipeID uint, planQty float64) ([]MaterialRequirement, error) {
	var r models.Recipe
	if err := database.DB.First(&r, recipeID).Error; err != nil {
		return nil, err
	}
	if planQty <= 0 {
		planQty = r.StdBatchQty
	}
	var items []models.RecipeItem
	database.DB.Where("recipe_id = ?", recipeID).Find(&items)
	out := make([]MaterialRequirement, 0, len(items))
	for _, it := range items {
		need := it.Qty / r.StdBatchQty * planQty * (1 + it.LossRate/100)
		row := MaterialRequirement{MaterialID: it.MaterialID, RequiredQty: round2(need)}
		var m models.Material
		if err := database.DB.First(&m, it.MaterialID).Error; err == nil {
			row.MaterialName, row.Unit = m.Name, m.BaseUnit
		}
		database.DB.Model(&models.InventoryBatch{}).
			Where("material_id = ? AND stock_status = ? AND qc_status IN ?", it.MaterialID, models.StockStatusNormal, []string{models.QcStatusQualified, models.QcStatusConcession}).
			Select("COALESCE(SUM(available_qty),0)").Scan(&row.AvailableQty)
		if row.AvailableQty < row.RequiredQty {
			row.Shortage = round2(row.RequiredQty - row.AvailableQty)
		}
		out = append(out, row)
	}
	return out, nil
}

func IssueWorkOrder(id, warehouseID uint, operator uint) (*models.MaterialIssue, error) {
	var wo models.ProductionOrder
	if err := database.DB.First(&wo, id).Error; err != nil {
		return nil, err
	}
	if wo.Status == models.WorkOrderDraft {
		return nil, errors.New("工单尚未下达")
	}
	if wo.Status != models.WorkOrderIssued && wo.Status != models.WorkOrderIssuing {
		return nil, errors.New("当前工单状态不可领料")
	}
	reqs, err := RequirementPreview(wo.RecipeID, wo.PlanQty)
	if err != nil {
		return nil, err
	}
	var issue models.MaterialIssue
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		no, err := NextOrRetry(tx, EntityMaterialIssue, time.Now(), func(no string) error {
			issue = models.MaterialIssue{
				SerialNo: no, WorkOrderID: wo.ID, WarehouseID: warehouseID, IssuedBy: operator,
				Status: "已发料", IssuedAt: time.Now(),
			}
			return tx.Create(&issue).Error
		})
		if err != nil {
			return err
		}
		for _, req := range reqs {
			remaining := req.RequiredQty
			var batches []models.InventoryBatch
			q := tx.Where("material_id = ? AND warehouse_id = ? AND stock_status = ? AND qc_status IN ? AND available_qty > 0",
				req.MaterialID, warehouseID, models.StockStatusNormal, []string{models.QcStatusQualified, models.QcStatusConcession}).
				Order("in_date, id")
			if err := q.Find(&batches).Error; err != nil {
				return err
			}
			for i := range batches {
				if remaining <= 0.001 {
					break
				}
				b := batches[i]
				// 先进先出推荐；过期/陈化未到仍由 CheckOutbound 拒绝。
				take := b.AvailableQty
				if take > remaining {
					take = remaining
				}
				if _, err := CheckOutbound(tx, b.ID, take, OutboundContext{Purpose: "领料", DocNo: no, OperatorID: operator}); err != nil {
					return fmt.Errorf("物料 %s：%w", req.MaterialName, err)
				}
				if err := ConsumeBatch(tx, &b, take, OutboundContext{Purpose: "领料", DocNo: no, OperatorID: operator}); err != nil {
					return err
				}
				if err := tx.Create(&models.MaterialIssueItem{
					IssueID: issue.ID, MaterialID: req.MaterialID, BatchID: b.ID, BatchNo: b.BatchNo,
					Qty: round2(take), Recommended: true,
				}).Error; err != nil {
					return err
				}
				remaining = round2(remaining - take)
			}
			if remaining > 0.001 {
				return fmt.Errorf("物料 %s 缺料 %.2f %s，无法发料", req.MaterialName, remaining, req.Unit)
			}
		}
		if err := tx.Model(&wo).Update("status", models.WorkOrderIssuing).Error; err != nil {
			return err
		}
		return RecordAuditTx(tx, "production_order", wo.ID, wo.SerialNo, "领料发料 "+no, ChangeOperator{ID: operator})
	})
	return &issue, err
}

type WorkReportInput struct {
	StepID     uint    `json:"step_id"`
	InputQty   float64 `json:"input_qty"`
	OutputQty  float64 `json:"output_qty"`
	LossReason string  `json:"loss_reason"`
	Params     string  `json:"params"`
	Equipment  string  `json:"equipment"`
	Team       string  `json:"team"`
	Remark     string  `json:"remark"`
}

func ReportWorkOrder(id uint, in WorkReportInput, operator uint) (*models.WorkReport, error) {
	var wo models.ProductionOrder
	if err := database.DB.First(&wo, id).Error; err != nil {
		return nil, err
	}
	if wo.Status == models.WorkOrderClosed || wo.Status == models.WorkOrderInStock {
		return nil, errors.New("工单已结束，不能报工")
	}
	if wo.Status == models.WorkOrderDraft || wo.Status == models.WorkOrderIssued {
		return nil, errors.New("工单未领料，不能报工")
	}
	var step models.ProcessStep
	if err := database.DB.First(&step, in.StepID).Error; err != nil {
		return nil, errors.New("工序不存在")
	}
	if step.TemplateID != wo.TemplateID {
		return nil, errors.New("工序不属于本工单模板")
	}
	if in.InputQty <= 0 {
		return nil, errors.New("投入数量必须大于 0")
	}
	if in.OutputQty < 0 || in.OutputQty > in.InputQty {
		return nil, errors.New("产出数量应在 0 与投入数量之间")
	}
	loss := round2(in.InputQty - in.OutputQty)
	var out models.WorkReport
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var dup int64
		tx.Model(&models.WorkReport{}).Where("work_order_id = ? AND step_id = ?", wo.ID, step.ID).Count(&dup)
		if dup > 0 {
			return errors.New("该工序已报工，请勿重复提交")
		}
		_, err := NextOrRetry(tx, EntityWorkReport, time.Now(), func(no string) error {
			now := time.Now()
			out = models.WorkReport{
				SerialNo: no, WorkOrderID: wo.ID, StepID: step.ID, StepName: step.Name,
				InputQty: in.InputQty, OutputQty: in.OutputQty, LossQty: loss, LossReason: in.LossReason,
				Params: in.Params, Equipment: in.Equipment, Team: in.Team, OperatorID: operator,
				StartedAt: &now, EndedAt: &now, TriggerQc: step.TriggerQC, Remark: in.Remark,
			}
			return tx.Create(&out).Error
		})
		if err != nil {
			return err
		}
		wo.Status = models.WorkOrderWorking
		if wo.ActualInput == 0 {
			wo.ActualInput = in.InputQty
		}
		wo.ActualOutput = in.OutputQty
		if wo.PlanQty > 0 {
			wo.ActualYield = round2(in.OutputQty / wo.PlanQty * 100)
		}
		var count int64
		tx.Model(&models.ProcessStep{}).Where("template_id = ?", wo.TemplateID).Count(&count)
		var reported int64
		tx.Model(&models.WorkReport{}).Where("work_order_id = ?", wo.ID).Count(&reported)
		if reported >= count {
			var recipe models.Recipe
			if err := tx.First(&recipe, wo.RecipeID).Error; err == nil && recipe.StdYieldRate > 0 {
				deviation := (wo.ActualYield - recipe.StdYieldRate) / recipe.StdYieldRate * 100
				if math.Abs(deviation) > 5 && in.LossReason == "" {
					return fmt.Errorf("实际出成率 %.2f%% 与标准 %.2f%% 偏差 %.2f%%，超过 5%% 必须填写损耗原因", wo.ActualYield, recipe.StdYieldRate, deviation)
				}
				if strings.TrimSpace(in.LossReason) != "" {
					wo.DeviationReason = in.LossReason
				}
			}
			wo.Status = models.WorkOrderWaitQc
		}
		if err := tx.Save(&wo).Error; err != nil {
			return err
		}
		return RecordAuditTx(tx, "production_order", wo.ID, wo.SerialNo, fmt.Sprintf("报工 %s：投入 %.2f 产出 %.2f", step.Name, in.InputQty, in.OutputQty), ChangeOperator{ID: operator})
	})
	if err != nil {
		return nil, err
	}
	if wo.Status == models.WorkOrderWaitQc {
		// 末道工序自动发起过程检验；检验方案缺失时保留待检单由品控补方案。
		_ = createWorkOrderInspection(&wo, operator)
	}
	return &out, nil
}

func IssueOrderStatus(id uint, status string, operator uint) error {
	var wo models.ProductionOrder
	if err := database.DB.First(&wo, id).Error; err != nil {
		return err
	}
	allowed := map[string][]string{
		models.WorkOrderIssued: {models.WorkOrderDraft},
		models.WorkOrderClosed: {models.WorkOrderWaitQc, models.WorkOrderInStock},
	}
	ok := false
	for _, s := range allowed[status] {
		if wo.Status == s {
			ok = true
		}
	}
	if !ok {
		return fmt.Errorf("工单状态 %s 不能变更为 %s", wo.Status, status)
	}
	if err := database.DB.Model(&wo).Update("status", status).Error; err != nil {
		return err
	}
	return RecordAudit("production_order", wo.ID, wo.SerialNo, "工单状态 → "+status, ChangeOperator{ID: operator})
}

func ListWorkOrders(status, keyword string, page, size int) ([]models.ProductionOrder, int64, error) {
	q := database.DB.Model(&models.ProductionOrder{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if keyword != "" {
		q = q.Where("serial_no LIKE ?", "%"+keyword+"%")
	}
	var total int64
	q.Count(&total)
	page, size = normalizePage(page, size)
	var rows []models.ProductionOrder
	err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error
	return rows, total, err
}

type WorkOrderDetail struct {
	Order       models.ProductionOrder `json:"order"`
	Recipe      *models.Recipe         `json:"recipe"`
	Steps       []models.ProcessStep   `json:"steps"`
	Issues      []models.MaterialIssue `json:"issues"`
	Reports     []models.WorkReport    `json:"reports"`
	ProductName string                 `json:"product_name"`
}

func GetWorkOrder(id uint) (*WorkOrderDetail, error) {
	var wo models.ProductionOrder
	if err := database.DB.First(&wo, id).Error; err != nil {
		return nil, err
	}
	d := &WorkOrderDetail{Order: wo}
	database.DB.First(&d.Recipe, wo.RecipeID)
	database.DB.Where("template_id = ?", wo.TemplateID).Order("seq").Find(&d.Steps)
	database.DB.Where("work_order_id = ?", wo.ID).Order("id").Find(&d.Issues)
	database.DB.Where("work_order_id = ?", wo.ID).Order("id").Find(&d.Reports)
	var m models.Material
	if err := database.DB.First(&m, wo.ProductID).Error; err == nil {
		d.ProductName = m.Name
	}
	return d, nil
}
