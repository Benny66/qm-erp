package database

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"qm-erp/config"
	"qm-erp/models"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库实例
var DB *gorm.DB

// Init 初始化数据库连接并自动迁移建表
func Init() {
	var err error

	dbType := config.GlobalConfig.Database.Type

	switch dbType {
	case "mysql":
		dsn := config.GlobalConfig.Database.MySQL.DSN()
		log.Printf("连接 MySQL 数据库: %s@%s/%s", config.GlobalConfig.Database.MySQL.Username,
			config.GlobalConfig.Database.MySQL.Host, config.GlobalConfig.Database.MySQL.Database)
		DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if err != nil {
			log.Fatalf("MySQL 连接失败: %v\n请检查 config.yaml 中的 mysql 配置", err)
		}
		log.Println("MySQL 数据库连接成功")

	default: // sqlite
		dsn := config.GlobalConfig.Database.SQLite.DSN
		dir := filepath.Dir(dsn)
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("无法创建数据库目录 %s: %v", dir, err)
		}

		DB, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if err != nil {
			log.Fatalf("SQLite 连接失败: %v", err)
		}

		// 启用WAL模式提升SQLite并发性能
		if err := DB.Exec("PRAGMA journal_mode=WAL;").Error; err != nil {
			log.Printf("警告: 无法启用WAL模式（目录可能只读），使用默认journal模式: %v", err)
		}
		DB.Exec("PRAGMA foreign_keys=ON;")
		log.Println("SQLite 数据库连接成功")
	}

	// 临时关闭外键约束（仅 SQLite 需要），避免 AutoMigrate 重建表时外键校验失败
	if dbType == "sqlite" {
		DB.Exec("PRAGMA foreign_keys=OFF;")
	}

	// 自动迁移建表（系统管理五件套相关表）
	err = DB.AutoMigrate(
		// 【gen:migrate】
		&models.User{},
		&models.Role{},
		&models.UserRole{},
		&models.Permission{},
		&models.RolePermission{},
		&models.DictType{},
		&models.DictItem{},
		&models.OperationLog{},
		&models.LoginLog{},
		&models.SystemSetting{},
		// 数据权限基座：这三张表不内嵌 BaseModel 的也要显式列出，
		// 模型完整性护栏只校验「内嵌 BaseModel 的必须注册」，漏项不会红。
		&models.Department{},
		&models.DataScopeRule{},
		&models.DataScopeRuleDepartment{},
		&models.DataScopeRuleWarehouse{},
		&models.Attachment{},
		&models.AuditChange{},
		// ===== I-1 基础资料 =====
		&models.Material{},
		&models.Supplier{},
		&models.SupplierEvaluation{},
		&models.Customer{},
		&models.Warehouse{},
		&models.WarehouseLocation{},
		&models.Pool{},
		&models.PurchasePrice{},
		&models.PurchasePriceItem{},
		&models.ProcessTemplate{},
		&models.ProcessStep{},
		&models.ProcessParam{},
		&models.BatchMapping{},
		// ===== I-1 收购与库存 =====
		&models.PurchaseReceipt{},
		&models.Settlement{},
		&models.SettlementItem{},
		&models.InventoryBatch{},
		&models.InventoryTxn{},
		&models.BatchRelation{},
		&models.InventoryCheck{},
		&models.InventoryCheckItem{},
		// ===== I-2 池、生产、质检、入库 =====
		&models.PoolBatch{},
		&models.PoolBatchSource{},
		&models.PoolOperation{},
		&models.PoolAbnormal{},
		&models.PoolOutbound{},
		&models.Recipe{},
		&models.RecipeItem{},
		&models.ProductionOrder{},
		&models.MaterialIssue{},
		&models.MaterialIssueItem{},
		&models.WorkReport{},
		&models.QcItem{},
		&models.QcScheme{},
		&models.QcSchemeItem{},
		&models.QcInspection{},
		&models.QcInspectionValue{},
		&models.Nonconformity{},
		&models.InboundOrder{},
		&models.InboundOrderItem{},
	)
	if err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 迁移完成后重新开启外键约束（仅 SQLite）
	if dbType == "sqlite" {
		DB.Exec("PRAGMA foreign_keys=ON;")
	}

	log.Printf("数据库初始化成功，所有表已自动创建（类型: %s）", dbType)

	// 初始化基础数据
	initBaseData()
}

