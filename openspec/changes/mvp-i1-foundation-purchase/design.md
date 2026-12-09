## Context

- 仓库是「Go + Gin + GORM × Vue3 + Element Plus × Vue3 + Vant × uniapp」多端基座：已有 JWT/RBAC/操作日志/字典/部门/行级数据范围，`backend/_example/` 是唯一代码范例，`make gen` 可生成模块骨架。
- 后端三层铁律、统一响应 `{code,message,data}`、权限码复数、`stores/` 目录、菜单两级分组、关联字段禁止手填 ID 均由 guard / ESLint 强制。
- 已有可复用件：`services/serial.go`（单据号）、`services/query.go`（分页过滤）、`services/datascope_*`（行级范围）、`utils/response.go`、excelize。
- 数据库开发默认 SQLite（WAL），生产可切 MySQL；PRD D-17 要求私有化 + 单体 + MySQL/PostgreSQL。
- PRD 第 12/13 章假设与 D-01~D-18 已冻结，本设计不重新讨论业务口径。

## Goals / Non-Goals

**Goals:**

- 按 PRD I-1 交付「基础资料 + 鲜果收购 + 批次库存底座 + 权限审计」，跑通「农户交付 → 过磅开单 → 验收 → 鲜果批次入库 → 结算」闭环。
- 一次设计正确的批次模型与批次关系表，为 I-2 入池、I-3 成品与发货留出零返工的接口。
- 收购开单在移动端 ≤6 次输入、断网 ≥50 单不丢不重。
- 12 个业务角色、仓库级数据范围、制单/审核分离、关键字段留痕全部可运行。

**Non-Goals:**

- 不做入池/翻池/巡池/出池（M3）、工单与工序报工（M4）、成品入库（M7）、销售发货（M8）——分别属于 I-2/I-3。
- 不做配方保密四级可见性（D-08）与配方模块本身，I-2 落地；本次只预留权限维度。
- 不做独立 App、硬件/传感器对接、历史单据迁移、多语言单证（D-09/D-10/D-11/D-16）。
- 不做通用工作流引擎、财务总账、成本分摊。

## Decisions

### 1. 批次模型：单表批次 + 关系表 + 流水表

PRD 的 ER 把 `FRESH_BATCH` 与 `INVENTORY` 分开画，但两者字段高度重叠（物料、数量、库位、检验状态、库存状态）。若分表，I-2 的梅坯、I-3 的成品还要再复制两套查询与拦截逻辑。

**决策**：统一 `inventory_batches` 一张批次表，用 `source_type` 区分鲜果/梅坯/成品/辅料/包材/副产品；鲜果专有字段（采收日期、等级、收购单号）作为可空列。追溯关系单独落 `batch_relations`（父批次、子批次、关系类型、数量占比、来源单据），本次只建表与鲜果→入库关系，I-2/I-3 直接追加关系类型。

理由：追溯查询只需遍历一张批次表；出库校验（合格/冻结/过期/陈化期）只写一处。代价是表宽，可接受。

### 2. 库存数量只认流水，余额是汇总

`inventory_txns` 为不可变流水（带 `before_qty/after_qty`），`inventory_batches.qty` 为当前余额。所有变动在事务内「写流水 + 更新余额」，余额与流水不一致视为数据事故。

**决策**：禁止任何接口直接改 `qty`；盘点差异、冻结、报废都必须生成流水。库存流水不提供 UPDATE/DELETE 路由。

### 3. 单据号：扩展现有 serial，支持 3 位批次流水

现有 `utils.BuildSerialNo` 固定 4 位，PRD 批次号要求 3 位。**决策**：在 `services.serialSpec` 增加 `Width`，新增 `RegisterSerialWidth(...)`，默认 4 位保持不变；`utils` 增加宽版格式化函数。本次注册：

| 类型 | 前缀 | 位宽 | 表 |
|---|---|---|---|
| 收购单 | SG | 4 | purchase_receipts |
| 结算单 | JS | 4 | settlements |
| 入库单 | RK | 4 | inventory_txns（按来源单据号） |
| 盘点单 | PD | 4 | inventory_checks |
| 鲜果批次 | XG | 3 | inventory_batches |
| 在池批次 | ZC | 3 | inventory_batches（I-2 启用） |
| 梅坯批次 | MP | 3 | inventory_batches（I-2 启用） |
| 成品批次 | CP | 3 | inventory_batches（I-3 启用） |
| 检验报告 | QC | 4 | 预留 |

### 4. 价格取价与改价

取价 SQL 口径：`effective_date <= 收购日期` 且状态为「已生效」，按 `effective_date DESC, id DESC` 取第一条；先匹配「品种 + 等级」，无果再匹配「品种 + 统果」，再无果匹配「统果 + 统果」。都取不到则拒绝提交。

改价偏离率 = `(改价 − 取价) / 取价`，绝对值 > 10% 时单据标记 `price_pending_approval = true`，必须由具备 `purchase_receipts:audit` 且非制单人的用户审核。偏离阈值存在价格表明细上，可按品种覆盖。

