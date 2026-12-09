import request from '@/utils/request'

// ==================== 认证 ====================
// config 可传 { skipGlobalError: true }：错误由调用方自行呈现，豁免全局 toast 与
// 「登录已过期」弹窗，避免登录页同一条消息既弹 toast 又显示在表单内联错误区
export const login = (data, config = {}) => request.post('/auth/login', data, config)
export const logout = () => request.post('/auth/logout')
export const getUserInfo = () => request.get('/auth/info')
export const changePassword = (data) => request.put('/auth/password', data)

// ==================== 用户管理 ====================
export const getUserList = (params) => request.get('/users', { params })
export const getUser = (id) => request.get(`/users/${id}`)
export const createUser = (data) => request.post('/users', data)
export const updateUser = (id, data) => request.put(`/users/${id}`, data)
export const deleteUser = (id) => request.delete(`/users/${id}`)
export const resetPassword = (id, data) => request.put(`/users/${id}/password`, data)
export const toggleUserStatus = (id, data) => request.put(`/users/${id}/status`, data)

// ==================== 角色管理 ====================
export const getRoleList = (params) => request.get('/roles', { params })
export const getAllRoles = () => request.get('/roles/all')
export const getRole = (id) => request.get(`/roles/${id}`)
export const createRole = (data) => request.post('/roles', data)
export const updateRole = (id, data) => request.put(`/roles/${id}`, data)
export const deleteRole = (id) => request.delete(`/roles/${id}`)
// 角色数据范围：本期一套配置落在 resource='*'，该字段不出现在界面上（见 design 三）
// 无规则时后端返回 { resource: '*', scope: '', dept_ids: [] }
export const getRoleDataScope = (roleId) => request.get(`/roles/${roleId}/data-scope`)
export const setRoleDataScope = (roleId, data) => request.put(`/roles/${roleId}/data-scope`, data)

// ==================== 部门管理 ====================
// 部门树是部门选择器的唯一数据源：用户页与角色「自定义部门数据」都必须复用
// getDepartmentTree()，不得再定义第二套取数函数（避免两份树不同步）。
export const getDepartmentTree = () => request.get('/departments/tree')
export const createDepartment = (data) => request.post('/departments', data)
export const updateDepartment = (id, data) => request.put(`/departments/${id}`, data)
export const deleteDepartment = (id) => request.delete(`/departments/${id}`)

// ==================== 权限管理 ====================
export const getPermissionList = (params) => request.get('/permissions', { params })
export const getAllPermissions = () => request.get('/permissions/all')
export const getPermission = (id) => request.get(`/permissions/${id}`)
export const createPermission = (data) => request.post('/permissions', data)
export const updatePermission = (id, data) => request.put(`/permissions/${id}`, data)
export const deletePermission = (id) => request.delete(`/permissions/${id}`)
export const getRolePermissions = (roleID) => request.get(`/permissions/role/${roleID}`)
export const assignPermissionsToRole = (roleID, data) => request.post(`/permissions/role/${roleID}/assign`, data)

// ==================== 字典管理 ====================
export const getDictTypeList = (params) => request.get('/dict/types', { params })
export const getDictType = (id) => request.get(`/dict/types/${id}`)
export const createDictType = (data) => request.post('/dict/types', data)
export const updateDictType = (id, data) => request.put(`/dict/types/${id}`, data)
export const deleteDictType = (id) => request.delete(`/dict/types/${id}`)
export const getDictItemList = (params) => request.get('/dict/items', { params })
export const createDictItem = (data) => request.post('/dict/items', data)
export const updateDictItem = (id, data) => request.put(`/dict/items/${id}`, data)
export const deleteDictItem = (id) => request.delete(`/dict/items/${id}`)
export const getDictItemsByCode = (code) => request.get(`/dict/code/${code}`)
// 单类型导出 / 下载导入模板（响应为 blob 文件）
export const exportDictItems = (id, params) => request.get(`/dict/types/${id}/items/export`, { params, responseType: 'blob' })
// 全量导出（多 sheet，响应为 blob 文件）
export const exportAllDictTypes = (params) => request.get('/dict/types/export', { params, responseType: 'blob' })
// 上传 xlsx 按 value 覆盖合并导入
export const importDictItems = (id, formData) => request.post(`/dict/types/${id}/items/import`, formData)

