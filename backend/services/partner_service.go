package services

import (
	"errors"
	"strings"

	"qm-erp/database"
	"qm-erp/models"

	"gorm.io/gorm"
)

// SupplierQuery 供应商列表条件。
type SupplierQuery struct {
	Keyword    string
	Type       string
	Assessment string
	Status     *int
	Page       int
	Size       int
}

// ListSuppliers 分页查询供应商。
func ListSuppliers(q SupplierQuery) ([]models.Supplier, int64, error) {
	query := database.DB.Model(&models.Supplier{})
	query = FilterLike(query, []string{"code", "name", "phone", "origin"}, q.Keyword)
	query = FilterEq(query, "type", q.Type)
	query = FilterEq(query, "assessment_status", q.Assessment)
	if q.Status != nil {
		query = query.Where("status = ?", *q.Status)
	}
	query = query.Order("id DESC")
	return Paginate[models.Supplier](query, q.Page, q.Size)
}

// GetSupplier 查询单个供应商。
func GetSupplier(id uint) (*models.Supplier, error) {
	var s models.Supplier
	if err := database.DB.First(&s, id).Error; err != nil {
		return nil, errors.New("供应商不存在")
	}
	return &s, nil
}

// SupplierOptions 启用供应商下拉项。
func SupplierOptions(supplierType string) ([]IdName, error) {
	list := make([]IdName, 0)
	q := database.DB.Model(&models.Supplier{}).Where("status = 1")
	if supplierType != "" {
		q = q.Where("type = ?", supplierType)
	}
	err := q.Select("id, name, code").Order("name ASC").Scan(&list).Error
	return list, err
}

// CreateSupplier 新建供应商。
func CreateSupplier(s *models.Supplier) error {
	if strings.TrimSpace(s.Code) == "" {
		code, err := masterCode(nil, "suppliers", "code", "SUP", 4)
		if err != nil {
			return err
		}
		s.Code = code
	}
	if err := validateSupplier(s); err != nil {
		return err
	}
	if err := checkDuplicateCode(&models.Supplier{}, "code", s.Code, 0); err != nil {
		return errors.New("供应商编码已存在")
	}
	return database.DB.Create(s).Error
}

// UpdateSupplier 更新供应商。
func UpdateSupplier(id uint, input *models.Supplier) error {
	var s models.Supplier
	if err := database.DB.First(&s, id).Error; err != nil {
		return errors.New("供应商不存在")
	}
	s.Name = input.Name
	s.Type = input.Type
	s.CreditCode = input.CreditCode
	s.IDCard = input.IDCard
	s.Contact = input.Contact
	s.Phone = input.Phone
	s.Address = input.Address
	s.Origin = input.Origin
	s.Varieties = input.Varieties
	s.SettleType = input.SettleType
	s.SettleDays = input.SettleDays
	s.BankAccount = input.BankAccount
	s.AssessmentStatus = input.AssessmentStatus
	s.Status = input.Status
	s.Remark = input.Remark
	if err := validateSupplier(&s); err != nil {
		return err
	}
	return database.DB.Save(&s).Error
}

// DeleteSupplier 删除供应商；已被收购单引用时拒绝。
func DeleteSupplier(id uint) error {
	var s models.Supplier
	if err := database.DB.First(&s, id).Error; err != nil {
		return errors.New("供应商不存在")
	}
	var refs int64
	if err := database.DB.Model(&models.PurchaseReceipt{}).Where("supplier_id = ?", id).Count(&refs).Error; err == nil && refs > 0 {
		return errors.New("供应商已有收购单，不能删除，请改为停用")
	}
	return database.DB.Delete(&s).Error
}

// ToggleSupplierStatus 启用/停用。
func ToggleSupplierStatus(id uint, status int) error {
	var s models.Supplier
	if err := database.DB.First(&s, id).Error; err != nil {
		return errors.New("供应商不存在")
	}
	return database.DB.Model(&s).Update("status", status).Error
}

func validateSupplier(s *models.Supplier) error {
	s.Name = strings.TrimSpace(s.Name)
	s.Type = strings.TrimSpace(s.Type)
	s.SettleType = strings.TrimSpace(s.SettleType)
	if s.Name == "" {
		return errors.New("供应商名称不能为空")
	}
	switch s.Type {
	case models.SupplierTypeFarmer, models.SupplierTypeCoop, models.SupplierTypeBroker, models.SupplierTypeCompany:
	default:
		return errors.New("供应商类型不合法")
	}
	if s.Type == models.SupplierTypeCompany && strings.TrimSpace(s.CreditCode) == "" {
		return errors.New("企业供应商必须填写统一社会信用代码")
	}
	if s.Type == models.SupplierTypeFarmer || s.Type == models.SupplierTypeCoop {
		if strings.TrimSpace(s.Origin) == "" {
			return errors.New("鲜果供应商必须填写产地")
		}
	}
	switch s.SettleType {
	case models.SettleTypeCash, models.SettleTypeCoop, "账期":
	default:
		return errors.New("结算方式不合法")
	}
	if s.SettleType == "账期" && s.SettleDays <= 0 {
		return errors.New("账期结算必须填写账期天数")
	}
	switch s.AssessmentStatus {
	case models.SupplierAssessmentQualified, models.SupplierAssessmentObserving,
		models.SupplierAssessmentSuspended, models.SupplierAssessmentBlacklist:
	default:
		return errors.New("供应商评估状态不合法")
	}
	if s.Contact == "" || s.Phone == "" || s.Address == "" {
		return errors.New("联系人、电话、地址为进货查验必填项")
	}
	return nil
}

