# 导航地图 — 哪类代码在哪个文件

AI 定位代码时**先读本文件**，不要用 `find` 盲扫。这是「上下文最优」的关键：知道去哪读，就不用全局加载。

## 核心原则

- **范例**：新增业务模块只看 `backend/_example/`（黄金路径唯一范例）。
- **历史模块**：`views/system/` 五件套与 `backend/` 下对应的 system 模块是**历史代码，已互相漂移，禁止作为模仿对象**。

## 新模块命名约定

`make gen name=asset` 时模块名是单数，但**路由路径与权限码前缀统一用复数**：

| 位置 | 形态 | 示例 |
|---|---|---|
| 模块名 / 前端目录 | 单数 | `asset`、`views/asset/index.vue` |
| 后端路由路径 | 复数 | `/assets` |
| 前端分组 path（自建时） | 复数 | `assets` |
| 前端叶子 path（自建时） | 空串 | `''`（首叶子 path:''，URL 为 `/assets`） |
| 前端叶子 path（注入时） | 复数 | `asset_categories`（URL 为 `/<group>/<复数>`） |
| 权限码前缀 | 复数 | `assets:view` / `assets:create` / `assets:edit` / `assets:delete` |
| Go 标识符 | PascalCase | `Asset`、`GetAssetList` |

复数规则由 `backend/scripts/pluralize.sh` 统一产出（s/x/z/ch/sh → +es，辅音+y → ies，其余 +s）。
它是生成器与 guard 测试的共同单一真相，**不要在别处另写一套规则**。

> **菜单结构**：前端 `router/index.js` 的 `path: '/'` children 是两级（分组 + 叶子），
> 不是一级平铺。新增菜单 MUST 归入分组（`make gen group=` 或按 `menu-grouping` 结构手写），
> 由 ESLint 自定义规则 `eslint-rules/menu-group.js` 强制（`make lint` 报红）。

## 后端（backend/）

| 我要做 | 去这里 | 关键说明 |
|---|---|---|
| 新增一个业务模块 | `make gen name=<模块名>` | 从 `_example/` 生成三层骨架，并自动注入路由、AutoMigrate、权限码、前端页面/API/路由 |
| 理解分层范式 | `backend/_example/{models,services,controllers}/` | 唯一标准答案 |
| 加一条路由 | `backend/router/router.go` | 受保护路由挂 `PermissionRequired`，其权限码 MUST 已在 `initBaseData` 注册（有护栏） |
| 建表/迁移 | `backend/database/database.go` | `AutoMigrate` + `initBaseData`（权限按 code 幂等补齐） |
| 复数化规则 | `backend/scripts/pluralize.sh` | 路由路径与权限码前缀的单一真相 |
| 鉴权中间件 | `backend/middleware/{jwt,permission,logger}.go` | JWT / RBAC / 操作日志 |
| 统一响应 | `backend/utils/response.go` | `Success`/`Fail`/`SuccessPage` 等 |
| 单据号/流水号 | `backend/services/serial.go` + `backend/utils/serial.go` | 业务在 init 里 `RegisterSerial` 登记一行，事务内用 `Next` / `NextOrRetry` 取号；`DayRange` 是半开日界 |
| 分页/过滤查询 | `backend/services/query.go` | `Paginate[T]` + `FilterEq/Like/Range/In`；条件必须叠加在同一个 query 上（Count/Find 复用，total 不越权），区间是半开 `[start,end)` |
| 架构护栏 | `backend/internal/guard/guard_test.go` | 分层铁律等约束的静态检查 |

## 前端（frontend/src/）

| 我要做 | 去这里 | 关键说明 |
|---|---|---|
| 新增页面 | `views/<domain>/index.vue` | `make gen` 会自动生成 |
| 加接口定义 | `api/index.js` | 按模块分组追加 |
| 加路由/菜单 | `router/index.js` | 菜单由 `Layout.vue` 从路由声明派生（两级分组），改这一处即可；`Layout.vue` 里**禁止**写死 `/system/...` 菜单路径（有护栏），顶栏/侧栏的通用 UI 扩展可以改；**禁止**裸挂顶层（menu-grouping ESLint 规则强制） |
| 新手引导文案/步骤 | `guide/flows.js` | 页面加 `data-tour="<key>"`，这里加一条流程；`make smoke-guide` 校验 route/target/权限码 |
| 列表页取数/分页 | `composables/usePagedList.js` + `components/SearchCard.vue` | 页面只声明 `fetcher` 与 `query` 原型，查询/重置/翻页/loading 由组合式负责 |
| 关联字段选择（部门/角色/字典…） | `components/LookupSelect.vue` | 外键禁止手填 ID：`:options` 取本地数组、`:load` 异步取数、`tree` 出树选择；有 ESLint 护栏（AGENTS.md 第 6 节） |
| 报表指标卡 | `components/MetricGrid.vue` | 传 `items/cols/loading`，全空值自动「暂不可用」占位 |
| 报表图表 | `components/ChartBox.vue` | 传 `option/height/loading/empty`，尺寸监听与销毁在组件内；**echarts 只允许在这里 import** |
| 状态管理 | `stores/app.js` | 统一 `stores/` |
| 请求封装 | `utils/request.js` | 只做适配：注入 axios/uni.request 与提示回调，token、业务码、401 去重、403、skipGlobalError、blob 都在 `shared/request.js` |
| 三端共享工具（金额/日期/手机号/枚举/请求工厂） | `packages/shared/src/*.js` | **唯一源**；各端 `src/shared/` 是生成副本，禁止手改，改源后 `make sync-shared`，有 sha256 护栏 |

