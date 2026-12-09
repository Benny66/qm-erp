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

// masterCode 生成主数据编码：前缀 + 指定位宽流水（在同一前缀内连续）。
//
// 与单据号共用一个思路：查当日/当前最大号 +1，不做独立号段表。主数据量级小，
// 唯一索引兜底即可。
func masterCode(tx *gorm.DB, table, column, prefix string, width int) (string, error) {
	if tx == nil {
		tx = database.DB
	}
	var maxNo string
	if err := tx.Table(table).
		Select(fmt.Sprintf("COALESCE(MAX(%s), '')", column)).
		Where(column+" LIKE ?", prefix+"%").
		Scan(&maxNo).Error; err != nil {
		return "", err
	}
	seq := 0
	if tail := strings.TrimPrefix(maxNo, prefix); tail != "" && tail != maxNo {
		v, err := strconv.Atoi(tail)
		if err != nil {
			return "", fmt.Errorf("编码 %q 的流水段不是数字: %w", maxNo, err)
		}
		seq = v
	}
	return fmt.Sprintf("%s%0*d", prefix, width, seq+1), nil
}

// materialPrefix 物料大类 → 编码前缀（PRD 7.2）。
var materialPrefix = map[string]string{
	models.MaterialCategoryFresh:      "FG",
	models.MaterialCategoryPlumBillet: "MP",
	models.MaterialCategoryWIP:        "WIP",
	models.MaterialCategoryFinished:   "CP",
	models.MaterialCategoryAuxiliary:  "AU",
	models.MaterialCategoryAdditive:   "AD",
	models.MaterialCategoryPackaging:  "PK",
	models.MaterialCategoryByproduct:  "BP",
	models.MaterialCategoryOther:      "OT",
}

// normalizeDate 归一到当天零点（价格表、批次日期比较统一口径）。
func normalizeDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// money 保留两位小数（金额、单价统一出口）。
func money(v float64) float64 {
	if v >= 0 {
		return float64(int64(v*100+0.5)) / 100
	}
	return float64(int64(v*100-0.5)) / 100
}

// checkDuplicateCode 校验编码唯一（排除自身）。
func checkDuplicateCode(model any, column, value string, excludeID uint) error {
	var count int64
	q := database.DB.Model(model).Where(column+" = ?", value)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	if err := q.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("编码已存在")
	}
	return nil
}

// IdName 通用下拉项。
type IdName struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
	// Variety 仅物料选项使用：移动端开单要按品种取价，不该为一个字段再查一次详情。
	Variety string `json:"variety,omitempty"`
}