### 5. 离线开单与幂等

- 客户端：`localStorage` 队列（键 `qm_offline_receipts_v1`），每条含 `client_uuid`（`crypto.randomUUID`，不可用时时间戳+随机串）、完整开单快照（含当时单价）。
- 同步：`POST /api/purchase-receipts/sync` 接收数组，逐条独立事务处理，返回 `{client_uuid, status: created|exists|failed, message, id}`。服务端对 `client_uuid` 建唯一索引，冲突即返回既有单。
- 冲突：供应商停用、物料停用、价格缺失 → 该条 `failed` 并保留在客户端待处理列表，不阻塞其余单。
- 离线单保留开单时价格；上传后若偏离当日价格表 ±10%，标记待审核，不静默改价。

### 6. 审核模型

不引入工作流引擎。单据用状态字段 + 显式审核接口，服务层统一校验 `created_by != auditor_id`（超管特批需填原因并写审计）。收购单、结算单、盘点单共用该校验函数。

状态机：

```
收购单：draft → weighed → pending_qc → (in_stock | rejected) → settled
                                  └→ void（入库前可作废）
批次：qc_status  pending|qualified|unqualified|concession
      stock_status normal|frozen|pending|scrapped
结算单：unpaid → partial → paid
盘点单：draft → pending_audit → approved
```

### 7. 权限与数据范围

- 权限码：`materials:*`、`suppliers:*`、`customers:*`、`warehouses:*`、`pools:*`、`purchase_prices:*`、`process_templates:*`、`batch_mappings:*`、`purchase_receipts:{view,create,edit,audit,void,export,settle}`、`settlements:{view,create,pay,audit}`、`inventory:{view,freeze,check,import,export}`、`audit:{view,export}`、`exports:{supplier,customer}`。
- 12 角色种子（幂等补齐，不覆盖已调整）：`boss / weigher / purchase_manager / finance / workshop_director / pool_worker / operator / warehouse_keeper / qc / qc_manager / sales / sys_admin`，按 PRD 3.2 矩阵授码。
- 仓库级范围：`models.DataScope` 增加 `WarehouseIDs []uint`，新增常量 `DataScopeWarehouse = "warehouse"` 与 `data_scope_rule_warehouses(rule_id, warehouse_id)`；`ScopeColumns` 增加 `Warehouse`；`ResolveDataScope` 读取仓库规则。既有五档常量与 `*` 取值保持不变（guard 锁定）。
- 角色页数据范围新增「按仓库」选项与仓库多选，走现有 `/roles/:id/data-scope` 扩展字段 `warehouse_ids`，不新建接口。

### 8. 金额精度

单价与金额统一 `decimal(14,2)`；服务端计算先把元转成分（`int64`），乘法后再四舍五入回元，禁止用 float 直接累加作为账面金额。净重保留 2 位小数（kg）。前端展示与后端同口径，不在前端二次汇总。

### 9. 附件与审计

- `attachments(owner_type, owner_id, file_name, file_path, file_size, mime, uploaded_by)`，文件落 `data/uploads/YYYYMM/`，下载需 JWT 且校验归属权限；前端图片先压缩到 ≤1 MB。
- `audit_changes(entity, entity_id, doc_no, field, old_value, new_value, operator_id, ip, created_at)`，由 service 显式 Diff 写入（不用 GORM 钩子，避免隐式与批量更新漏记）。

### 10. 数据库与部署

开发默认 SQLite WAL；生产通过 `config.yaml` 切 MySQL 8，不引入 PostgreSQL 驱动（D-17 允许二选一）。所有新增模型 MUST 进 `AutoMigrate`，种子 MUST 幂等。私有化部署时 `data/` 与数据库同机备份。

### 11. 前端形态

- PC：Element Plus 列表 + 抽屉表单，复用 `usePagedList`、`SearchCard`、`LookupSelect`；三个菜单分组 `master / purchase / inventory`，每组 `redirect` 到首叶子。
- 移动：复用 Vant H5 `mobile/`，新增 `views/purchase/{Create,List,Detail}.vue`；开单页单屏分三步（交付方与品种 → 重量 → 确认），按钮 ≥48px，关键字段可拍照。
- 小程序端本次不改，避免三端同时漂移。

### 12. 数据模型清单

