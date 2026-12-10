import { createRouter, createWebHistory } from 'vue-router'
import Layout from '@/layout/Layout.vue'
import { useAppStore } from '@/stores/app'

// 登录后的默认落地页：仪表盘优先；没有仪表盘权限时，按侧边栏顺序取第一个有权限的叶子。
// 不能写死 /system/user：现场角色（过磅员/仓管/品控）没有用户管理权限，会直接落到 403。
function firstAccessiblePath() {
  const app = useAppStore()
  const root = routes.find((r) => r.path === '/')
  const groups = (root && root.children) || []

  for (const node of groups) {
    if (node.meta?.hidden) continue
    // 独立菜单（仪表盘）没有 children，权限码直接挂在节点上。
    if (node.meta?.standalone) {
      if (!node.meta.permission || app.hasPermission(node.meta.permission)) {
        return '/' + String(node.path || '').replace(/^\//, '')
      }
      continue
    }
    for (const leaf of node.children || []) {
      if (leaf.meta?.hidden) continue
      const code = leaf.meta?.permission
      if (code && !app.hasPermission(code)) continue
      const full = '/' + [node.path, leaf.path].filter(Boolean).join('/').replace(/\/+/g, '/')
      return full
    }
  }
  return '/403'
}

function defaultLanding() {
  // 未登录时不要先解析权限：直接交给路由守卫去登录页，避免 / 被重定向到 403。
  if (!localStorage.getItem('token')) return '/login'
  return firstAccessiblePath()
}

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { title: '登录' },
  },
  {
    path: '/',
    component: Layout,
    redirect: () => defaultLanding(),
    children: [
      {
        // 仪表盘：登录默认落地页。meta.standalone 让侧边栏渲染为单入口，
        // 不再出现「经营看板 > 老板驾驶舱」两级菜单（menu-grouping 为首页/工作台预留）。
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: { title: '仪表盘', icon: 'DataBoard', permission: 'reports:view', standalone: true },
      },
      {
        // 基础资料分组：主数据维护入口（menu-grouping：分组容器 + 叶子页面）
        path: 'master',
        meta: { title: '基础资料', icon: 'Files' },
        redirect: '/master/material',
        children: [
          {
            path: 'material',
            name: 'MasterMaterial',
            component: () => import('@/views/master/material/index.vue'),
            meta: { title: '物料管理', icon: 'Box', permission: 'materials:view' },
          },
          {
            path: 'supplier',
            name: 'MasterSupplier',
            component: () => import('@/views/master/supplier/index.vue'),
            meta: { title: '供应商/农户', icon: 'Van', permission: 'suppliers:view' },
          },
          {
            path: 'client',
            name: 'MasterCustomer',
            component: () => import('@/views/master/client/index.vue'),
            meta: { title: '客户管理', icon: 'UserFilled', permission: 'customers:view' },
          },
          {
            path: 'warehouse',
            name: 'MasterWarehouse',
            component: () => import('@/views/master/warehouse/index.vue'),
            meta: { title: '仓库/库位', icon: 'OfficeBuilding', permission: 'warehouses:view' },
          },
          {
            path: 'pool',
            name: 'MasterPool',
            component: () => import('@/views/master/pool/index.vue'),
            meta: { title: '腌制池台账', icon: 'Coin', permission: 'pools:view' },
          },
          {
            path: 'price',
            name: 'MasterPrice',
            component: () => import('@/views/master/price/index.vue'),
            meta: { title: '收购价格表', icon: 'Money', permission: 'purchase_prices:view' },
          },
          {
            path: 'process',
            name: 'MasterProcess',
            component: () => import('@/views/master/process/index.vue'),
            meta: { title: '工序模板', icon: 'SetUp', permission: 'process_templates:view' },
          },
          {
            path: 'batch-map',
            name: 'MasterBatchMap',
            component: () => import('@/views/master/batch-map/index.vue'),
            meta: { title: '历史批次映射', icon: 'Connection', permission: 'batch_mappings:view' },
          },
        ],
      },
      {
        // 收购分组：鲜果收购、结算与日报（menu-grouping：分组容器 + 叶子页面）
        path: 'purchase',
        meta: { title: '鲜果收购', icon: 'ShoppingCart' },
        redirect: '/purchase/receipt',
        children: [
          {
            path: 'receipt',
            name: 'PurchaseReceipt',
            component: () => import('@/views/purchase/receipt/index.vue'),
            meta: { title: '收购单', icon: 'Tickets', permission: 'purchase_receipts:view' },
          },
          {
            path: 'settlement',
            name: 'PurchaseSettlement',
            component: () => import('@/views/purchase/settlement/index.vue'),
            meta: { title: '收购结算', icon: 'Money', permission: 'settlements:view' },
          },
          {
            path: 'report',
            name: 'PurchaseReport',
            component: () => import('@/views/purchase/report/index.vue'),
            meta: { title: '收购日报', icon: 'DataLine', permission: 'reports:view' },
          },
        ],
      },
      {
        // 库存分组：批次台账与盘点（menu-grouping：分组容器 + 叶子页面）
        path: 'inventory',
        meta: { title: '批次库存', icon: 'Box' },
        redirect: '/inventory/batch',
        children: [
          {
            path: 'batch',
            name: 'InventoryBatch',
            component: () => import('@/views/inventory/batch/index.vue'),
            meta: { title: '批次台账', icon: 'TakeawayBox', permission: 'inventory:view' },
          },
          {
            path: 'check',
            name: 'InventoryCheck',
            component: () => import('@/views/inventory/check/index.vue'),
            meta: { title: '库存盘点', icon: 'DocumentChecked', permission: 'inventory:view' },
          },
        ],
      },
      {
        // 生产分组：池、配方、工单、入库（menu-grouping：分组容器 + 叶子页面）
        path: 'production',
        meta: { title: '生产管理', icon: 'SetUp' },
        redirect: '/production/pool',
        children: [
          { path: 'pool', name: 'PoolBoard', component: () => import('@/views/production/pool/index.vue'), meta: { title: '池位看板', icon: 'Grid', permission: 'pools:view' } },
          { path: 'pool/abnormals', name: 'PoolAbnormals', component: () => import('@/views/production/pool/abnormals.vue'), meta: { title: '池异常单', icon: 'Warning', permission: 'pools:view' } },
          { path: 'pool/:id', name: 'PoolBatchDetail', component: () => import('@/views/production/pool/detail.vue'), meta: { title: '在池批次详情', icon: 'Document', permission: 'pools:view', hidden: true } },
          { path: 'recipes', name: 'RecipeList', component: () => import('@/views/production/recipes/index.vue'), meta: { title: '配方管理', icon: 'Notebook', permission: 'recipes:view' } },
          { path: 'recipes/:id', name: 'RecipeDetail', component: () => import('@/views/production/recipes/detail.vue'), meta: { title: '配方详情', icon: 'Document', permission: 'recipes:view', hidden: true } },
          { path: 'orders', name: 'WorkOrderList', component: () => import('@/views/production/orders/index.vue'), meta: { title: '生产工单', icon: 'Tickets', permission: 'production_orders:view' } },
          { path: 'inbound', name: 'InboundList', component: () => import('@/views/production/inbound/index.vue'), meta: { title: '入库单', icon: 'Box', permission: 'inbound_orders:view' } },
        ],
      },
      {
        path: 'quality',
        meta: { title: '质检管理', icon: 'Stamp' },
        redirect: '/quality/inspections',
        children: [
          { path: 'inspections', name: 'QcInspection', component: () => import('@/views/quality/inspections/index.vue'), meta: { title: '检验单', icon: 'DocumentChecked', permission: 'qc_inspections:view' } },
          { path: 'items', name: 'QcItem', component: () => import('@/views/quality/items/index.vue'), meta: { title: '检验项目库', icon: 'List', permission: 'qc_items:view' } },
          { path: 'schemes', name: 'QcScheme', component: () => import('@/views/quality/schemes/index.vue'), meta: { title: '检验方案', icon: 'Document', permission: 'qc_schemes:view' } },
          { path: 'nonconformities', name: 'Nonconformity', component: () => import('@/views/quality/nonconformities/index.vue'), meta: { title: '不合格处置', icon: 'Warning', permission: 'nonconformities:view' } },
        ],
      },
      {
        // 系统管理分组：纯容器，无 component/name，仅承载子路由（见 menu-grouping D1/D2）
        path: 'system',
        meta: { title: '系统管理', icon: 'Setting' },
        // 系统管理下没有「首页」叶子（path: ''），故用 redirect 兜底直达 /system 的访问
        // 不被 404——满足 menu-grouping ESLint 规则「分组可达」要求。
        redirect: '/system/user',
        children: [
          {
            path: 'dept',
            name: 'SystemDept',
            component: () => import('@/views/system/dept/index.vue'),
            meta: { title: '部门管理', icon: 'OfficeBuilding', permission: 'departments:view' },
          },
          {
            path: 'user',
            name: 'SystemUser',
            component: () => import('@/views/system/user/index.vue'),
            meta: { title: '用户管理', icon: 'User', permission: 'users:view' },
          },
          {
            path: 'role',
            name: 'SystemRole',
            component: () => import('@/views/system/role/index.vue'),
            meta: { title: '角色管理', icon: 'UserFilled', permission: 'roles:view' },
          },
          {
            path: 'permission',
            name: 'SystemPermission',
            component: () => import('@/views/system/permission/index.vue'),
            meta: { title: '权限管理', icon: 'Key', permission: 'permissions:view' },
          },
          {
            path: 'dict',
            name: 'SystemDict',
            component: () => import('@/views/system/dict/index.vue'),
            meta: { title: '字典管理', icon: 'Collection', permission: 'dict:view' },
          },
          {
            path: 'log',
            name: 'SystemLog',
            component: () => import('@/views/system/log/index.vue'),
            meta: { title: '操作日志', icon: 'Document', permission: 'logs:view' },
          },
          {
            path: 'demo',
            name: 'SystemDemo',
            component: () => import('@/views/system/demo/index.vue'),
            meta: { title: '演示配置', icon: 'Switch', permission: 'demo_config:view' },
          },
        ],
      },
      // 【gen:route】
    ],
  },
  {
    path: '/403',
    name: 'Forbidden',
    component: () => import('@/views/ErrorPage.vue'),
    meta: { title: '无权限', code: 403 },
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/ErrorPage.vue'),
    meta: { title: '页面不存在', code: 404 },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

// 路由守卫
router.beforeEach((to, from, next) => {
  // 系统名称优先取后端配置，路由守卫早于 store 初始化时用安全兜底
  const appStore = useAppStore()
  const systemName = appStore.systemName || '管理系统'
  document.title = (to.meta.title ? to.meta.title + ' - ' : '') + systemName
  const token = localStorage.getItem('token')

  // 白名单：登录页与错误页无条件放行。必须放在权限判断之前，
  // 否则 /403 页面本身会因「无权限」再次被重定向到 /403，形成死循环（见 design D5）。
  if (to.path === '/login' || to.path === '/403') {
    if (to.path === '/login' && token) {
      next('/')
    } else {
      next()
    }
    return
  }

  // 未登录访问受保护路由 → 登录页
  if (!token) {
    next('/login')
    return
  }

  // 已登录访问声明了权限码的路由 → 无权限则进 403
  const required = to.meta && to.meta.permission
  if (required && !appStore.hasPermission(required)) {
    next('/403')
    return
  }

  next()
})

export default router