// ImportSuppliers 批量导入供应商。
func ImportSuppliers(rows [][]string) (int, []ImportIssue, error) {
	if len(rows) < 2 {
		return 0, nil, errors.New("Excel 至少需要表头与一行数据")
	}
	idx := HeaderIndex(rows[0])
	if _, ok := idx["名称"]; !ok {
		return 0, nil, errors.New("模板缺少「名称」列")
	}

	issues := make([]ImportIssue, 0)
	items := make([]*models.Supplier, 0, len(rows)-1)
	for i, row := range rows[1:] {
		rowNo := i + 2
		if strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		item := &models.Supplier{
			Name:             Cell(row, idx, "名称"),
			Type:             Cell(row, idx, "类型"),
			Contact:          Cell(row, idx, "联系人"),
			Phone:            Cell(row, idx, "电话"),
			Address:          Cell(row, idx, "地址"),
			Origin:           Cell(row, idx, "产地"),
			Varieties:        Cell(row, idx, "供应品种"),
			SettleType:       Cell(row, idx, "结算方式"),
			AssessmentStatus: Cell(row, idx, "评估状态"),
			Status:           1,
		}
		if err := validateSupplier(item); err != nil {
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
			code, err := masterCode(tx, "suppliers", "code", "SUP", 4)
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

// ==================== 客户 ====================

// CustomerQuery 客户列表条件。
type CustomerQuery struct {
	Keyword string
	Type    string
	Status  *int
	Page    int
	Size    int
}

// ListCustomers 分页查询客户。
func ListCustomers(q CustomerQuery) ([]models.Customer, int64, error) {
	query := database.DB.Model(&models.Customer{})
	query = FilterLike(query, []string{"code", "name", "contact", "destination_country"}, q.Keyword)
	query = FilterEq(query, "type", q.Type)
	if q.Status != nil {
		query = query.Where("status = ?", *q.Status)
	}
	query = query.Order("id DESC")
	return Paginate[models.Customer](query, q.Page, q.Size)
}

// GetCustomer 查询单个客户。
func GetCustomer(id uint) (*models.Customer, error) {
	var c models.Customer
	if err := database.DB.First(&c, id).Error; err != nil {
		return nil, errors.New("客户不存在")
	}
	return &c, nil
}

// CustomerOptions 启用客户下拉项。
func CustomerOptions() ([]IdName, error) {
	list := make([]IdName, 0)
	err := database.DB.Model(&models.Customer{}).Where("status = 1").
		Select("id, name, code").Order("name ASC").Scan(&list).Error
	return list, err
}

// CreateCustomer 新建客户。
func CreateCustomer(c *models.Customer) error {
	if strings.TrimSpace(c.Code) == "" {
		code, err := masterCode(nil, "customers", "code", "CUS", 4)
		if err != nil {
			return err
		}
		c.Code = code
	}
	if err := validateCustomer(c); err != nil {
		return err
	}
	if err := checkDuplicateCode(&models.Customer{}, "code", c.Code, 0); err != nil {
		return errors.New("客户编码已存在")
	}
	return database.DB.Create(c).Error
}

// UpdateCustomer 更新客户。
func UpdateCustomer(id uint, input *models.Customer) error {
	var c models.Customer
	if err := database.DB.First(&c, id).Error; err != nil {
		return errors.New("客户不存在")
	}
	c.Name = input.Name
	c.Type = input.Type
	c.Contact = input.Contact
	c.Phone = input.Phone
	c.Address = input.Address
	c.TradeTerm = input.TradeTerm
	c.DestinationCountry = input.DestinationCountry
	c.Currency = input.Currency
	c.Status = input.Status
	c.Remark = input.Remark
	if err := validateCustomer(&c); err != nil {
		return err
	}
	return database.DB.Save(&c).Error
}

// DeleteCustomer 删除客户；已被销售订单引用时拒绝（I-3 接线后生效）。
func DeleteCustomer(id uint) error {
	var c models.Customer
	if err := database.DB.First(&c, id).Error; err != nil {
		return errors.New("客户不存在")
	}
	return database.DB.Delete(&c).Error
}

func validateCustomer(c *models.Customer) error {
	if strings.TrimSpace(c.Name) == "" {
		return errors.New("客户名称不能为空")
	}
	switch c.Type {
	case "内销经销商", "商超", "电商", "出口贸易商", "直营":
	default:
		return errors.New("客户类型不合法")
	}
	if c.Type == "出口贸易商" {
		if strings.TrimSpace(c.TradeTerm) == "" || strings.TrimSpace(c.DestinationCountry) == "" {
			return errors.New("出口客户必须填写贸易条款与目的国")
		}
	}
	if c.Contact == "" || c.Phone == "" || c.Address == "" {
		return errors.New("联系人、电话、地址为销售记录必填项")
	}
	if strings.TrimSpace(c.Currency) == "" {
		return errors.New("结算币种不能为空")
	}
	return nil
}