## 契约与规范

| 我要做 | 去这里 |
|---|---|
| 查字段名/响应形状 | `contracts/openapi.yaml`（唯一真相） |
| 后端规范 | `backend/CLAUDE.md` + `docs/后端分层规范.md` |
| 前端规范 | `frontend/CLAUDE.md` + `docs/代码规范.md` |
| 通用铁律 | `AGENTS.md`（根宪法） |
| API 协议 | `docs/API协议.md` |

## 验证入口

```bash
make test    # 后端全部测试（含 guard 护栏）
make lint    # go vet + 四端 ESLint（含 menu-grouping 菜单结构规则）
make smoke        # 冒烟：启动→登录→命中受保护路由→断言
make smoke-guide  # 引导内容表：route 映射页面文件、target 存在、权限码已登记
make smoke-list   # 列表引擎：usePagedList 行为 + 已接入页面脚本行数对比
make sync-shared  # 共享工具层：packages/shared/src → 三端 src/shared（生成文件禁止手改）
make smoke-shared # 共享工具层：金额/日期区间/手机号/枚举/请求工厂/导出行为用例
make smoke-report # 报表展示件：指标卡占位态、图表容器尺寸监听/销毁、echarts 单点引用与依赖登记
make gen name=<模块名>                       # 生成新模块骨架（自建分组）
make gen name=<模块名> group=<分组 path>     # 生成新模块骨架（注入已有分组）
```

## I-1 业务模块（mvp-i1-foundation-purchase）

| 我要找 | 去这里 |
|---|---|
| 收购全链路（开单/改价/验收/作废/离线同步/结算/日报/查验导出） | `backend/services/purchase_service.go` + `controllers/purchase.go` |
| 审批闭环（价格/质检/大额净重/结算审核、制单审核分离） | `backend/services/{price,purchase}_service.go`、`controllers/{price,purchase}.go` |
| 老板驾驶舱聚合 | `backend/services/cockpit_service.go`、`controllers/dashboard.go`、`frontend/src/views/dashboard/index.vue` |
| 附件与供应商评估 | `backend/services/{attachment,supplier_evaluation}_service.go`、`controllers/{attachment,partner}.go` |
| 过期批次自动冻结 | `backend/services/inventory_expiry_service.go`（启动执行 + 24h ticker） |
| 基础资料（物料/供应商客户/仓库池罐/价格/工序/批次映射） | `backend/services/{material,partner,warehouse,price,process,batch_mapping}_service.go` |
| 批次库存（台账/流水/冻结/盘点/期初） | `backend/services/inventory_service.go`、`inventory_batch_service.go` |
| 收购与库存路由 | `backend/router/router.go`（`/purchase-receipts`、`/settlements`、`/reports/purchase`、`/inventory`） |
| 业务模型 | `backend/models/{master,purchase,inventory,attachment,audit_change}.go` |
| 内置工序模板种子 | `backend/database/seed_process.go`；演示主数据 `database/seed_demo.go`（仅 debug） |
| PC 页面 | `frontend/src/views/{master,purchase,inventory}/` |
| 移动端收购 | `mobile/src/views/purchase/`、`utils/offlineQueue.js` |
| 规格与进度真源 | `openspec/changes/mvp-i1-foundation-purchase/{proposal,design,tasks}.md` 与 `specs/`；补齐变更 `openspec/changes/i1-gap-closure/` |
| 验收证据 | `docs/验收记录-I-1.md`、`docs/验收截图-i1-gap-closure/`、`backend/scripts/{smoke-purchase,smoke-approvals,uat-i1}.sh` |

## I-2 业务模块（i2-pool-production）

| 我要找 | 去这里 |
|---|---|
| 池批次/作业/异常/出池 | `backend/services/pool_service.go`、`controllers/pool.go` |
| 池看板聚合与四类预警 | `backend/services/i2_board_service.go`、`frontend/src/views/production/pool/index.vue` |
| 配方/工单/领料/报工 | `backend/services/production_service.go`、`controllers/production.go` |
| 检验项目/方案/检验单/不合格 | `backend/services/quality_service.go`、`controllers/quality.go` |
| 梅坯与辅料入库 | `backend/services/inbound_service.go`、`controllers/inbound.go` |
| 四类出库拦截与批次扣减 | `backend/services/i2_inventory.go` |
| I-2 模型与单号 | `backend/models/i2.go`、`backend/services/serial_qm.go` |
| PC 页面 | `frontend/src/views/production/`、`frontend/src/views/quality/` |
| 移动端 | `mobile/src/views/production/{Pool,PoolIn,PoolOut,Report}.vue` |
| 验收脚本 | `backend/scripts/{uat-i2,smoke-i2}.sh` |
| 验收证据 | `docs/验收记录-I-2.md`、`docs/验收截图-i2-pool-production/` |
| 默认角色 / 字典 / 演示成员 | `backend/database/database.go`、`backend/database/seed_demo.go` |
| 页面内操作引导 | `frontend/src/guide/flows.js`、`frontend/src/guide/GuideTour.vue`、`docs/操作指引.md` |