// initBaseData 初始化基础数据（管理员账号、默认角色、权限、字典）
func initBaseData() {
	// 创建默认角色
	var roleCount int64
	DB.Model(&models.Role{}).Count(&roleCount)
	if roleCount == 0 {
		roles := []models.Role{
			{Name: "超级管理员", Code: "admin", Description: "系统超级管理员，拥有所有权限", Status: 1},
			{Name: "普通用户", Code: "user", Description: "普通用户，只读权限", Status: 1},
		}
		DB.Create(&roles)
	}

	// 创建默认管理员用户
	var userCount int64
	DB.Model(&models.User{}).Count(&userCount)
	if userCount == 0 {
		hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		adminUser := models.User{
			Username: "admin",
			Password: string(hash),
			RealName: "系统管理员",
			Email:    "admin@company.com",
			Phone:    "13800138000",
			Status:   1,
			IsAdmin:  true,
		}
		DB.Create(&adminUser)

		// 绑定管理员角色
		var adminRole models.Role
		DB.Where("code = ?", "admin").First(&adminRole)
		if adminRole.ID > 0 {
			DB.Create(&models.UserRole{UserID: adminUser.ID, RoleID: adminRole.ID})
		}
	}

	// 创建默认权限（系统管理相关 + 各业务模块）
	// 下方权限声明块内的锚点是 make gen 注入新模块权限码的位置，同时也是 guard
	// 「权限码必须注册进 initBaseData」的提取范围起点，不要删除或改名。
	permissions := []models.Permission{
		// 【gen:permissions】
		// ===== I-1 基础资料 =====
		{Name: "物料查看", Code: "materials:view", Type: "api", Status: 1},
		{Name: "物料新增", Code: "materials:create", Type: "api", Status: 1},
		{Name: "物料编辑", Code: "materials:edit", Type: "api", Status: 1},
		{Name: "物料删除", Code: "materials:delete", Type: "api", Status: 1},
		{Name: "供应商查看", Code: "suppliers:view", Type: "api", Status: 1},
		{Name: "供应商新增", Code: "suppliers:create", Type: "api", Status: 1},
		{Name: "供应商编辑", Code: "suppliers:edit", Type: "api", Status: 1},
		{Name: "供应商删除", Code: "suppliers:delete", Type: "api", Status: 1},
		{Name: "客户查看", Code: "customers:view", Type: "api", Status: 1},
		{Name: "客户新增", Code: "customers:create", Type: "api", Status: 1},
		{Name: "客户编辑", Code: "customers:edit", Type: "api", Status: 1},
		{Name: "客户删除", Code: "customers:delete", Type: "api", Status: 1},
		{Name: "仓库查看", Code: "warehouses:view", Type: "api", Status: 1},
		{Name: "仓库新增", Code: "warehouses:create", Type: "api", Status: 1},
		{Name: "仓库编辑", Code: "warehouses:edit", Type: "api", Status: 1},
		{Name: "仓库删除", Code: "warehouses:delete", Type: "api", Status: 1},
		{Name: "池罐查看", Code: "pools:view", Type: "api", Status: 1},
		{Name: "池罐新增", Code: "pools:create", Type: "api", Status: 1},
		{Name: "池罐编辑", Code: "pools:edit", Type: "api", Status: 1},
		{Name: "池罐删除", Code: "pools:delete", Type: "api", Status: 1},
		{Name: "价格表查看", Code: "purchase_prices:view", Type: "api", Status: 1},
		{Name: "价格表新增", Code: "purchase_prices:create", Type: "api", Status: 1},
		{Name: "价格表编辑", Code: "purchase_prices:edit", Type: "api", Status: 1},
		{Name: "价格表审核", Code: "purchase_prices:audit", Type: "api", Status: 1},
		{Name: "价格表删除", Code: "purchase_prices:delete", Type: "api", Status: 1},
		{Name: "工序模板查看", Code: "process_templates:view", Type: "api", Status: 1},
		{Name: "工序模板新增", Code: "process_templates:create", Type: "api", Status: 1},
		{Name: "工序模板编辑", Code: "process_templates:edit", Type: "api", Status: 1},
		{Name: "工序模板删除", Code: "process_templates:delete", Type: "api", Status: 1},
		{Name: "历史批次查看", Code: "batch_mappings:view", Type: "api", Status: 1},
		{Name: "历史批次导入", Code: "batch_mappings:create", Type: "api", Status: 1},
		// ===== I-1 鲜果收购 =====
		{Name: "收购单查看", Code: "purchase_receipts:view", Type: "api", Status: 1},
		{Name: "收购单开单", Code: "purchase_receipts:create", Type: "api", Status: 1},
		{Name: "收购单修改", Code: "purchase_receipts:edit", Type: "api", Status: 1},
		{Name: "收购单审核", Code: "purchase_receipts:audit", Type: "api", Status: 1},
		{Name: "收购单作废", Code: "purchase_receipts:void", Type: "api", Status: 1},
		{Name: "收购单导出", Code: "purchase_receipts:export", Type: "api", Status: 1},
		{Name: "收购单结算", Code: "purchase_receipts:settle", Type: "api", Status: 1},
		{Name: "结算单查看", Code: "settlements:view", Type: "api", Status: 1},
		{Name: "结算单新增", Code: "settlements:create", Type: "api", Status: 1},
		{Name: "结算单付款", Code: "settlements:pay", Type: "api", Status: 1},
		{Name: "结算单审核", Code: "settlements:audit", Type: "api", Status: 1},
		{Name: "报表查看", Code: "reports:view", Type: "api", Status: 1},
		// ===== I-1 批次库存 =====
		{Name: "库存查看", Code: "inventory:view", Type: "api", Status: 1},
		{Name: "库存冻结", Code: "inventory:freeze", Type: "api", Status: 1},
		{Name: "库存盘点", Code: "inventory:check", Type: "api", Status: 1},
		{Name: "库存导入", Code: "inventory:import", Type: "api", Status: 1},
		{Name: "库存导出", Code: "inventory:export", Type: "api", Status: 1},
		// ===== I-1 审计与导出授权 =====
		{Name: "审计查看", Code: "audit:view", Type: "api", Status: 1},
		{Name: "审计导出", Code: "audit:export", Type: "api", Status: 1},
		{Name: "导出供应商", Code: "exports:supplier", Type: "api", Status: 1},
		{Name: "导出客户", Code: "exports:customer", Type: "api", Status: 1},
		// ===== I-2 池、生产、质检、库存 =====
		{Name: "入池与池内作业", Code: "pools:edit", Type: "api", Status: 1},
		{Name: "池异常审批", Code: "pools:approve", Type: "api", Status: 1},
		{Name: "生产工单查看", Code: "production_orders:view", Type: "api", Status: 1},
		{Name: "生产工单新建", Code: "production_orders:create", Type: "api", Status: 1},
		{Name: "生产工单编辑/下达", Code: "production_orders:edit", Type: "api", Status: 1},
		{Name: "生产领料发料", Code: "production_orders:issue", Type: "api", Status: 1},
		{Name: "工序报工", Code: "production_orders:report", Type: "api", Status: 1},
		{Name: "工单审批", Code: "production_orders:approve", Type: "api", Status: 1},
		{Name: "配方查看", Code: "recipes:view", Type: "api", Status: 1},
		{Name: "配方新建", Code: "recipes:create", Type: "api", Status: 1},
		{Name: "配方编辑", Code: "recipes:edit", Type: "api", Status: 1},
		{Name: "配方审批", Code: "recipes:approve", Type: "api", Status: 1},
		{Name: "检验项目查看", Code: "qc_items:view", Type: "api", Status: 1},
		{Name: "检验项目维护", Code: "qc_items:edit", Type: "api", Status: 1},
		{Name: "检验方案查看", Code: "qc_schemes:view", Type: "api", Status: 1},
		{Name: "检验方案维护", Code: "qc_schemes:edit", Type: "api", Status: 1},
		{Name: "检验方案审批", Code: "qc_schemes:approve", Type: "api", Status: 1},
		{Name: "检验单查看", Code: "qc_inspections:view", Type: "api", Status: 1},
		{Name: "检验单新建", Code: "qc_inspections:create", Type: "api", Status: 1},
		{Name: "检验单编辑", Code: "qc_inspections:edit", Type: "api", Status: 1},
		{Name: "检验单审核", Code: "qc_inspections:approve", Type: "api", Status: 1},
		{Name: "不合格处置查看", Code: "nonconformities:view", Type: "api", Status: 1},
		{Name: "不合格处置新建", Code: "nonconformities:create", Type: "api", Status: 1},
		{Name: "不合格处置编辑", Code: "nonconformities:edit", Type: "api", Status: 1},
		{Name: "不合格处置审批", Code: "nonconformities:approve", Type: "api", Status: 1},
		{Name: "入库单查看", Code: "inbound_orders:view", Type: "api", Status: 1},
		{Name: "入库单新建", Code: "inbound_orders:create", Type: "api", Status: 1},
		{Name: "入库单编辑", Code: "inbound_orders:edit", Type: "api", Status: 1},
		{Name: "陈化期出库放行", Code: "inventory:outbound_override", Type: "api", Status: 1},
		// 用户管理权限
		{Name: "查看用户", Code: "users:view", Type: "api", Sort: 1, Status: 1},
		{Name: "创建用户", Code: "users:create", Type: "api", Sort: 2, Status: 1},
		{Name: "编辑用户", Code: "users:edit", Type: "api", Sort: 3, Status: 1},
		{Name: "删除用户", Code: "users:delete", Type: "api", Sort: 4, Status: 1},
		// 角色管理权限
		{Name: "查看角色", Code: "roles:view", Type: "api", Sort: 5, Status: 1},
		{Name: "创建角色", Code: "roles:create", Type: "api", Sort: 6, Status: 1},
		{Name: "编辑角色", Code: "roles:edit", Type: "api", Sort: 7, Status: 1},
		{Name: "删除角色", Code: "roles:delete", Type: "api", Sort: 8, Status: 1},
		// 权限管理权限
		{Name: "查看权限", Code: "permissions:view", Type: "api", Sort: 9, Status: 1},
		{Name: "创建权限", Code: "permissions:create", Type: "api", Sort: 10, Status: 1},
		{Name: "编辑权限", Code: "permissions:edit", Type: "api", Sort: 11, Status: 1},
		{Name: "删除权限", Code: "permissions:delete", Type: "api", Sort: 12, Status: 1},
		// 字典权限
		{Name: "查看字典", Code: "dict:view", Type: "api", Sort: 13, Status: 1},
		{Name: "创建字典", Code: "dict:create", Type: "api", Sort: 14, Status: 1},
		{Name: "编辑字典", Code: "dict:edit", Type: "api", Sort: 15, Status: 1},
		{Name: "删除字典", Code: "dict:delete", Type: "api", Sort: 16, Status: 1},
		// 日志权限
		{Name: "查看日志", Code: "logs:view", Type: "api", Sort: 17, Status: 1},
		// 部门管理权限
		// Sort 不写死：syncPermissions 按表内最大值递增，写死会与存量排序值撞车。
		{Name: "部门查看", Code: "departments:view", Type: "api", Status: 1},
		{Name: "部门新增", Code: "departments:create", Type: "api", Status: 1},
		{Name: "部门编辑", Code: "departments:edit", Type: "api", Status: 1},
		{Name: "部门删除", Code: "departments:delete", Type: "api", Status: 1},
		// 演示模式配置：只给超级管理员（普通 user 角色的 :view 批量授权会显式排除）
		{Name: "演示配置查看", Code: "demo_config:view", Type: "api", Status: 1},
		{Name: "演示配置修改", Code: "demo_config:edit", Type: "api", Status: 1},
	}
	syncPermissions(permissions)

	// 默认字典：通用状态 + 青梅业务枚举。按 code / value 幂等补齐，老库升级也会补。
	seedDefaultDictionaries()

	// 为超级管理员角色分配所有权限（幂等：新增权限码自动纳入，使权限管理界面完整可见）
	var adminRole models.Role
	DB.Where("code = ?", "admin").First(&adminRole)
	if adminRole.ID > 0 {
		var permissions []models.Permission
		DB.Find(&permissions)
		syncRolePermissions(adminRole.ID, permissions)
	}

	// 为「普通用户」角色分配只读权限（所有 :view），使 RBAC 可开箱演示权限差异。
	// 否则非管理员用户登录后 permissions 为空，前端菜单会被过滤得一干二净（见 design D9）。
	var userRole models.Role
	DB.Where("code = ?", "user").First(&userRole)
	if userRole.ID > 0 {
		var viewPermissions []models.Permission
		DB.Where("code LIKE ? AND code <> ?", "%:view", "demo_config:view").Find(&viewPermissions)
		syncRolePermissions(userRole.ID, viewPermissions)
	}

	// 青梅业务 12 个角色（PRD 3.1）。只在角色首次创建时按矩阵授权，
	// 已存在的角色不覆盖管理员后续调整。
	seedBusinessRoles()

	// 内置 3 套工序模板（盐渍梅坯/凉果蜜饯/果酒），只在首次启动时写入。
	seedBuiltinProcessTemplates()

	// 开发环境演示主数据（企业/物料/池罐/价格）。生产模式自动跳过。
	seedDemoMasterData()

	// 开发环境演示成员：每个关键角色一个可登录账号，便于演示职责分离。
	seedDemoMembers()
}