// ==================== 日志管理 ====================
export const getOperationLogList = (params) => request.get('/logs/operation', { params })
export const getLoginLogList = (params) => request.get('/logs/login', { params })

// ==================== 系统信息 ====================
export const getSystemInfo = () => request.get('/system/info')

// ==================== 附件 ====================
// 附件按 owner_type + owner_id 挂在业务对象上；上传/下载权限由后端按归属类型校验。
export const getAttachments = (params) => request.get('/attachments', { params })
export const uploadAttachment = (formData) => request.post('/attachments', formData)
export const downloadAttachment = (id) => request.get(`/attachments/${id}`, { responseType: 'blob' })

// ==================== I-1 基础资料 ====================
// 物料
export const getMaterialList = (params) => request.get('/materials', { params })
export const getMaterial = (id) => request.get(`/materials/${id}`)
export const getMaterialOptions = (params) => request.get('/materials/options', { params })
export const createMaterial = (data) => request.post('/materials', data)
export const updateMaterial = (id, data) => request.put(`/materials/${id}`, data)
export const deleteMaterial = (id) => request.delete(`/materials/${id}`)
export const setMaterialStatus = (id, data) => request.put(`/materials/${id}/status`, data)
export const getMaterialTemplate = () => request.get('/materials/import-template', { responseType: 'blob' })
export const exportMaterials = (params) => request.get('/materials/export', { params, responseType: 'blob' })
export const importMaterials = (formData) => request.post('/materials/import', formData)

// 供应商
export const getSupplierList = (params) => request.get('/suppliers', { params })
export const getSupplier = (id) => request.get(`/suppliers/${id}`)
export const getSupplierOptions = (params) => request.get('/suppliers/options', { params })
export const createSupplier = (data) => request.post('/suppliers', data)
export const updateSupplier = (id, data) => request.put(`/suppliers/${id}`, data)
export const deleteSupplier = (id) => request.delete(`/suppliers/${id}`)
export const setSupplierStatus = (id, data) => request.put(`/suppliers/${id}/status`, data)
export const getSupplierTemplate = () => request.get('/suppliers/import-template', { responseType: 'blob' })
export const importSuppliers = (formData) => request.post('/suppliers/import', formData)
export const getSupplierEvaluations = (supplierId) => request.get(`/suppliers/${supplierId}/evaluations`)
export const createSupplierEvaluation = (supplierId, data) => request.post(`/suppliers/${supplierId}/evaluations`, data)

// 客户
export const getCustomerList = (params) => request.get('/customers', { params })
export const getCustomer = (id) => request.get(`/customers/${id}`)
export const getCustomerOptions = () => request.get('/customers/options')
export const createCustomer = (data) => request.post('/customers', data)
export const updateCustomer = (id, data) => request.put(`/customers/${id}`, data)
export const deleteCustomer = (id) => request.delete(`/customers/${id}`)

// 仓库 / 库位
export const getWarehouseList = (params) => request.get('/warehouses', { params })
export const getWarehouse = (id) => request.get(`/warehouses/${id}`)
export const getWarehouseOptions = (params) => request.get('/warehouses/options', { params })
export const createWarehouse = (data) => request.post('/warehouses', data)
export const updateWarehouse = (id, data) => request.put(`/warehouses/${id}`, data)
export const deleteWarehouse = (id) => request.delete(`/warehouses/${id}`)
export const getWarehouseLocations = (params) => request.get('/warehouses/locations', { params })
export const createWarehouseLocation = (data) => request.post('/warehouses/locations', data)
export const deleteWarehouseLocation = (id) => request.delete(`/warehouses/locations/${id}`)

// 腌制池
export const getPoolList = (params) => request.get('/pools', { params })
export const getPool = (id) => request.get(`/pools/${id}`)
export const getPoolOptions = (params) => request.get('/pools/options', { params })
export const getPoolStats = () => request.get('/pools/stats')
export const createPool = (data) => request.post('/pools', data)
export const updatePool = (id, data) => request.put(`/pools/${id}`, data)
export const getPoolTemplate = () => request.get('/pools/import-template', { responseType: 'blob' })
export const importPools = (formData) => request.post('/pools/import', formData)

