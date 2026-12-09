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

// BatchMappingQuery 历史批次映射查询条件。
type BatchMappingQuery struct {
	Keyword    string
	MaterialID uint
	Page       int
	Size       int
}

// ListBatchMappings 分页查询历史批次映射。
func ListBatchMappings(q BatchMappingQuery) ([]models.BatchMapping, int64, error) {
	query := database.DB.Model(&models.BatchMapping{})
	query = FilterLike(query, []string{"old_batch_no", "new_batch_no"}, q.Keyword)
	if q.MaterialID > 0 {
		query = query.Where("material_id = ?", q.MaterialID)
	}
	query = query.Order("id DESC")
	return Paginate[models.BatchMapping](query, q.Page, q.Size)
}

// ResolveBatchMapping 按旧批次号查新批次号（追溯查询入口）。
func ResolveBatchMapping(oldBatchNo string) (*models.BatchMapping, error) {
	var m models.BatchMapping
	if err := database.DB.Where("old_batch_no = ?", strings.TrimSpace(oldBatchNo)).
		First(&m).Error; err != nil {
		return nil, errors.New("未找到该旧批次号的映射")
	}
	return &m, nil
}

// CreateBatchMapping 新建历史批次映射。
func CreateBatchMapping(m *models.BatchMapping) error {
	if err := validateBatchMapping(m, 0); err != nil {
		return err
	}
	return database.DB.Create(m).Error
}

// UpdateBatchMapping 修改映射。
func UpdateBatchMapping(id uint, input *models.BatchMapping) error {
	var m models.BatchMapping
	if err := database.DB.First(&m, id).Error; err != nil {
		return errors.New("批次映射不存在")
	}
	m.OldBatchNo = input.OldBatchNo
	m.NewBatchNo = input.NewBatchNo
	m.MaterialID = input.MaterialID
	m.Qty = input.Qty
	m.ProductionDate = input.ProductionDate
	m.ExpiryDate = input.ExpiryDate
	m.Source = input.Source
	if err := validateBatchMapping(&m, id); err != nil {
		return err
	}
	return database.DB.Save(&m).Error
}

// DeleteBatchMapping 删除映射。
func DeleteBatchMapping(id uint) error {
	var m models.BatchMapping
	if err := database.DB.First(&m, id).Error; err != nil {
		return errors.New("批次映射不存在")
	}
	return database.DB.Delete(&m).Error
}

func validateBatchMapping(m *models.BatchMapping, excludeID uint) error {
	m.OldBatchNo = strings.TrimSpace(m.OldBatchNo)
	m.NewBatchNo = strings.TrimSpace(m.NewBatchNo)
	m.Source = strings.TrimSpace(m.Source)
	if m.OldBatchNo == "" || m.NewBatchNo == "" {
		return errors.New("旧批次号与新批次号都不能为空")
	}
	if m.OldBatchNo == m.NewBatchNo {
		return errors.New("旧批次号与新批次号不能相同")
	}
	if m.MaterialID == 0 {
		return errors.New("必须指定物料")
	}
	var material models.Material
	if err := database.DB.First(&material, m.MaterialID).Error; err != nil {
		return errors.New("物料不存在")
	}
	if m.Qty < 0 {
		return errors.New("数量不能为负数")
	}
	if m.ProductionDate != nil && m.ExpiryDate != nil && m.ExpiryDate.Before(*m.ProductionDate) {
		return errors.New("有效期不能早于生产日期")
	}
	var dup int64
	q := database.DB.Model(&models.BatchMapping{}).
		Where("old_batch_no = ? AND material_id = ?", m.OldBatchNo, m.MaterialID)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	q.Count(&dup)
	if dup > 0 {
		return errors.New("同一物料下旧批次号不能重复映射")
	}
	return nil
}

// ImportBatchMappings 批量导入历史批次映射（物料按编码识别）。
func ImportBatchMappings(rows [][]string, operator uint) (int, []ImportIssue, error) {
	if len(rows) < 2 {
		return 0, nil, errors.New("Excel 至少需要表头与一行数据")
	}
	idx := HeaderIndex(rows[0])
	if _, ok := idx["旧批次号"]; !ok {
		return 0, nil, errors.New("模板缺少「旧批次号」列")
	}

	issues := make([]ImportIssue, 0)
	items := make([]*models.BatchMapping, 0, len(rows)-1)
	seen := make(map[string]bool)
	for i, row := range rows[1:] {
		rowNo := i + 2
		if strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		materialCode := Cell(row, idx, "物料编码")
		var material models.Material
		if err := database.DB.Where("code = ?", materialCode).First(&material).Error; err != nil {
			issues = append(issues, ImportIssue{Row: rowNo, Message: fmt.Sprintf("物料编码 %s 不存在", materialCode)})
			continue
		}
		qty, _ := strconv.ParseFloat(Cell(row, idx, "数量"), 64)
		item := &models.BatchMapping{
			OldBatchNo: Cell(row, idx, "旧批次号"),
			NewBatchNo: Cell(row, idx, "新批次号"),
			MaterialID: material.ID,
			Qty:        qty,
			Source:     Cell(row, idx, "来源"),
			ImportedBy: operator,
		}
		if d := Cell(row, idx, "生产日期"); d != "" {
			if t, err := parseDate(d); err == nil {
				item.ProductionDate = &t
			} else {
				issues = append(issues, ImportIssue{Row: rowNo, Message: "生产日期格式应为 YYYY-MM-DD"})
				continue
			}
		}
		if d := Cell(row, idx, "有效期至"); d != "" {
			if t, err := parseDate(d); err == nil {
				item.ExpiryDate = &t
			} else {
				issues = append(issues, ImportIssue{Row: rowNo, Message: "有效期格式应为 YYYY-MM-DD"})
				continue
			}
		}
		if err := validateBatchMapping(item, 0); err != nil {
			issues = append(issues, ImportIssue{Row: rowNo, Message: err.Error()})
			continue
		}
		key := item.OldBatchNo + "|" + strconv.FormatUint(uint64(item.MaterialID), 10)
		if seen[key] {
			issues = append(issues, ImportIssue{Row: rowNo, Message: "文件内旧批次号重复"})
			continue
		}
		seen[key] = true
		items = append(items, item)
	}
	if len(issues) > 0 {
		return 0, issues, nil
	}

	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			if err := tx.Create(item).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return 0, nil, err
	}
	return len(items), nil, nil
}

// parseDate 解析常见日期写法。
func parseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02", "2006/01/02", "2006.01.02", "2006-01-02 15:04:05"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("日期格式不支持")
}