// dictSeed 默认字典定义。只补缺失项，不覆盖管理员改过的标签与排序。
type dictSeed struct {
	Code        string
	Name        string
	Description string
	Items       []dictItemSeed
}

type dictItemSeed struct {
	Label string
	Value string
	Sort  int
}

var defaultDictionarySeeds = []dictSeed{
	{Code: "user_status", Name: "用户状态", Description: "用户启用/禁用", Items: []dictItemSeed{
		{"启用", "1", 1}, {"禁用", "0", 2},
	}},
	{Code: "common_status", Name: "通用状态", Description: "通用是/否", Items: []dictItemSeed{
		{"是", "1", 1}, {"否", "0", 2},
	}},
	{Code: "purchase_receipt_status", Name: "收购单状态", Description: "鲜果收购单生命周期", Items: []dictItemSeed{
		{"草稿", "草稿", 1}, {"已过磅", "已过磅", 2}, {"待检", "待检", 3}, {"已入库", "已入库", 4},
		{"已拒收", "已拒收", 5}, {"已结算", "已结算", 6}, {"已作废", "已作废", 7},
	}},
	{Code: "purchase_conclusion", Name: "收购验收结论", Description: "验级验收结论", Items: []dictItemSeed{
		{"待检", "待检", 1}, {"合格", "合格", 2}, {"降级", "降级", 3}, {"拒收", "拒收", 4},
	}},
	{Code: "settlement_status", Name: "结算状态", Description: "收购结算与付款进度", Items: []dictItemSeed{
		{"未结算", "未结算", 1}, {"部分结算", "部分结算", 2}, {"已结算", "已结算", 3},
	}},
	{Code: "pool_batch_status", Name: "池批次状态", Description: "在池批次生命周期", Items: []dictItemSeed{
		{"在池", "在池", 1}, {"异常", "异常", 2}, {"已出池", "已出池", 3},
	}},
	{Code: "work_order_status", Name: "生产工单状态", Description: "工单从草稿到关闭", Items: []dictItemSeed{
		{"草稿", "草稿", 1}, {"已下达", "已下达", 2}, {"领料中", "领料中", 3}, {"加工中", "加工中", 4},
		{"已完工待检", "已完工待检", 5}, {"已入库", "已入库", 6}, {"已关闭", "已关闭", 7},
	}},
	{Code: "inspection_conclusion", Name: "检验结论", Description: "检验单判定结论", Items: []dictItemSeed{
		{"合格", "合格", 1}, {"不合格", "不合格", 2}, {"让步接收", "让步接收", 3},
	}},
	{Code: "nonconformity_disposal", Name: "不合格处置方式", Description: "不合格品处置可选方式", Items: []dictItemSeed{
		{"返工", "返工", 1}, {"降级", "降级", 2}, {"报废销毁", "报废销毁", 3}, {"退回供应商", "退回供应商", 4},
	}},
	{Code: "inbound_type", Name: "入库类型", Description: "梅坯与辅料包材入库", Items: []dictItemSeed{
		{"梅坯", "梅坯", 1}, {"辅料包材", "辅料包材", 2},
	}},
}

