package services

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"qm-erp/database"
	"qm-erp/models"

	"gorm.io/gorm"
)

// MaterialQuery 物料列表查询条件。
type MaterialQuery struct {
	Keyword  string
	Category string
	Status   *int
	Page     int
	Size     int
}

// ListMaterials 分页查询物料。
func ListMaterials(q MaterialQuery) ([]models.Material, int64, error) {
	query := materialQuery(q).Order("id DESC")
	return Paginate[models.Material](query, q.Page, q.Size)
}

// AllMaterials 按条件取全部物料（导出用，不分页）。
func AllMaterials(q MaterialQuery) ([]models.Material, error) {
	list := make([]models.Material, 0)
	err := materialQuery(q).Order("id DESC").Find(&list).Error
	return list, err
}

func materialQuery(q MaterialQuery) *gorm.DB {
	query := database.DB.Model(&models.Material{})
	query = FilterLike(query, []string{"code", "name", "variety", "spec"}, q.Keyword)
	query = FilterEq(query, "category", q.Category)
	if q.Status != nil {
		query = query.Where("status = ?", *q.Status)
	}
	return query
}

// GetMaterial 查询单个物料。
func GetMaterial(id uint) (*models.Material, error) {
	var m models.Material
	if err := database.DB.First(&m, id).Error; err != nil {
		return nil, errors.New("物料不存在")
	}
	return &m, nil
}

// MaterialOptions 启用物料下拉项（可按大类过滤）。
func MaterialOptions(category string) ([]IdName, error) {
	list := make([]IdName, 0)
	q := database.DB.Model(&models.Material{}).Where("status = 1")
	if category != "" {
		q = q.Where("category = ?", category)
	}
	err := q.Select("id, name, code, variety").Order("name ASC").Scan(&list).Error
	return list, err
}

// CreateMaterial 新建物料并按规则生成编码。
func CreateMaterial(input *models.Material) error {
	if strings.TrimSpace(input.Code) == "" {
		prefix, ok := materialPrefix[input.Category]
		if !ok {
			return errors.New("物料大类不合法")
		}
		sub := strings.TrimSpace(input.SubCode)
		if sub == "" {
			sub = "00"
		}
		if len(sub) != 2 {
			return errors.New("子类编码必须为 2 位")
		}
		code, err := masterCode(nil, "materials", "code", prefix+sub, 4)
		if err != nil {
			return err
		}
		input.Code = code
	}
	if err := validateMaterial(input); err != nil {
		return err
	}
	if err := checkDuplicateCode(&models.Material{}, "code", input.Code, 0); err != nil {
		return errors.New("物料编码已存在")
	}
	return database.DB.Create(input).Error
}

// UpdateMaterial 更新物料（只覆盖可编辑字段，编码不可改）。
func UpdateMaterial(id uint, input *models.Material) error {
	var m models.Material
	if err := database.DB.First(&m, id).Error; err != nil {
		return errors.New("物料不存在")
	}
	m.Name = input.Name
	m.Category = input.Category
	m.SubCategory = input.SubCategory
	m.Variety = input.Variety
	m.Brand = input.Brand
	m.Spec = input.Spec
	m.BaseUnit = input.BaseUnit
	m.AuxUnit = input.AuxUnit
	m.AuxRatio = input.AuxRatio
	m.ShelfLifeDays = input.ShelfLifeDays
	m.AgingDays = input.AgingDays
	m.StorageCondition = input.StorageCondition
	m.BatchManaged = input.BatchManaged
	m.ExpiryManaged = input.ExpiryManaged
	m.ExecStandard = input.ExecStandard
	m.SCCategory = input.SCCategory
	m.GeoAuth = input.GeoAuth
	m.Status = input.Status
	m.Remark = input.Remark
	if err := validateMaterial(&m); err != nil {
		return err
	}
	return database.DB.Save(&m).Error
}

// DeleteMaterial 删除物料；已被批次/单据引用时拒绝。
func DeleteMaterial(id uint) error {
	var m models.Material
	if err := database.DB.First(&m, id).Error; err != nil {
		return errors.New("物料不存在")
	}
	var refs int64
	if err := database.DB.Model(&models.InventoryBatch{}).Where("material_id = ?", id).Count(&refs).Error; err == nil && refs > 0 {
		return errors.New("物料已被批次引用，不能删除，请改为停用")
	}
	return database.DB.Delete(&m).Error
}

