import { createRouter, createWebHistory } from 'vue-router'

// meta 约定（见 mobile/CLAUDE.md 第 1 节）：
//   title      页面标题
//   tabbar     是否显示底部导航：只有一级页面（工作台/我的）为 true，
//              新增/列表这类流程页为 false——中途误触 tab 会丢表单
//   permission 进入该页所需权限码；前端只做「藏入口」，后端仍会校验
const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { title: '登录' },
  },
  {
    path: '/',
    name: 'Home',
    component: () => import('@/views/Home.vue'),
    meta: { title: '工作台', tabbar: true },
  },
  {
    path: '/mine',
    name: 'Mine',
    component: () => import('@/views/Mine.vue'),
    meta: { title: '我的', tabbar: true },
  },
  // 业务页：工作台的快捷操作指向这里（config/workbench.js 登记后才有入口）
  {
    path: '/system/user/list',
    name: 'UserList',
    component: () => import('@/views/system/UserList.vue'),
    meta: { title: '用户列表', permission: 'users:view' },
  },
  {
    path: '/purchase/create',
    name: 'PurchaseCreate',
    component: () => import('@/views/purchase/Create.vue'),
    meta: { title: '收购开单', permission: 'purchase_receipts:create' },
  },
  {
    path: '/purchase/list',
    name: 'PurchaseList',
    component: () => import('@/views/purchase/List.vue'),
    meta: { title: '收购单', permission: 'purchase_receipts:view' },
  },
  {
    path: '/purchase/detail/:id',
    name: 'PurchaseDetail',
    component: () => import('@/views/purchase/Detail.vue'),
    meta: { title: '收购单详情', permission: 'purchase_receipts:view' },
  },
  {
    path: '/production/pool',
    name: 'PoolWork',
    component: () => import('@/views/production/Pool.vue'),
    meta: { title: '池位作业', permission: 'pools:view' },
  },
  {
    path: '/production/pool-in',
    name: 'PoolIn',
    component: () => import('@/views/production/PoolIn.vue'),
    meta: { title: '鲜果入池', permission: 'pools:edit' },
  },
  {
    path: '/production/pool-out',
    name: 'PoolOut',
    component: () => import('@/views/production/PoolOut.vue'),
    meta: { title: '出池', permission: 'pools:edit' },
  },
  {
    path: '/production/report',
    name: 'WorkReport',
    component: () => import('@/views/production/Report.vue'),
    meta: { title: '工序报工', permission: 'production_orders:report' },
  },
  {
    path: '/system/user/create',
    name: 'UserCreate',
    component: () => import('@/views/system/UserCreate.vue'),
    meta: { title: '新增用户', permission: 'users:create' },
  },
]

const router = createRouter({
  // history base 取自 vite base（import.meta.env.BASE_URL）：
  //   build 时 = '/m/'（与产物静态资源前缀一致，后端在 /m/ 子路径托管）
  //   dev    时 = '/'（直接访问 http://localhost:5174/）
  // base 是 vite.config.js 里的唯一配置点，此处禁止手写死值以免两处漂移。
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
})

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token')
  if (to.path === '/login') {
    if (token) {
      next('/')
    } else {
      next()
    }
  } else {
    if (!token) {
      next('/login')
    } else {
      next()
    }
  }
})

export default router