// seedDefaultDictionaries 幂等创建默认字典与字典项。
func seedDefaultDictionaries() {
	for _, seed := range defaultDictionarySeeds {
		var dt models.DictType
		err := DB.Where("code = ?", seed.Code).First(&dt).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			dt = models.DictType{Code: seed.Code, Name: seed.Name, Description: seed.Description, Status: 1}
			if err := DB.Create(&dt).Error; err != nil {
				log.Printf("默认字典 %s 创建失败: %v", seed.Code, err)
				continue
			}
		} else if err != nil {
			log.Printf("默认字典 %s 查询失败: %v", seed.Code, err)
			continue
		}

		for _, item := range seed.Items {
			var count int64
			DB.Model(&models.DictItem{}).Where("dict_type_id = ? AND value = ?", dt.ID, item.Value).Count(&count)
			if count > 0 {
				continue
			}
			if err := DB.Create(&models.DictItem{
				DictTypeID: dt.ID, Label: item.Label, Value: item.Value, Sort: item.Sort, Status: 1,
			}).Error; err != nil {
				log.Printf("默认字典项 %s/%s 创建失败: %v", seed.Code, item.Value, err)
			}
		}
	}
}

// roleSeed 内置业务角色与初始权限码。
type roleSeed struct {
	Code        string
	Name        string
	Description string
	Perms       []string
}