// ToggleMaterialStatus 启用/停用物料。
func ToggleMaterialStatus(id uint, status int) error {
	var m models.Material
	if err := database.DB.First(&m, id).Error; err != nil {
		return errors.New("物料不存在")
	}
	return database.DB.Model(&m).Update("status", status).Error
}

func validateMaterial(m *models.Material) error {
	m.Name = strings.TrimSpace(m.Name)
	m.Category = strings.TrimSpace(m.Category)
	m.BaseUnit = strings.TrimSpace(m.BaseUnit)
	if m.Name == "" {
		return errors.New("物料名称不能为空")
	}
	if _, ok := materialPrefix[m.Category]; !ok {
		return errors.New("物料大类不合法")
	}
	if m.BaseUnit == "" {
		return errors.New("基本计量单位不能为空")
	}
	switch m.Category {
	case models.MaterialCategoryFresh:
		if strings.TrimSpace(m.Variety) == "" {
			return errors.New("鲜果必须填写品种")
		}
	case models.MaterialCategoryFinished:
		if strings.TrimSpace(m.Spec) == "" {
			return errors.New("成品必须填写规格")
		}
		if strings.TrimSpace(m.ExecStandard) == "" {
			return errors.New("成品必须填写执行标准")
		}
		if strings.TrimSpace(m.SCCategory) == "" {
			return errors.New("成品必须填写 SC 许可类别")
		}
	}
	if m.Category == models.MaterialCategoryFinished ||
		m.Category == models.MaterialCategoryPlumBillet ||
		m.Category == models.MaterialCategoryAuxiliary {
		if m.ShelfLifeDays <= 0 {
			return errors.New("成品/梅坯/辅料必须填写保质期")
		}
	}
	if m.AgingDays < 0 || m.ShelfLifeDays < 0 {
		return errors.New("保质期与陈化期不能为负数")
	}
	return nil
}

// ImportMaterials 批量导入物料：整批校验，任一行失败则整批不落库。
func ImportMaterials(rows [][]string, operator uint) (int, []ImportIssue, error) {
	if len(rows) < 2 {
		return 0, nil, errors.New("Excel 至少需要表头与一行数据")
	}
	idx := HeaderIndex(rows[0])
	if _, ok := idx["物料名称"]; !ok {
		return 0, nil, errors.New("模板缺少「物料名称」列")
	}

	issues := make([]ImportIssue, 0)
	items := make([]*models.Material, 0, len(rows)-1)
	for i, row := range rows[1:] {
		rowNo := i + 2
		if strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		shelf, _ := strconv.Atoi(Cell(row, idx, "保质期(天)"))
		aging, _ := strconv.Atoi(Cell(row, idx, "陈化期(天)"))
		item := &models.Material{
			Name:          Cell(row, idx, "物料名称"),
			Category:      Cell(row, idx, "大类"),
			SubCategory:   Cell(row, idx, "子类"),
			Variety:       Cell(row, idx, "品种"),
			Spec:          Cell(row, idx, "规格"),
			BaseUnit:      Cell(row, idx, "基本单位"),
			ShelfLifeDays: shelf,
			AgingDays:     aging,
			ExecStandard:  Cell(row, idx, "执行标准"),
			SCCategory:    Cell(row, idx, "SC类别"),
			Status:        1,
			BatchManaged:  true,
			ExpiryManaged: true,
		}
		if err := validateMaterial(item); err != nil {
			issues = append(issues, ImportIssue{Row: rowNo, Message: err.Error()})
			continue
		}
		items = append(items, item)
	}
	if len(issues) > 0 {
		return 0, issues, nil
	}

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			prefix := materialPrefix[item.Category]
			code, err := masterCode(tx, "materials", "code", prefix+"00", 4)
			if err != nil {
				return err
			}
			item.Code = code
			if err := tx.Create(item).Error; err != nil {
				return fmt.Errorf("写入物料 %s 失败: %w", item.Name, err)
			}
		}
		return nil
	})
	if err != nil {
		return 0, nil, err
	}
	return len(items), nil, nil
}
