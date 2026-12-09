import request from '@/utils/request'

// 认证
// config 可传 { skipGlobalError: true }：错误由调用方自行呈现，豁免全局 toast 与
// 「登录已过期」弹窗，避免登录页同一条消息既弹 toast 又显示在表单内联错误区
export const login = (data, config = {}) => request.post('/auth/login', data, config)
export const logout = () => request.post('/auth/logout')
export const getUserInfo = () => request.get('/auth/info')
export const changePassword = (data) => request.put('/auth/password', data)

// 系统信息
export const getSystemInfo = () => request.get('/system/info')

// 字典
export const getDictItemsByCode = (code) => request.get(`/dict/code/${code}`)

// 工作台（登录后的落地页：今日统计 + 快捷操作，见 mobile/CLAUDE.md 第 1 节）
export const getDashboardSummary = () => request.get('/dashboard/summary')

// 用户
export const getUserList = (params) => request.get('/users', { params })
export const createUser = (data) => request.post('/users', data)
export const getAllRoles = () => request.get('/roles/all')
export const getDepartmentTree = () => request.get('/departments/tree')

// 鲜果收购（移动端只做开单、列表、详情三页）
export const getReceiptList = (params) => request.get('/purchase-receipts', { params })
export const getReceipt = (id) => request.get(`/purchase-receipts/${id}`)
export const createReceipt = (data) => request.post('/purchase-receipts', data)
export const syncReceipts = (items) => request.post('/purchase-receipts/sync', { items })
export const getSupplierOptions = (params) => request.get('/suppliers/options', { params })
export const getMaterialOptions = (params) => request.get('/materials/options', { params })
export const quotePrice = (params) => request.get('/purchase-prices/quote', { params })

// I-2 池与生产
export const getPoolBatchList = (params) => request.get('/pool-batches', { params })
export const getPoolBatch = (id) => request.get(`/pool-batches/${id}`)
export const addPoolOperation = (id, data) => request.post(`/pool-batches/${id}/operations`, data)
export const createPoolInspection = (id) => request.post(`/pool-batches/${id}/inspections`)
export const getWorkOrderList = (params) => request.get('/production-orders', { params })
export const getWorkOrder = (id) => request.get(`/production-orders/${id}`)
export const reportWorkOrder = (id, data) => request.post(`/production-orders/${id}/report`, data)
export const getPoolOptions = (params) => request.get('/pools/options', { params })
export const createPoolBatch = (data) => request.post('/pool-batches', data)
export const createPoolOutbound = (id, data) => request.post(`/pool-batches/${id}/outbound`, data)
export const getInventoryBatchList = (params) => request.get('/inventory/batches', { params })
export const createPoolAbnormal = (id, data) => request.post(`/pool-batches/${id}/abnormals`, data)