// businessRoleSeeds 与 PRD 3.1 的角色清单一一对应。
// 权限只授最小集，管理员可在界面上按实际分工增减。
var businessRoleSeeds = []roleSeed{
	{
		Code: "boss", Name: "老板/总经理", Description: "经营决策、审批大额采购与异常处理",
		Perms: []string{
			"materials:view", "suppliers:view", "customers:view", "warehouses:view",
			"pools:view", "purchase_prices:view", "process_templates:view", "batch_mappings:view",
			"purchase_receipts:view", "purchase_receipts:audit", "purchase_receipts:void", "purchase_receipts:export",
			"settlements:view", "settlements:pay", "settlements:audit",
			"inventory:view", "inventory:freeze", "inventory:outbound_override",
			"pools:approve", "production_orders:view", "production_orders:approve",
			"recipes:view", "recipes:approve", "qc_items:view", "qc_schemes:view",
			"qc_inspections:view", "qc_inspections:approve",
			"nonconformities:view", "nonconformities:approve", "inbound_orders:view",
			"audit:view", "audit:export",
			"exports:supplier", "exports:customer", "reports:view",
		},
	},
	{
		Code: "weigher", Name: "收购点过磅员", Description: "现场验级、过磅、开单",
		Perms: []string{
			"materials:view", "suppliers:view", "purchase_prices:view", "pools:view",
			"purchase_receipts:view", "purchase_receipts:create", "purchase_receipts:edit",
			"inventory:view", "reports:view",
		},
	},
	{
		Code: "purchase_manager", Name: "采购/收购主管", Description: "定价、供应商管理、结算审核",
		Perms: []string{
			"materials:view", "suppliers:view", "suppliers:create", "suppliers:edit", "suppliers:delete",
			"warehouses:view", "pools:view",
			"purchase_prices:view", "purchase_prices:create", "purchase_prices:edit", "purchase_prices:delete",
			"purchase_prices:audit",
			"purchase_receipts:view", "purchase_receipts:create", "purchase_receipts:edit",
			"purchase_receipts:audit", "purchase_receipts:void", "purchase_receipts:export", "purchase_receipts:settle",
			"settlements:view", "inventory:view", "batch_mappings:view",
			"exports:supplier", "reports:view",
		},
	},
	{
		Code: "finance", Name: "财务/结算员", Description: "收购结算付款、应收应付核对",
		Perms: []string{
			"purchase_receipts:view", "purchase_receipts:export",
			"settlements:view", "settlements:create", "settlements:pay", "settlements:audit",
			"reports:view",
		},
	},
	{
		Code: "workshop_director", Name: "车间主任", Description: "排产、工单、池位与人力调配",
		Perms: []string{
			"materials:view", "pools:view", "pools:create", "pools:edit", "pools:approve",
			"process_templates:view", "inventory:view", "purchase_receipts:view", "reports:view",
			"production_orders:view", "production_orders:create", "production_orders:edit",
			"production_orders:approve", "recipes:view", "recipes:create", "recipes:edit", "recipes:approve",
			"qc_items:view", "qc_schemes:view", "qc_inspections:view", "inbound_orders:view",
			"inventory:outbound_override",
		},
	},
	{
		Code: "pool_worker", Name: "池工/腌渍管理员", Description: "入池、出池、翻池、巡池记录",
		Perms: []string{"pools:view", "pools:edit", "inventory:view"},
	},
	{
		Code: "operator", Name: "工序操作工", Description: "领料、投料、报工",
		Perms: []string{"process_templates:view", "inventory:view", "recipes:view", "production_orders:view", "production_orders:report"},
	},
	{
		Code: "warehouse_keeper", Name: "仓管员", Description: "收货、发货、拣货、盘点、库位管理",
		Perms: []string{
			"materials:view", "warehouses:view", "warehouses:create", "warehouses:edit", "warehouses:delete",
			"inventory:view", "inventory:freeze", "inventory:check", "inventory:import", "inventory:export",
			"purchase_receipts:view", "batch_mappings:view", "batch_mappings:create", "reports:view",
			"inbound_orders:view", "inbound_orders:create", "inbound_orders:edit",
			"production_orders:view", "production_orders:issue",
		},
	},
	{
		Code: "qc", Name: "质检员", Description: "原料验收、过程检验、成品检验",
		Perms: []string{
			"materials:view", "suppliers:view", "purchase_receipts:view", "purchase_receipts:edit",
			"purchase_receipts:audit",
			"inventory:view", "inventory:freeze",
			"qc_items:view", "qc_items:edit", "qc_schemes:view", "qc_inspections:view",
			"qc_inspections:create", "qc_inspections:edit",
			"nonconformities:view", "nonconformities:create", "nonconformities:edit",
			"pools:approve", "production_orders:view",
			"audit:view", "reports:view",
		},
	},
	{
		Code: "qc_manager", Name: "品控/质量主管", Description: "检验方案、供应商评估、追溯",
		Perms: []string{
			"materials:view", "materials:edit", "suppliers:view", "suppliers:edit",
			"process_templates:view", "process_templates:create", "process_templates:edit", "process_templates:delete",
			"inventory:view", "inventory:freeze", "inventory:check", "inventory:import", "purchase_receipts:view",
			"purchase_receipts:audit",
			"qc_items:view", "qc_items:edit", "qc_schemes:view", "qc_schemes:edit", "qc_schemes:approve",
			"qc_inspections:view", "qc_inspections:create", "qc_inspections:edit", "qc_inspections:approve",
			"nonconformities:view", "nonconformities:create", "nonconformities:edit", "nonconformities:approve",
			"pools:approve", "production_orders:view", "production_orders:approve", "recipes:view", "recipes:approve",
			"audit:view", "audit:export", "exports:supplier", "reports:view",
		},
	},
	{
		Code: "sales", Name: "销售/外贸跟单", Description: "接单、备货协调、发货单证",
		Perms: []string{
			"customers:view", "customers:create", "customers:edit", "customers:delete",
			"purchase_receipts:view", "inventory:view", "exports:customer", "reports:view",
		},
	},
}

