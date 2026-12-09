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

// ==================== 仓库 ====================

// WarehouseQuery 仓库列表条件。
type WarehouseQuery struct {
	Keyword string
	Type    string
	Status  *int
	Page    int
	Size    int
}

// ListWarehouses 分页查询仓库。
func ListWarehouses(q WarehouseQuery) ([]models.Warehouse, int64, error) {
	query := database.DB.Model(&models.Warehouse{})
	query = FilterLike(query, []string{"code", "name", "address"}, q.Keyword)
	query = FilterEq(query, "type", q.Type)
	if q.Status != nil {
		query = query.Where("status = ?", *q.Status)
	}
	query = query.Order("id ASC")
	return Paginate[models.Warehouse](query, q.Page, q.Size)
}

// WarehouseOptions 仓库下拉项。
func WarehouseOptions(warehouseType string) ([]IdName, error) {
	list := make([]IdName, 0)
	q := database.DB.Model(&models.Warehouse{}).Where("status = 1")
	if warehouseType != "" {
		q = q.Where("type = ?", warehouseType)
	}
	err := q.Select("id, name, code").Order("id ASC").Scan(&list).Error
	return list, err
}

// GetWarehouse 查询单个仓库。
func GetWarehouse(id uint) (*models.Warehouse, error) {
	var w models.Warehouse
	if err := database.DB.First(&w, id).Error; err != nil {
		return nil, errors.New("仓库不存在")
	}
	return &w, nil
}

// CreateWarehouse 新建仓库。
func CreateWarehouse(w *models.Warehouse) error {
	if strings.TrimSpace(w.Code) == "" {
		code, err := masterCode(nil, "warehouses", "code", "WH", 2)
		if err != nil {
			return err
		}
		w.Code = code
	}
	if err := validateWarehouse(w); err != nil {
		return err
	}
	if err := checkDuplicateCode(&models.Warehouse{}, "code", w.Code, 0); err != nil {
		return errors.New("仓库编码已存在")
	}
	return database.DB.Create(w).Error
}

// UpdateWarehouse 更新仓库。
func UpdateWarehouse(id uint, input *models.Warehouse) error {
	var w models.Warehouse
	if err := database.DB.First(&w, id).Error; err != nil {
		return errors.New("仓库不存在")
	}
	w.Name = input.Name
	w.Type = input.Type
	w.Address = input.Address
	w.LocationManaged = input.LocationManaged
	w.Status = input.Status
	w.Remark = input.Remark
	if err := validateWarehouse(&w); err != nil {
		return err
	}
	return database.DB.Save(&w).Error
}

// DeleteWarehouse 删除仓库；有库位或库存时拒绝。
func DeleteWarehouse(id uint) error {
	var w models.Warehouse
	if err := database.DB.First(&w, id).Error; err != nil {
		return errors.New("仓库不存在")
	}
	var locations int64
	database.DB.Model(&models.WarehouseLocation{}).Where("warehouse_id = ?", id).Count(&locations)
	var batches int64
	database.DB.Model(&models.InventoryBatch{}).Where("warehouse_id = ?", id).Count(&batches)
	if locations > 0 || batches > 0 {
		return errors.New("仓库下已有库位或库存，不能删除，请改为停用")
	}
	return database.DB.Delete(&w).Error
}

func validateWarehouse(w *models.Warehouse) error {
	w.Name = strings.TrimSpace(w.Name)
	if w.Name == "" {
		return errors.New("仓库名称不能为空")
	}
	switch w.Type {
	case models.WarehouseTypeRaw, models.WarehouseTypeAuxiliary, models.WarehouseTypePlumBillet,
		models.WarehouseTypeFinished, models.WarehouseTypeInspect, models.WarehouseTypeReject,
		models.WarehouseTypeSunDry:
		return nil
	}
	return errors.New("仓库类型不合法")
}

// ==================== 库位 ====================

// ListWarehouseLocations 某仓库下的库位。
func ListWarehouseLocations(warehouseID uint) ([]models.WarehouseLocation, error) {
	list := make([]models.WarehouseLocation, 0)
	q := database.DB.Order("code ASC")
	if warehouseID > 0 {
		q = q.Where("warehouse_id = ?", warehouseID)
	}
	err := q.Find(&list).Error
	return list, err
}

// CreateWarehouseLocation 新建库位。
func CreateWarehouseLocation(l *models.WarehouseLocation) error {
	var w models.Warehouse
	if err := database.DB.First(&w, l.WarehouseID).Error; err != nil {
		return errors.New("仓库不存在")
	}
	if !w.LocationManaged {
		return errors.New("该仓库未启用库位管理")
	}
	l.Code = strings.TrimSpace(l.Code)
	if l.Code == "" {
		return errors.New("库位编码不能为空")
	}
	if len(l.Code) > 30 {
		return errors.New("库位编码不能超过 30 个字符")
	}
	var dup int64
	database.DB.Model(&models.WarehouseLocation{}).
		Where("warehouse_id = ? AND code = ?", l.WarehouseID, l.Code).Count(&dup)
	if dup > 0 {
		return errors.New("同一仓库下库位编码不能重复")
	}
	if strings.TrimSpace(l.Name) == "" {
		l.Name = l.Code
	}
	return database.DB.Create(l).Error
}