// 收购价格表
export const getPriceList = (params) => request.get('/purchase-prices', { params })
export const getPrice = (id) => request.get(`/purchase-prices/${id}`)
export const createPrice = (data) => request.post('/purchase-prices', data)
export const updatePrice = (id, data) => request.put(`/purchase-prices/${id}`, data)
export const deletePrice = (id) => request.delete(`/purchase-prices/${id}`)
export const submitPrice = (id) => request.put(`/purchase-prices/${id}/submit`)
export const approvePrice = (id) => request.put(`/purchase-prices/${id}/approve`)
export const voidPrice = (id) => request.put(`/purchase-prices/${id}/void`)
export const quotePrice = (params) => request.get('/purchase-prices/quote', { params })

// 工序模板
export const getProcessList = (params) => request.get('/process-templates', { params })
export const getProcessTemplate = (id) => request.get(`/process-templates/${id}`)
export const createProcessTemplate = (data) => request.post('/process-templates', data)
export const newProcessVersion = (id) => request.post(`/process-templates/${id}/version`)
export const updateProcessTemplate = (id, data) => request.put(`/process-templates/${id}`, data)
export const publishProcessTemplate = (id) => request.put(`/process-templates/${id}/publish`)
export const disableProcessTemplate = (id) => request.put(`/process-templates/${id}/disable`)
export const deleteProcessTemplate = (id) => request.delete(`/process-templates/${id}`)

// 历史批次映射 / 期初库存
export const getBatchMappingList = (params) => request.get('/batch-mappings', { params })
export const resolveBatchMapping = (params) => request.get('/batch-mappings/resolve', { params })
export const createBatchMapping = (data) => request.post('/batch-mappings', data)
export const updateBatchMapping = (id, data) => request.put(`/batch-mappings/${id}`, data)
export const deleteBatchMapping = (id) => request.delete(`/batch-mappings/${id}`)
export const getBatchMappingTemplate = () => request.get('/batch-mappings/import-template', { responseType: 'blob' })
export const importBatchMappings = (formData) => request.post('/batch-mappings/import', formData)
export const getInitialBatchTemplate = () => request.get('/inventory/initial-template', { responseType: 'blob' })
export const importInitialBatches = (formData) => request.post('/inventory/initial-import', formData)

// ===== 鲜果收购 =====
export const getReceiptList = (params) => request.get('/purchase-receipts', { params })
export const getReceipt = (id) => request.get(`/purchase-receipts/${id}`)
export const createReceipt = (data) => request.post('/purchase-receipts', data)
export const updateReceipt = (id, data) => request.put(`/purchase-receipts/${id}`, data)
export const inspectReceipt = (id, data) => request.put(`/purchase-receipts/${id}/inspect`, data)
export const approveLargeWeight = (id, data) => request.put(`/purchase-receipts/${id}/approve-weight`, data)
export const voidReceipt = (id, data) => request.put(`/purchase-receipts/${id}/void`, data)
export const syncReceipts = (items) => request.post('/purchase-receipts/sync', { items })
export const exportInspection = (params) =>
  request.get('/purchase-receipts/export/inspection', { params, responseType: 'blob' })

// ===== 结算 =====
export const getSettlementList = (params) => request.get('/settlements', { params })
export const getSettlement = (id) => request.get(`/settlements/${id}`)
export const createSettlement = (data) => request.post('/settlements', data)
export const auditSettlement = (id, data) => request.put(`/settlements/${id}/audit`, data)
export const addSettlementPayment = (id, data) => request.put(`/settlements/${id}/payments`, data)

// ===== 驾驶舱 =====
export const getCockpit = () => request.get('/dashboard/cockpit')

// ===== 报表 =====
export const getPurchaseDaily = (params) => request.get('/reports/purchase/daily', { params })

// ===== 批次库存 =====
export const getInventoryBatchList = (params) => request.get('/inventory/batches', { params })
export const getInventoryBatch = (id) => request.get(`/inventory/batches/${id}`)
export const freezeInventoryBatch = (id, data) => request.put(`/inventory/batches/${id}/freeze`, data)
export const exportInventoryBatches = (params) =>
  request.get('/inventory/batches/export', { params, responseType: 'blob' })
export const getInventoryCheckList = (params) => request.get('/inventory/checks', { params })
export const getInventoryCheck = (id) => request.get(`/inventory/checks/${id}`)
export const createInventoryCheck = (data) => request.post('/inventory/checks', data)
export const saveInventoryCheck = (id, data) => request.put(`/inventory/checks/${id}`, data)
export const approveInventoryCheck = (id) => request.put(`/inventory/checks/${id}/approve`)