// seedBusinessRoles 幂等创建 12 个业务角色，并在首次创建时按矩阵授权。
func seedBusinessRoles() {
	var allPerms []models.Permission
	if err := DB.Find(&allPerms).Error; err != nil {
		log.Printf("读取权限失败，跳过业务角色初始化: %v", err)
		return
	}
	byCode := make(map[string]models.Permission, len(allPerms))
	for _, p := range allPerms {
		byCode[p.Code] = p
	}

	for _, seed := range businessRoleSeeds {
		var role models.Role
		err := DB.Where("code = ?", seed.Code).First(&role).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("查询角色 %s 失败: %v", seed.Code, err)
			continue
		}

		role = models.Role{Name: seed.Name, Code: seed.Code, Description: seed.Description, Status: 1}
		if err := DB.Create(&role).Error; err != nil {
			log.Printf("创建角色 %s 失败: %v", seed.Code, err)
			continue
		}

		perms := make([]models.Permission, 0, len(seed.Perms))
		for _, code := range seed.Perms {
			perm, ok := byCode[code]
			if !ok {
				log.Printf("角色 %s 引用了未注册权限 %s", seed.Code, code)
				continue
			}
			perms = append(perms, perm)
		}
		syncRolePermissions(role.ID, perms)
	}

	// 老库升级补权：只补下面列出的权限码，不覆盖管理员对角色做的其他调整。
	// 若只依赖「首次创建时授权」，已存在的采购主管/质检角色升级后仍点不了审核。
	supplementBusinessRolePerms(byCode)
}