// DeleteWarehouseLocation 删除库位；有库存时拒绝。
func DeleteWarehouseLocation(id uint) error {
	var l models.WarehouseLocation
	if err := database.DB.First(&l, id).Error; err != nil {
		return errors.New("库位不存在")
	}
	var refs int64
	database.DB.Model(&models.InventoryBatch{}).Where("location_id = ?", id).Count(&refs)
	if refs > 0 {
		return errors.New("库位已有库存，不能删除")
	}
	return database.DB.Delete(&l).Error
}

// ==================== 腌制池 ====================

// PoolQuery 腌制池列表条件。
type PoolQuery struct {
	Keyword  string
	Workshop string
	Status   string
	Page     int
	Size     int
}

// ListPools 分页查询腌制池。
func ListPools(q PoolQuery) ([]models.Pool, int64, error) {
	query := database.DB.Model(&models.Pool{})
	query = FilterLike(query, []string{"code", "current_pool_batch"}, q.Keyword)
	query = FilterEq(query, "workshop", q.Workshop)
	query = FilterEq(query, "status", q.Status)
	query = query.Order("code ASC")
	return Paginate[models.Pool](query, q.Page, q.Size)
}

// GetPool 查询单个腌制池。
func GetPool(id uint) (*models.Pool, error) {
	var p models.Pool
	if err := database.DB.First(&p, id).Error; err != nil {
		return nil, errors.New("腌制池不存在")
	}
	return &p, nil
}

