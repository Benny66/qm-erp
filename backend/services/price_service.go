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

// PriceQuery 价格表列表条件。
type PriceQuery struct {
	Keyword string
	Status  string
	Page    int
	Size    int
}

// PriceDetail 价格表头 + 明细。
type PriceDetail struct {
	models.PurchasePrice
	Items []models.PurchasePriceItem `json:"items"`
}

// ListPurchasePrices 分页查询价格表头。
func ListPurchasePrices(q PriceQuery) ([]models.PurchasePrice, int64, error) {
	query := database.DB.Model(&models.PurchasePrice{})
	query = FilterLike(query, []string{"code", "remark"}, q.Keyword)
	query = FilterEq(query, "status", q.Status)
	query = query.Order("effective_date DESC, id DESC")
	return Paginate[models.PurchasePrice](query, q.Page, q.Size)
}

// GetPurchasePrice 查询价格表及明细。
func GetPurchasePrice(id uint) (*PriceDetail, error) {
	var head models.PurchasePrice
	if err := database.DB.First(&head, id).Error; err != nil {
		return nil, errors.New("价格表不存在")
	}
	items := make([]models.PurchasePriceItem, 0)
	if err := database.DB.Where("price_id = ?", id).Order("id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return &PriceDetail{PurchasePrice: head, Items: items}, nil
}

// PriceInput 新建/修改价格表的入参。
type PriceInput struct {
	EffectiveDate time.Time                  `json:"effective_date"`
	Remark        string                     `json:"remark"`
	Items         []models.PurchasePriceItem `json:"items"`
}

// CreatePurchasePrice 新建价格表（草稿）。
func CreatePurchasePrice(input PriceInput, operator uint) (*models.PurchasePrice, error) {
	if err := validatePriceInput(&input); err != nil {
		return nil, err
	}
	code, err := masterCode(nil, "purchase_prices", "code", "PP", 4)
	if err != nil {
		return nil, err
	}
	head := &models.PurchasePrice{
		Code:          code,
		EffectiveDate: normalizeDate(input.EffectiveDate),
		Status:        models.PriceStatusDraft,
		Remark:        input.Remark,
		CreatedBy:     operator,
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(head).Error; err != nil {
			return err
		}
		for i := range input.Items {
			item := input.Items[i]
			item.ID = 0
			item.PriceID = head.ID
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return head, nil
}

// UpdatePurchasePrice 修改草稿价格表（整单替换明细）。
func UpdatePurchasePrice(id uint, input PriceInput) error {
	var head models.PurchasePrice
	if err := database.DB.First(&head, id).Error; err != nil {
		return errors.New("价格表不存在")
	}
	if head.Status != models.PriceStatusDraft {
		return errors.New("只有草稿状态的价格表可以修改")
	}
	if err := validatePriceInput(&input); err != nil {
		return err
	}
	return database.DB.Transaction(func(tx *gorm.DB) error {
		head.EffectiveDate = normalizeDate(input.EffectiveDate)
		head.Remark = input.Remark
		if err := tx.Save(&head).Error; err != nil {
			return err
		}
		if err := tx.Where("price_id = ?", head.ID).Delete(&models.PurchasePriceItem{}).Error; err != nil {
			return err
		}
		for i := range input.Items {
			item := input.Items[i]
			item.ID = 0
			item.PriceID = head.ID
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// DeletePurchasePrice 删除价格表；已生效的不能删。
func DeletePurchasePrice(id uint) error {
	var head models.PurchasePrice
	if err := database.DB.First(&head, id).Error; err != nil {
		return errors.New("价格表不存在")
	}
	if head.Status == models.PriceStatusEffective {
		return errors.New("已生效的价格表不能删除，请作废")
	}
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("price_id = ?", id).Delete(&models.PurchasePriceItem{}).Error; err != nil {
			return err
		}
		return tx.Delete(&head).Error
	})
}

// SubmitPurchasePrice 提交审核：草稿 → 待审核。
func SubmitPurchasePrice(id uint) error {
	var head models.PurchasePrice
	if err := database.DB.First(&head, id).Error; err != nil {
		return errors.New("价格表不存在")
	}
	if head.Status != models.PriceStatusDraft {
		return errors.New("只有草稿状态可以提交审核")
	}
	return database.DB.Model(&head).Update("status", models.PriceStatusPending).Error
}

// ApprovePurchasePrice 审核通过（兼容旧调用，默认非超管）。
func ApprovePurchasePrice(id, auditor uint) error {
	return ApprovePurchasePriceAs(id, auditor, false)
}

// ApprovePurchasePriceAs 审核通过：待审核 → 已生效，并作废旧生效价。
// 审核人不能是制单人（超管除外），确保定价与审核分离。
func ApprovePurchasePriceAs(id, auditor uint, isAdmin bool) error {
	var head models.PurchasePrice
	if err := database.DB.First(&head, id).Error; err != nil {
		return errors.New("价格表不存在")
	}
	if head.Status != models.PriceStatusPending {
		return errors.New("只有待审核状态可以审批")
	}
	if head.CreatedBy == auditor && !isAdmin {
		return errors.New("制单人与审核人不能是同一人（超管除外）")
	}
	items := make([]models.PurchasePriceItem, 0)
	database.DB.Where("price_id = ?", id).Find(&items)

	return database.DB.Transaction(func(tx *gorm.DB) error {
		for _, it := range items {
			var oldIDs []uint
			tx.Table("purchase_price_items AS i").
				Joins("JOIN purchase_prices AS p ON p.id = i.price_id").
				Where("p.status = ? AND p.id <> ? AND i.variety = ? AND i.grade = ?",
					models.PriceStatusEffective, id, it.Variety, it.Grade).
				Pluck("p.id", &oldIDs)
			if len(oldIDs) > 0 {
				if err := tx.Model(&models.PurchasePrice{}).Where("id IN ?", oldIDs).
					Update("status", models.PriceStatusVoid).Error; err != nil {
					return err
				}
			}
		}
		now := time.Now()
		return tx.Model(&head).Updates(map[string]any{
			"status":     models.PriceStatusEffective,
			"audited_by": auditor,
			"audited_at": &now,
		}).Error
	})
}

// VoidPurchasePrice 作废价格表。
func VoidPurchasePrice(id uint) error {
	var head models.PurchasePrice
	if err := database.DB.First(&head, id).Error; err != nil {
		return errors.New("价格表不存在")
	}
	if head.Status == models.PriceStatusVoid {
		return errors.New("价格表已失效")
	}
	return database.DB.Model(&head).Update("status", models.PriceStatusVoid).Error
}

func validatePriceInput(input *PriceInput) error {
	if input.EffectiveDate.IsZero() {
		return errors.New("生效日期不能为空")
	}
	if len(input.Items) == 0 {
		return errors.New("价格表至少需要一行明细")
	}
	seen := make(map[string]bool, len(input.Items))
	for i := range input.Items {
		it := &input.Items[i]
		it.Variety = strings.TrimSpace(it.Variety)
		if it.Variety == "" {
			return fmt.Errorf("第 %d 行：品种不能为空", i+1)
		}
		if !validGrade(it.Grade) {
			return fmt.Errorf("第 %d 行：等级不合法", i+1)
		}
		if it.UnitPrice <= 0 {
			return fmt.Errorf("第 %d 行：单价必须大于 0", i+1)
		}
		it.UnitPrice = money(it.UnitPrice)
		if it.DeviationThreshold <= 0 {
			it.DeviationThreshold = 10
		}
		key := it.Variety + "|" + it.Grade
		if seen[key] {
			return fmt.Errorf("第 %d 行：同一品种同一等级只能有一条价格", i+1)
		}
		seen[key] = true
	}
	return nil
}

// validGrade 收购等级：特级/一级/二级/统果。
func validGrade(g string) bool {
	switch g {
	case models.GradeSpecial, models.GradeFirst, models.GradeSecond, models.GradeBulk:
		return true
	}
	return false
}

// PriceQuote 收购开单取价结果。
type PriceQuote struct {
	UnitPrice       float64 `json:"unit_price"`
	Source          string  `json:"price_source"`    // 价格库 / 手工
	DeviationRatio  float64 `json:"deviation_ratio"` // 手工价相对价格库的偏离百分比
	PendingApproval bool    `json:"price_pending_approval"`
	PriceID         uint    `json:"price_id"`
}

// ResolvePrice 收购取价：手工价优先，价格库兜底；偏离超阈值标记待审批。
func ResolvePrice(variety, grade string, at time.Time, manual float64, threshold float64) (*PriceQuote, error) {
	ref, priceID, refThreshold, err := effectivePrice(variety, grade, at)
	if threshold <= 0 {
		threshold = refThreshold
	}
	if threshold <= 0 {
		threshold = 10
	}
	if manual > 0 {
		q := &PriceQuote{UnitPrice: money(manual), Source: "手工", PriceID: priceID}
		if err == nil && ref > 0 {
			q.DeviationRatio = math.Round((manual-ref)/ref*100*100) / 100
			q.PendingApproval = math.Abs(q.DeviationRatio) > threshold
		} else {
			// 价格库无参照价时，手工价一律待审批。
			q.PendingApproval = true
		}
		return q, nil
	}
	if err != nil {
		return nil, errors.New("该品种等级无有效收购价，请手工录入价格并提交审批")
	}
	return &PriceQuote{UnitPrice: money(ref), Source: "价格库", PriceID: priceID}, nil
}

func effectivePrice(variety, grade string, at time.Time) (float64, uint, float64, error) {
	price, id, threshold, err := effectivePriceExact(variety, grade, at)
	if err == nil {
		return price, id, threshold, nil
	}
	// 统果回落：分等级无价时用统果价兜底（PRD 7.5 取价规则）。
	if grade != models.GradeBulk {
		return effectivePriceExact(variety, models.GradeBulk, at)
	}
	return 0, 0, 0, err
}

func effectivePriceExact(variety, grade string, at time.Time) (float64, uint, float64, error) {
	var row struct {
		PriceID   uint
		UnitPrice float64
		Threshold float64
	}
	err := database.DB.Table("purchase_price_items AS i").
		Select("p.id AS price_id, i.unit_price, i.deviation_threshold AS threshold").
		Joins("JOIN purchase_prices AS p ON p.id = i.price_id").
		Where("p.status = ? AND DATE(p.effective_date) <= DATE(?) AND i.variety = ? AND i.grade = ?",
			models.PriceStatusEffective, normalizeDate(at).Format("2006-01-02"), variety, grade).
		Order("p.effective_date DESC, p.id DESC").Limit(1).Scan(&row).Error
	if err != nil {
		return 0, 0, 0, err
	}
	if row.PriceID == 0 {
		return 0, 0, 0, errors.New("无有效价格")
	}
	return row.UnitPrice, row.PriceID, row.Threshold, nil
}