// rolePermissionSupplements 老库升级时需要补齐的最小权限集（只加不减）。
var rolePermissionSupplements = map[string][]string{
	"purchase_manager": {"purchase_prices:audit"},
	"boss": {
		"inventory:outbound_override", "pools:approve", "production_orders:view", "production_orders:approve",
		"recipes:view", "recipes:approve", "qc_items:view", "qc_schemes:view",
		"qc_inspections:view", "qc_inspections:approve", "nonconformities:view", "nonconformities:approve",
		"inbound_orders:view",
	},
	"workshop_director": {
		"production_orders:create", "production_orders:edit", "production_orders:approve",
		"recipes:create", "recipes:edit", "recipes:approve",
		"qc_inspections:view", "inbound_orders:view", "inventory:outbound_override",
	},
	"pool_worker": {"qc_inspections:view", "qc_inspections:create"},
	"warehouse_keeper": {
		"inbound_orders:view", "inbound_orders:create", "inbound_orders:edit",
		"production_orders:view", "production_orders:issue",
	},
	"qc": {
		"purchase_receipts:audit", "qc_items:view", "qc_items:edit", "qc_schemes:view",
		"qc_inspections:view", "qc_inspections:create", "qc_inspections:edit",
		"nonconformities:view", "nonconformities:create", "nonconformities:edit",
		"pools:approve", "production_orders:view",
	},
	"qc_manager": {
		"purchase_receipts:audit", "qc_items:view", "qc_items:edit", "qc_schemes:view", "qc_schemes:edit", "qc_schemes:approve",
		"qc_inspections:view", "qc_inspections:create", "qc_inspections:edit", "qc_inspections:approve",
		"nonconformities:view", "nonconformities:create", "nonconformities:edit", "nonconformities:approve",
		"pools:approve", "production_orders:view", "production_orders:approve", "recipes:view", "recipes:approve",
	},
}