| 表 | 用途 | 关键约束 |
|---|---|---|
| materials | 物料主数据 | code 唯一，category 枚举，aging_days |
| suppliers | 供应商/农户 | code 唯一，assessment_status |
| customers | 客户 | code 唯一 |
| warehouses / warehouse_locations | 仓库与库位 | 库位编码仓内唯一 |
| pools | 池罐台账 | code 唯一，capacity_kg > 0 |
| purchase_prices / purchase_price_items | 价格表 | 生效日+品种+等级唯一 |
| process_templates / process_steps / process_params | 工序模板 | 版本号唯一，内置不可删 |
| batch_mappings | 历史批次映射 | old_batch_no + material_id 唯一 |
| purchase_receipts | 鲜果收购单 | serial_no、client_uuid 唯一 |
| settlements / settlement_items | 结算单 | 收购单不可重复结算 |
| inventory_batches | 批次台账 | batch_no 唯一，qty ≥ 0 |
| inventory_txns | 库存流水 | 只增不改 |
| batch_relations | 批次关系 | 父子 + 关系类型 |
| inventory_checks / inventory_check_items | 盘点 | 审核人生成调整 |
| attachments | 附件 | owner_type + owner_id |
| audit_changes | 字段变更 | 只增不改 |
| data_scope_rule_warehouses | 仓库范围 | 复合主键 |

### 13. 接口面（REST，复数资源）

- `GET/POST/PUT/DELETE /api/materials`、`/suppliers`、`/customers`、`/warehouses`、`/pools`、`/purchase-prices`、`/process-templates`
- `POST /api/{materials,suppliers,pools,batch-mappings}/import`、`GET .../template`
- `POST /api/purchase-prices/:id/publish`、`POST /api/process-templates/:id/copy`
- `GET/POST /api/purchase-receipts`、`GET/PUT /api/purchase-receipts/:id`、`POST /:id/audit`、`/:id/void`、`/:id/accept`、`POST /api/purchase-receipts/sync`
- `GET /api/purchase-receipts/export`、`GET /api/reports/purchase-daily`
- `GET/POST /api/settlements`、`POST /api/settlements/:id/pay`、`/:id/audit`
- `GET /api/inventory/batches`、`GET /api/inventory/batches/:id`、`GET /api/inventory/txns`、`POST /api/inventory/batches/:id/freeze|unfreeze`、`POST /api/inventory/import`、`GET /api/inventory/export`
- `GET/POST /api/inventory/checks`、`GET /api/inventory/checks/:id`、`POST /:id/audit`
- `GET /api/audit/changes`、`GET /api/audit/changes/export`
- `POST /api/attachments`、`GET /api/attachments/:id`
- `GET /api/dashboard/summary` 增加收购统计 key

### 14. 页面与路由

| 分组 | 叶子 | 权限码 |
|---|---|---|
| master | 物料、供应商、客户、仓库、池罐、价格表、工序模板、历史批次 | 各自 `*:view` |
| purchase | 收购单、结算、收购日报 | `purchase_receipts:view` / `settlements:view` |
| inventory | 批次库存、盘点 | `inventory:view` |

移动端：`/purchase/create`、`/purchase/list`、`/purchase/detail/:id`，工作台登记「今日收购单数 / 今日收购量 / 今日收购金额」与「收购开单」快捷入口。

### 15. 响应码口径

HTTP 状态码与业务码分开，沿用基座 `utils/response.go`，不新造格式：

| 场景 | HTTP | 业务 code | 说明 |
|---|---|---|---|
| 成功 | 200 | 200 | 单条/列表 |
| 参数或业务校验失败（净重≤0、缺价格、重复结算） | 200 | 400 | `message` 给中文原因 |
| 未登录 / token 失效 | 401 | 401 | 前端统一跳登录 |
| 无权限 / 账号停用 | 403 | 403 | 权限边界只认服务端 |
| 资源不存在 | 200 | 404 | 详情/审核找不到单据 |
| 服务端错误 / 数据范围解析失败 | 200 | 500 | 不返回业务数据 |
| 离线同步批内单条失败 | 200 | 200 | `data.items[].status = failed`，不整体失败 |

## Risks / Trade-offs

- **离线幂等**：唯一索引 + 逐条事务是底线；同一 `client_uuid` 并发上传可能触发唯一键冲突，服务端捕获后回查返回既有单。队列上限 200 单，超出提示先同步。
- **金额精度**：SQLite 无原生 decimal，`decimal(14,2)` 实际按 NUMERIC 存储；以「分」计算可规避累加误差，但导出 Excel 时仍需固定两位格式。
- **数据范围扩展**：`ApplyDataScope` 多一个 OR 原子，必须整体加括号；既有用户列表不受影响（Warehouse 列为空时跳过）。新增常量不回改既有五档，guard 常量测试保持通过。
- **表宽与索引**：统一批次表需给 `batch_no`、`material_id`、`warehouse_id`、`stock_status`、`expiry_date` 建索引；否则 5 年 100 万批次后列表会退化。
- **移动端可用性**：≤6 次输入是硬指标，首版先保证字段最少与默认值（标准皮重、当日等级、常用供应商），可用性测试在 I-1 验收前单独执行（D-16）。
- **并发取号**：serial 依赖事务内「查当日最大 +1」，高并发下靠唯一索引重试；`NextOrRetry` 已有机制，收购季 500 单/日不构成压力。
- **既有工作区改动**：仓库当前有未提交修改，本次实现以其为基线，不提交、不回滚、不覆盖无关文件。