// PoolOptions 腌制池下拉项（默认只出空闲池）。
func PoolOptions(status string) ([]IdName, error) {
	list := make([]IdName, 0)
	q := database.DB.Model(&models.Pool{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	err := q.Select("id, code as name, code").Order("code ASC").Scan(&list).Error
	return list, err
}

// CreatePool 新建腌制池，池号按「P-区字+库位号-3 位流水」生成。
func CreatePool(p *models.Pool) error {
	p.Zone = strings.ToUpper(strings.TrimSpace(p.Zone))
	p.LocationCode = strings.TrimSpace(p.LocationCode)
	if p.Zone == "" || len(p.Zone) != 1 {
		return errors.New("池区必须是 1 位字母")
	}
	if len(p.LocationCode) != 2 {
		return errors.New("库位编号必须是 2 位数字")
	}
	if p.CapacityKg <= 0 {
		return errors.New("池容量必须大于 0")
	}
	if p.CurrentQtyKg < 0 || p.CurrentQtyKg > p.CapacityKg {
		return errors.New("当前存量必须在 0 到池容量之间")
	}
	if strings.TrimSpace(p.ContainerType) == "" || strings.TrimSpace(p.Workshop) == "" {
		return errors.New("容器类型与所属车间不能为空")
	}
	if strings.TrimSpace(p.Code) == "" {
		prefix := "P-" + p.Zone + p.LocationCode + "-"
		code, err := masterCode(nil, "pools", "code", prefix, 3)
		if err != nil {
			return err
		}
		p.Code = code
	}
	if err := checkDuplicateCode(&models.Pool{}, "code", p.Code, 0); err != nil {
		return errors.New("池号已存在")
	}
	if p.Status == "" {
		p.Status = models.PoolStatusIdle
	}
	if !validPoolStatus(p.Status) {
		return errors.New("池状态不合法")
	}
	return database.DB.Create(p).Error
}

// UpdatePool 更新腌制池（池号不可改）。
func UpdatePool(id uint, input *models.Pool) error {
	var p models.Pool
	if err := database.DB.First(&p, id).Error; err != nil {
		return errors.New("腌制池不存在")
	}
	if input.CapacityKg <= 0 {
		return errors.New("池容量必须大于 0")
	}
	if p.CurrentQtyKg > input.CapacityKg {
		return errors.New("当前存量已超过新容量，不能改小")
	}
	if !validPoolStatus(input.Status) {
		return errors.New("池状态不合法")
	}
	p.CapacityKg = input.CapacityKg
	p.ContainerType = input.ContainerType
	p.Workshop = input.Workshop
	p.Status = input.Status
	p.LastCleanDate = input.LastCleanDate
	p.Remark = input.Remark
	return database.DB.Save(&p).Error
}

// DeletePool 腌制池是编号资产，一律不删除，只允许改成「停用」（PRD 7.2 池台账约束）。
func DeletePool(id uint) error {
	var p models.Pool
	if err := database.DB.First(&p, id).Error; err != nil {
		return errors.New("腌制池不存在")
	}
	return errors.New("池号是编号资产，不能删除；如不再使用请把状态改为「停用」")
}

func validPoolStatus(s string) bool {
	switch s {
	case models.PoolStatusIdle, models.PoolStatusOccupied, models.PoolStatusAbnormal,
		models.PoolStatusToClean, models.PoolStatusCleaning, models.PoolStatusRepair, models.PoolStatusDisabled:
		return true
	}
	return false
}

// PoolStats 池区占用概览。
type PoolStats struct {
	Workshop string `json:"workshop"`
	Total    int64  `json:"total"`
	Idle     int64  `json:"idle"`
	Occupied int64  `json:"occupied"`
	Abnormal int64  `json:"abnormal"`
	Clean    int64  `json:"clean"`
	Disabled int64  `json:"disabled"`
}

// PoolZoneStats 按车间统计池况。
func PoolZoneStats() ([]PoolStats, error) {
	list := make([]PoolStats, 0)
	err := database.DB.Model(&models.Pool{}).
		Select(`workshop,
			count(*) AS total,
			sum(case when status = ? then 1 else 0 end) AS idle,
			sum(case when status = ? then 1 else 0 end) AS occupied,
			sum(case when status = ? then 1 else 0 end) AS abnormal,
			sum(case when status in (?, ?) then 1 else 0 end) AS clean,
			sum(case when status = ? then 1 else 0 end) AS disabled`,
			models.PoolStatusIdle, models.PoolStatusOccupied, models.PoolStatusAbnormal,
			models.PoolStatusToClean, models.PoolStatusCleaning, models.PoolStatusDisabled).
		Group("workshop").Order("workshop ASC").Scan(&list).Error
	return list, err
}

// PoolCapacityLine 池容量校验：装池不得超过容量。
func PoolCapacityLine(p *models.Pool, incoming float64) error {
	if incoming <= 0 {
		return errors.New("装池数量必须大于 0")
	}
	if p.CurrentQtyKg+incoming > p.CapacityKg {
		return fmt.Errorf("超过池容量：当前 %.2f kg + 装入 %.2f kg > 容量 %.2f kg",
			p.CurrentQtyKg, incoming, p.CapacityKg)
	}
	return nil
}

// ImportPools 批量导入腌制池（池区+库位决定池号）。
func ImportPools(rows [][]string) (int, []ImportIssue, error) {
	if len(rows) < 2 {
		return 0, nil, errors.New("Excel 至少需要表头与一行数据")
	}
	idx := HeaderIndex(rows[0])
	if _, ok := idx["池区"]; !ok {
		return 0, nil, errors.New("模板缺少「池区」列")
	}

	issues := make([]ImportIssue, 0)
	items := make([]*models.Pool, 0, len(rows)-1)
	for i, row := range rows[1:] {
		rowNo := i + 2
		if strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		capacity, err := strconv.ParseFloat(Cell(row, idx, "容量(kg)"), 64)
		if err != nil {
			issues = append(issues, ImportIssue{Row: rowNo, Message: "容量(kg)必须是数字"})
			continue
		}
		status := Cell(row, idx, "状态")
		if status == "" {
			status = models.PoolStatusIdle
		}
		item := &models.Pool{
			Zone:          strings.ToUpper(Cell(row, idx, "池区")),
			LocationCode:  Cell(row, idx, "库位编号"),
			ContainerType: Cell(row, idx, "容器类型"),
			Workshop:      Cell(row, idx, "车间"),
			CapacityKg:    capacity,
			Status:        status,
		}
		switch {
		case len(item.Zone) != 1:
			issues = append(issues, ImportIssue{Row: rowNo, Message: "池区必须是 1 位字母"})
		case len(item.LocationCode) != 2:
			issues = append(issues, ImportIssue{Row: rowNo, Message: "库位编号必须是 2 位"})
		case item.CapacityKg <= 0:
			issues = append(issues, ImportIssue{Row: rowNo, Message: "容量必须大于 0"})
		case item.ContainerType == "" || item.Workshop == "":
			issues = append(issues, ImportIssue{Row: rowNo, Message: "容器类型与车间不能为空"})
		case !validPoolStatus(item.Status):
			issues = append(issues, ImportIssue{Row: rowNo, Message: "池状态不合法"})
		default:
			items = append(items, item)
		}
	}
	if len(issues) > 0 {
		return 0, issues, nil
	}

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			prefix := "P-" + item.Zone + item.LocationCode + "-"
			code, err := masterCode(tx, "pools", "code", prefix, 3)
			if err != nil {
				return err
			}
			item.Code = code
			if err := tx.Create(item).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, nil, err
	}
	return len(items), nil, nil
}