func supplementBusinessRolePerms(byCode map[string]models.Permission) {
	for roleCode, codes := range rolePermissionSupplements {
		var role models.Role
		if err := DB.Where("code = ?", roleCode).First(&role).Error; err != nil {
			continue
		}
		perms := make([]models.Permission, 0, len(codes))
		for _, code := range codes {
			if perm, ok := byCode[code]; ok {
				perms = append(perms, perm)
			}
		}
		syncRolePermissions(role.ID, perms)
	}
}

// syncPermissions 按 code 幂等写入权限：已存在则跳过（不覆盖既有记录），不存在则创建。
//
// 刻意不使用「整批 Count()==0 才写入」的守卫——否则新增权限码对已有数据库永远不生效，
// 这正是「新模块生成后非管理员用户 403」的放大器。Sort 按当前表内最大值递增，
// 故声明里的 Sort 仅决定空库首次初始化的顺序，不会与存量排序值冲突。
func syncPermissions(permissions []models.Permission) {
	var maxSort int
	row := DB.Model(&models.Permission{}).Select("COALESCE(MAX(sort), 0)").Row()
	if err := row.Scan(&maxSort); err != nil {
		log.Printf("读取权限最大排序值失败，从 1 开始: %v", err)
		maxSort = 0
	}

	for _, perm := range permissions {
		var existing models.Permission
		if err := DB.Where("code = ?", perm.Code).First(&existing).Error; err == nil {
			continue
		}
		maxSort++
		perm.Sort = maxSort
		if err := DB.Create(&perm).Error; err != nil {
			log.Printf("初始化权限失败 %s: %v", perm.Code, err)
		}
	}
}

// syncRolePermissions 按 (role_id, permission_id) 幂等写入角色权限关联。
// 与 syncPermissions 配套：仅有 permissions 记录而缺关联，新权限码依然不生效。
func syncRolePermissions(roleID uint, permissions []models.Permission) {
	for _, perm := range permissions {
		var count int64
		DB.Model(&models.RolePermission{}).
			Where("role_id = ? AND permission_id = ?", roleID, perm.ID).Count(&count)
		if count > 0 {
			continue
		}
		if err := DB.Create(&models.RolePermission{RoleID: roleID, PermissionID: perm.ID}).Error; err != nil {
			log.Printf("分配角色权限失败 role=%d perm=%s: %v", roleID, perm.Code, err)
		}
	}
}
