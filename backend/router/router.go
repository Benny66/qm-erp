package router

import (
	"qm-erp/controllers"
	"qm-erp/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter 配置所有路由
func SetupRouter(r *gin.Engine) {
	// 静态文件服务：品牌图片（logo/favicon）放在 backend/static/，通过 /static/<file> 访问
	r.Static("/static", "./static")

	// API路由组
	api := r.Group("/api")

	// ==================== 公开接口（无需鉴权）====================
	api.GET("/system/info", controllers.GetSystemInfo)

	auth := api.Group("/auth")
	{
		auth.POST("/login", controllers.Login)
		auth.POST("/mp-login", controllers.MpLogin)
		auth.POST("/logout", controllers.Logout)
	}

	// ==================== 需要JWT鉴权的接口 ====================
	protected := api.Group("")
	protected.Use(middleware.JWTAuth())
	protected.Use(middleware.OperationLogger())
	// 演示模式写保护：所有 DELETE、管理员密码修改统一在这里拦截。
	protected.Use(middleware.DemoGuard())

	// 用户相关（当前用户自身信息，无需权限码，JWT 即可）
	protected.GET("/auth/info", controllers.GetUserInfo)
	protected.PUT("/auth/password", controllers.ChangePassword)

	// 工作台（登录即可看的系统概览，见 mobile/CLAUDE.md 第 1 节）
	protected.GET("/dashboard/summary", controllers.GetDashboardSummary)
	protected.GET("/dashboard/cockpit", middleware.PermissionRequired("reports:view"), controllers.GetDashboardCockpit)

	// 演示配置：运行时开关，仅超级管理员可见/可改
	protected.GET("/system/demo", middleware.PermissionRequired("demo_config:view"), controllers.GetDemoConfig)
	protected.PUT("/system/demo", middleware.PermissionRequired("demo_config:edit"), controllers.UpdateDemoConfig)

	// ==================== 系统管理（按权限码 RBAC 接线）====================
	// 用户管理
	userGroup := protected.Group("/users")
	{
		// 两条只读路由接入行级数据范围：PermissionRequired 在前（先 403，无权限时不解析范围），
		// DataScope 在后（解析可见行）。顺序不可颠倒，见 design 四·①②。
		userGroup.GET("", middleware.PermissionRequired("users:view"), middleware.DataScope("users"), controllers.GetUserList)
		userGroup.GET("/:id", middleware.PermissionRequired("users:view"), middleware.DataScope("users"), controllers.GetUser)
		userGroup.POST("", middleware.PermissionRequired("users:create"), controllers.CreateUser)
		userGroup.PUT("/:id", middleware.PermissionRequired("users:edit"), controllers.UpdateUser)
		userGroup.DELETE("/:id", middleware.PermissionRequired("users:delete"), controllers.DeleteUser)
		userGroup.PUT("/:id/password", middleware.PermissionRequired("users:edit"), controllers.ResetPassword)
		userGroup.PUT("/:id/status", middleware.PermissionRequired("users:edit"), controllers.ToggleUserStatus)
	}

	// 角色管理
	roleGroup := protected.Group("/roles")
	{
		roleGroup.GET("", middleware.PermissionRequired("roles:view"), controllers.GetRoleList)
		// 静态段 /all 必须先于参数路由 /:id 注册，否则会被 :id 吃掉
		roleGroup.GET("/all", middleware.PermissionRequired("roles:view"), controllers.GetAllRoles)
		roleGroup.GET("/:id", middleware.PermissionRequired("roles:view"), controllers.GetRole)
		roleGroup.POST("", middleware.PermissionRequired("roles:create"), controllers.CreateRole)
		roleGroup.PUT("/:id", middleware.PermissionRequired("roles:edit"), controllers.UpdateRole)
		roleGroup.DELETE("/:id", middleware.PermissionRequired("roles:delete"), controllers.DeleteRole)
		// 角色数据范围配置：resource 由服务端固定为 "*"，不接受客户端传入
		roleGroup.GET("/:id/data-scope", middleware.PermissionRequired("roles:view"), controllers.GetRoleDataScope)
		roleGroup.PUT("/:id/data-scope", middleware.PermissionRequired("roles:edit"), controllers.SetRoleDataScope)
	}

	// 部门管理
	// 只读的 /departments/tree 本期不接入数据范围：组织架构通常全员可见，
	// 且部门表本身就是范围解析的输入，接入会形成自指（design 五·与 initBaseData）。
	deptGroup := protected.Group("/departments")
	{
		deptGroup.GET("/tree", middleware.PermissionRequired("departments:view"), controllers.GetDepartmentTree)
		deptGroup.POST("", middleware.PermissionRequired("departments:create"), controllers.CreateDepartment)
		deptGroup.PUT("/:id", middleware.PermissionRequired("departments:edit"), controllers.UpdateDepartment)
		deptGroup.DELETE("/:id", middleware.PermissionRequired("departments:delete"), controllers.DeleteDepartment)
	}

	// 权限管理
	permGroup := protected.Group("/permissions")
	{
		permGroup.GET("", middleware.PermissionRequired("permissions:view"), controllers.GetPermissionList)
		permGroup.GET("/all", middleware.PermissionRequired("permissions:view"), controllers.GetAllPermissions)
		permGroup.GET("/:id", middleware.PermissionRequired("permissions:view"), controllers.GetPermission)
		permGroup.POST("", middleware.PermissionRequired("permissions:create"), controllers.CreatePermission)
		permGroup.PUT("/:id", middleware.PermissionRequired("permissions:edit"), controllers.UpdatePermission)
		permGroup.DELETE("/:id", middleware.PermissionRequired("permissions:delete"), controllers.DeletePermission)
		permGroup.GET("/role/:roleID", middleware.PermissionRequired("permissions:view"), controllers.GetRolePermissions)
		permGroup.POST("/role/:roleID/assign", middleware.PermissionRequired("permissions:edit"), controllers.AssignPermissionsToRole)
	}

	// 日志管理
	logGroup := protected.Group("/logs")
	{
		logGroup.GET("/operation", middleware.PermissionRequired("logs:view"), controllers.GetOperationLogList)
		logGroup.GET("/login", middleware.PermissionRequired("logs:view"), controllers.GetLoginLogList)
	}

	// 字典管理
	dictGroup := protected.Group("/dict")
	{
		dictGroup.GET("/types", middleware.PermissionRequired("dict:view"), controllers.GetDictTypeList)
		// 全量导出：静态段 /types/export 需先于 /types/:id 注册，避免被参数路由抢占
		dictGroup.GET("/types/export", middleware.PermissionRequired("dict:view"), controllers.ExportAllDictTypes)
		dictGroup.GET("/types/:id", middleware.PermissionRequired("dict:view"), controllers.GetDictType)
		dictGroup.GET("/types/:id/items/export", middleware.PermissionRequired("dict:view"), controllers.ExportDictItems)
		dictGroup.POST("/types/:id/items/import", middleware.PermissionRequired("dict:create"), controllers.ImportDictItems)
		dictGroup.POST("/types", middleware.PermissionRequired("dict:create"), controllers.CreateDictType)
		dictGroup.PUT("/types/:id", middleware.PermissionRequired("dict:edit"), controllers.UpdateDictType)
		dictGroup.DELETE("/types/:id", middleware.PermissionRequired("dict:delete"), controllers.DeleteDictType)
		dictGroup.GET("/items", middleware.PermissionRequired("dict:view"), controllers.GetDictItemList)
		dictGroup.POST("/items", middleware.PermissionRequired("dict:create"), controllers.CreateDictItem)
		dictGroup.PUT("/items/:id", middleware.PermissionRequired("dict:edit"), controllers.UpdateDictItem)
		dictGroup.DELETE("/items/:id", middleware.PermissionRequired("dict:delete"), controllers.DeleteDictItem)
		dictGroup.GET("/code/:code", middleware.PermissionRequired("dict:view"), controllers.GetDictItemsByCode)
	}

	// 附件：登录即可上传/下载（业务数据由各单据接口控权，附件只按归属关联）
	attachmentGroup := protected.Group("/attachments")
	{
		attachmentGroup.POST("", controllers.UploadAttachment)
		attachmentGroup.GET("", controllers.ListAttachments)
		attachmentGroup.GET("/:id", controllers.DownloadAttachment)
	}

	// 审计：关键字段变更记录
	auditGroup := protected.Group("/audit")
	{
		auditGroup.GET("/changes", middleware.PermissionRequired("audit:view"), controllers.GetAuditChanges)
		auditGroup.GET("/changes/export", middleware.PermissionRequired("audit:export"), controllers.ExportAuditChanges)
	}

	// ==================== I-1 基础资料 ====================
	// 主数据为全厂共享资源，本期不接行级数据范围（见 guard 豁免清单及理由）。
	materialGroup := protected.Group("/materials")
	{
		materialGroup.GET("", middleware.PermissionRequired("materials:view"), controllers.GetMaterialList)
		materialGroup.GET("/options", middleware.PermissionRequired("materials:view"), controllers.GetMaterialOptions)
		materialGroup.GET("/import-template", middleware.PermissionRequired("materials:view"), controllers.GetMaterialImportTemplate)
		materialGroup.GET("/export", middleware.PermissionRequired("materials:view"), controllers.ExportMaterials)
		materialGroup.POST("/import", middleware.PermissionRequired("materials:create"), controllers.ImportMaterials)
		materialGroup.GET("/:id", middleware.PermissionRequired("materials:view"), controllers.GetMaterial)
		materialGroup.POST("", middleware.PermissionRequired("materials:create"), controllers.CreateMaterial)
		materialGroup.PUT("/:id", middleware.PermissionRequired("materials:edit"), controllers.UpdateMaterial)
		materialGroup.PUT("/:id/status", middleware.PermissionRequired("materials:edit"), controllers.SetMaterialStatus)
		materialGroup.DELETE("/:id", middleware.PermissionRequired("materials:delete"), controllers.DeleteMaterial)
	}

	supplierGroup := protected.Group("/suppliers")
	{
		supplierGroup.GET("", middleware.PermissionRequired("suppliers:view"), controllers.GetSupplierList)
		supplierGroup.GET("/options", middleware.PermissionRequired("suppliers:view"), controllers.GetSupplierOptions)
		supplierGroup.GET("/import-template", middleware.PermissionRequired("suppliers:view"), controllers.GetSupplierImportTemplate)
		supplierGroup.POST("/import", middleware.PermissionRequired("suppliers:create"), controllers.ImportSuppliers)
		supplierGroup.GET("/:id/evaluations", middleware.PermissionRequired("suppliers:view"), controllers.GetSupplierEvaluations)
		supplierGroup.POST("/:id/evaluations", middleware.PermissionRequired("suppliers:edit"), controllers.CreateSupplierEvaluation)
		supplierGroup.GET("/:id", middleware.PermissionRequired("suppliers:view"), controllers.GetSupplier)
		supplierGroup.POST("", middleware.PermissionRequired("suppliers:create"), controllers.CreateSupplier)
		supplierGroup.PUT("/:id", middleware.PermissionRequired("suppliers:edit"), controllers.UpdateSupplier)
		supplierGroup.PUT("/:id/status", middleware.PermissionRequired("suppliers:edit"), controllers.SetSupplierStatus)
		supplierGroup.DELETE("/:id", middleware.PermissionRequired("suppliers:delete"), controllers.DeleteSupplier)
	}

	customerGroup := protected.Group("/customers")
	{
		customerGroup.GET("", middleware.PermissionRequired("customers:view"), controllers.GetCustomerList)
		customerGroup.GET("/options", middleware.PermissionRequired("customers:view"), controllers.GetCustomerOptions)
		customerGroup.GET("/:id", middleware.PermissionRequired("customers:view"), controllers.GetCustomer)
		customerGroup.POST("", middleware.PermissionRequired("customers:create"), controllers.CreateCustomer)
		customerGroup.PUT("/:id", middleware.PermissionRequired("customers:edit"), controllers.UpdateCustomer)
		customerGroup.DELETE("/:id", middleware.PermissionRequired("customers:delete"), controllers.DeleteCustomer)
	}

	warehouseGroup := protected.Group("/warehouses")
	{
		warehouseGroup.GET("", middleware.PermissionRequired("warehouses:view"), controllers.GetWarehouseList)
		warehouseGroup.GET("/options", middleware.PermissionRequired("warehouses:view"), controllers.GetWarehouseOptions)
		warehouseGroup.GET("/locations", middleware.PermissionRequired("warehouses:view"), controllers.GetWarehouseLocations)
		warehouseGroup.POST("/locations", middleware.PermissionRequired("warehouses:edit"), controllers.CreateWarehouseLocation)
		warehouseGroup.DELETE("/locations/:id", middleware.PermissionRequired("warehouses:edit"), controllers.DeleteWarehouseLocation)
		warehouseGroup.GET("/:id", middleware.PermissionRequired("warehouses:view"), controllers.GetWarehouse)
		warehouseGroup.POST("", middleware.PermissionRequired("warehouses:create"), controllers.CreateWarehouse)
		warehouseGroup.PUT("/:id", middleware.PermissionRequired("warehouses:edit"), controllers.UpdateWarehouse)
		warehouseGroup.DELETE("/:id", middleware.PermissionRequired("warehouses:delete"), controllers.DeleteWarehouse)
	}

	poolGroup := protected.Group("/pools")
	{
		poolGroup.GET("", middleware.PermissionRequired("pools:view"), middleware.DataScope("pools"), controllers.GetPoolList)
		poolGroup.GET("/options", middleware.PermissionRequired("pools:view"), middleware.DataScope("pools"), controllers.GetPoolOptions)
		poolGroup.GET("/stats", middleware.PermissionRequired("pools:view"), middleware.DataScope("pools"), controllers.GetPoolStats)
		poolGroup.GET("/import-template", middleware.PermissionRequired("pools:view"), middleware.DataScope("pools"), controllers.GetPoolImportTemplate)
		poolGroup.POST("/import", middleware.PermissionRequired("pools:create"), controllers.ImportPools)
		poolGroup.GET("/:id", middleware.PermissionRequired("pools:view"), middleware.DataScope("pools"), controllers.GetPool)
		poolGroup.POST("", middleware.PermissionRequired("pools:create"), controllers.CreatePool)
		poolGroup.PUT("/:id", middleware.PermissionRequired("pools:edit"), controllers.UpdatePool)
		poolGroup.DELETE("/:id", middleware.PermissionRequired("pools:delete"), controllers.DeletePool)
	}

	priceGroup := protected.Group("/purchase-prices")
	{
		priceGroup.GET("", middleware.PermissionRequired("purchase_prices:view"), controllers.GetPurchasePriceList)
		priceGroup.GET("/quote", middleware.PermissionRequired("purchase_prices:view"), controllers.QuotePurchasePrice)
		priceGroup.GET("/:id", middleware.PermissionRequired("purchase_prices:view"), controllers.GetPurchasePrice)
		priceGroup.POST("", middleware.PermissionRequired("purchase_prices:create"), controllers.CreatePurchasePrice)
		priceGroup.PUT("/:id", middleware.PermissionRequired("purchase_prices:edit"), controllers.UpdatePurchasePrice)
		priceGroup.DELETE("/:id", middleware.PermissionRequired("purchase_prices:delete"), controllers.DeletePurchasePrice)
		priceGroup.PUT("/:id/submit", middleware.PermissionRequired("purchase_prices:edit"), controllers.SubmitPurchasePrice)
		priceGroup.PUT("/:id/approve", middleware.PermissionRequired("purchase_prices:audit"), controllers.ApprovePurchasePrice)
		priceGroup.PUT("/:id/void", middleware.PermissionRequired("purchase_prices:audit"), controllers.VoidPurchasePrice)
	}

	processGroup := protected.Group("/process-templates")
	{
		processGroup.GET("", middleware.PermissionRequired("process_templates:view"), controllers.GetProcessTemplateList)
		processGroup.GET("/:id", middleware.PermissionRequired("process_templates:view"), controllers.GetProcessTemplate)
		processGroup.POST("", middleware.PermissionRequired("process_templates:create"), controllers.CreateProcessTemplate)
		processGroup.POST("/:id/version", middleware.PermissionRequired("process_templates:create"), controllers.NewProcessVersion)
		processGroup.PUT("/:id", middleware.PermissionRequired("process_templates:edit"), controllers.UpdateProcessTemplate)
		processGroup.PUT("/:id/publish", middleware.PermissionRequired("process_templates:edit"), controllers.PublishProcessTemplate)
		processGroup.PUT("/:id/disable", middleware.PermissionRequired("process_templates:edit"), controllers.DisableProcessTemplate)
		processGroup.DELETE("/:id", middleware.PermissionRequired("process_templates:delete"), controllers.DeleteProcessTemplate)
	}

	mappingGroup := protected.Group("/batch-mappings")
	{
		mappingGroup.GET("", middleware.PermissionRequired("batch_mappings:view"), controllers.GetBatchMappingList)
		mappingGroup.GET("/resolve", middleware.PermissionRequired("batch_mappings:view"), controllers.ResolveBatchMapping)
		mappingGroup.GET("/import-template", middleware.PermissionRequired("batch_mappings:view"), controllers.GetBatchMappingImportTemplate)
		mappingGroup.POST("/import", middleware.PermissionRequired("batch_mappings:create"), controllers.ImportBatchMappings)
		mappingGroup.POST("", middleware.PermissionRequired("batch_mappings:create"), controllers.CreateBatchMapping)
		mappingGroup.PUT("/:id", middleware.PermissionRequired("batch_mappings:create"), controllers.UpdateBatchMapping)
		mappingGroup.DELETE("/:id", middleware.PermissionRequired("batch_mappings:create"), controllers.DeleteBatchMapping)
	}

	// 库存：批次台账、流水、冻结解冻、盘点，以及期初导入
	inventoryGroup := protected.Group("/inventory")
	{
		inventoryGroup.GET("/batches", middleware.PermissionRequired("inventory:view"), middleware.DataScope("inventory"), controllers.GetInventoryBatchList)
		inventoryGroup.GET("/batches/export", middleware.PermissionRequired("inventory:export"), middleware.DataScope("inventory"), controllers.ExportInventoryBatches)
		inventoryGroup.GET("/batches/:id", middleware.PermissionRequired("inventory:view"), middleware.DataScope("inventory"), controllers.GetInventoryBatch)
		inventoryGroup.GET("/batches/:id/qc-records", middleware.PermissionRequired("inventory:view"), middleware.DataScope("inventory"), controllers.GetBatchQcRecords)
		inventoryGroup.PUT("/batches/:id/freeze", middleware.PermissionRequired("inventory:freeze"), controllers.FreezeInventoryBatch)
		inventoryGroup.GET("/checks", middleware.PermissionRequired("inventory:view"), middleware.DataScope("inventory"), controllers.GetInventoryCheckList)
		inventoryGroup.POST("/checks", middleware.PermissionRequired("inventory:check"), controllers.CreateInventoryCheck)
		inventoryGroup.GET("/checks/:id", middleware.PermissionRequired("inventory:view"), middleware.DataScope("inventory"), controllers.GetInventoryCheck)
		inventoryGroup.PUT("/checks/:id", middleware.PermissionRequired("inventory:check"), controllers.SaveInventoryCheck)
		inventoryGroup.PUT("/checks/:id/approve", middleware.PermissionRequired("inventory:check"), controllers.ApproveInventoryCheck)
		inventoryGroup.GET("/initial-template", middleware.PermissionRequired("inventory:import"), controllers.GetInitialBatchTemplate)
		inventoryGroup.POST("/initial-import", middleware.PermissionRequired("inventory:import"), controllers.ImportInitialBatches)
	}

	// ==================== I-2 池与在制品 ====================
	protected.GET("/pools/board", middleware.PermissionRequired("pools:view"), middleware.DataScope("pools"), controllers.GetPoolBoard)
	protected.GET("/pool-abnormals", middleware.PermissionRequired("pools:view"), middleware.DataScope("pools"), controllers.GetPoolAbnormals)
	poolBatchGroup := protected.Group("/pool-batches")
	{
		poolBatchGroup.GET("", middleware.PermissionRequired("pools:view"), middleware.DataScope("pools"), controllers.GetPoolBatchList)
		poolBatchGroup.GET("/:id", middleware.PermissionRequired("pools:view"), middleware.DataScope("pools"), controllers.GetPoolBatch)
		poolBatchGroup.POST("", middleware.PermissionRequired("pools:edit"), controllers.CreatePoolBatch)
		poolBatchGroup.POST("/:id/operations", middleware.PermissionRequired("pools:edit"), controllers.AddPoolOperation)
		poolBatchGroup.PUT("/operations/:id/review", middleware.PermissionRequired("pools:approve"), controllers.ReviewPoolOperation)
		poolBatchGroup.POST("/:id/abnormals", middleware.PermissionRequired("pools:edit"), controllers.CreatePoolAbnormal)
		poolBatchGroup.PUT("/abnormals/:id/approve", middleware.PermissionRequired("pools:approve"), controllers.ApprovePoolAbnormal)
		poolBatchGroup.POST("/:id/outbound", middleware.PermissionRequired("pools:edit"), controllers.CreatePoolOutbound)
		poolBatchGroup.POST("/:id/inspections", middleware.PermissionRequired("qc_inspections:create"), controllers.CreatePoolInspection)
	}

	// ==================== I-2 配方与生产 ====================
	recipeGroup := protected.Group("/recipes")
	{
		recipeGroup.GET("", middleware.PermissionRequired("recipes:view"), middleware.DataScope("recipes"), controllers.GetRecipeList)
		recipeGroup.GET("/:id", middleware.PermissionRequired("recipes:view"), middleware.DataScope("recipes"), controllers.GetRecipe)
		recipeGroup.POST("", middleware.PermissionRequired("recipes:create"), controllers.CreateRecipe)
		recipeGroup.PUT("/:id/submit", middleware.PermissionRequired("recipes:edit"), controllers.SubmitRecipe)
		recipeGroup.PUT("/:id/approve", middleware.PermissionRequired("recipes:approve"), controllers.ApproveRecipe)
	}
	workOrderGroup := protected.Group("/production-orders")
	{
		workOrderGroup.GET("", middleware.PermissionRequired("production_orders:view"), middleware.DataScope("production_orders"), controllers.GetWorkOrderList)
		workOrderGroup.GET("/requirements", middleware.PermissionRequired("production_orders:view"), middleware.DataScope("production_orders"), controllers.GetRequirementPreview)
		workOrderGroup.GET("/:id", middleware.PermissionRequired("production_orders:view"), middleware.DataScope("production_orders"), controllers.GetWorkOrder)
		workOrderGroup.POST("", middleware.PermissionRequired("production_orders:create"), controllers.CreateWorkOrder)
		workOrderGroup.POST("/:id/issue", middleware.PermissionRequired("production_orders:issue"), controllers.IssueWorkOrder)
		workOrderGroup.POST("/:id/report", middleware.PermissionRequired("production_orders:report"), controllers.ReportWorkOrder)
		workOrderGroup.PUT("/:id/status", middleware.PermissionRequired("production_orders:edit"), controllers.ChangeWorkOrderStatus)
		workOrderGroup.POST("/:id/inbound", middleware.PermissionRequired("inbound_orders:create"), controllers.WorkOrderInbound)
	}

	// ==================== I-2 质检 ====================
	qcItemGroup := protected.Group("/qc-items")
	{
		qcItemGroup.GET("", middleware.PermissionRequired("qc_items:view"), middleware.DataScope("qc_items"), controllers.GetQcItemList)
		qcItemGroup.POST("", middleware.PermissionRequired("qc_items:edit"), controllers.CreateQcItem)
		qcItemGroup.PUT("/:id", middleware.PermissionRequired("qc_items:edit"), controllers.UpdateQcItem)
	}
	qcSchemeGroup := protected.Group("/qc-schemes")
	{
		qcSchemeGroup.GET("", middleware.PermissionRequired("qc_schemes:view"), middleware.DataScope("qc_schemes"), controllers.GetQcSchemeList)
		qcSchemeGroup.GET("/:id", middleware.PermissionRequired("qc_schemes:view"), middleware.DataScope("qc_schemes"), controllers.GetQcScheme)
		qcSchemeGroup.POST("", middleware.PermissionRequired("qc_schemes:edit"), controllers.CreateQcScheme)
		qcSchemeGroup.PUT("/:id/submit", middleware.PermissionRequired("qc_schemes:edit"), controllers.SubmitQcScheme)
		qcSchemeGroup.PUT("/:id/approve", middleware.PermissionRequired("qc_schemes:approve"), controllers.ApproveQcScheme)
	}
	inspectionGroup := protected.Group("/qc-inspections")
	{
		inspectionGroup.GET("", middleware.PermissionRequired("qc_inspections:view"), middleware.DataScope("qc_inspections"), controllers.GetInspectionList)
		inspectionGroup.GET("/:id", middleware.PermissionRequired("qc_inspections:view"), middleware.DataScope("qc_inspections"), controllers.GetInspection)
		inspectionGroup.POST("", middleware.PermissionRequired("qc_inspections:create"), controllers.CreateInspection)
		inspectionGroup.PUT("/:id", middleware.PermissionRequired("qc_inspections:edit"), controllers.SaveInspection)
		inspectionGroup.PUT("/:id/complete", middleware.PermissionRequired("qc_inspections:edit"), controllers.CompleteInspection)
		inspectionGroup.PUT("/:id/approve", middleware.PermissionRequired("qc_inspections:approve"), controllers.ApproveInspection)
	}
	nonconformityGroup := protected.Group("/nonconformities")
	{
		nonconformityGroup.GET("", middleware.PermissionRequired("nonconformities:view"), middleware.DataScope("nonconformities"), controllers.GetNonconformityList)
		nonconformityGroup.PUT("/:id/approve", middleware.PermissionRequired("nonconformities:approve"), controllers.ApproveNonconformity)
	}

	// ==================== I-2 入库单 ====================
	inboundGroup := protected.Group("/inbound-orders")
	{
		inboundGroup.GET("", middleware.PermissionRequired("inbound_orders:view"), middleware.DataScope("inbound_orders"), controllers.GetInboundList)
		inboundGroup.GET("/:id", middleware.PermissionRequired("inbound_orders:view"), middleware.DataScope("inbound_orders"), controllers.GetInbound)
		inboundGroup.POST("", middleware.PermissionRequired("inbound_orders:create"), controllers.CreateInbound)
		inboundGroup.PUT("/:id/confirm", middleware.PermissionRequired("inbound_orders:edit"), controllers.ConfirmInbound)
	}

	// ==================== I-1 鲜果收购 ====================
	receiptGroup := protected.Group("/purchase-receipts")
	{
		receiptGroup.GET("", middleware.PermissionRequired("purchase_receipts:view"), controllers.GetPurchaseReceiptList)
		receiptGroup.GET("/export/inspection", middleware.PermissionRequired("purchase_receipts:export"), controllers.ExportInspectionRecords)
		receiptGroup.POST("/sync", middleware.PermissionRequired("purchase_receipts:create"), controllers.SyncPurchaseReceipts)
		receiptGroup.GET("/:id", middleware.PermissionRequired("purchase_receipts:view"), controllers.GetPurchaseReceipt)
		receiptGroup.POST("", middleware.PermissionRequired("purchase_receipts:create"), controllers.CreatePurchaseReceipt)
		receiptGroup.PUT("/:id", middleware.PermissionRequired("purchase_receipts:edit"), controllers.UpdatePurchaseReceipt)
		receiptGroup.PUT("/:id/inspect", middleware.PermissionRequired("purchase_receipts:audit"), controllers.InspectPurchaseReceipt)
		receiptGroup.PUT("/:id/approve-weight", middleware.PermissionRequired("purchase_receipts:audit"), controllers.ApproveLargeWeight)
		receiptGroup.PUT("/:id/void", middleware.PermissionRequired("purchase_receipts:void"), controllers.VoidPurchaseReceipt)
	}

	settlementGroup := protected.Group("/settlements")
	{
		settlementGroup.GET("", middleware.PermissionRequired("settlements:view"), controllers.GetSettlementList)
		settlementGroup.GET("/:id", middleware.PermissionRequired("settlements:view"), controllers.GetSettlement)
		settlementGroup.POST("", middleware.PermissionRequired("settlements:create"), controllers.CreateSettlement)
		settlementGroup.PUT("/:id/audit", middleware.PermissionRequired("settlements:audit"), controllers.AuditSettlement)
		settlementGroup.PUT("/:id/payments", middleware.PermissionRequired("settlements:pay"), controllers.AddSettlementPayment)
	}

	reportGroup := protected.Group("/reports")
	{
		reportGroup.GET("/purchase/daily", middleware.PermissionRequired("reports:view"), controllers.GetPurchaseReport)
	}

	// 【gen:routes】

	// 静态托管前端产物（dist/dist-mobile 存在时启用，SPA 回退）
	setupStaticServing(r)
}
