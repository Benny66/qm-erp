# 任务分解（I-1：基础资料 + 鲜果收购 + 批次库存底座 + 权限审计）

> 实现批次共 8 批；同一文件不拆批。每批完成后逐条核对勾选，再进下一批。
> 验证命令统一为 `make test` / `make lint` / `make smoke`，前端另跑 `npm run build`。

## 1. 基座增强（第 1 批）

- [x] 1.1 扩展 `services/serial.go` 与 `utils/serial.go`：serialSpec 增加 Width、新增 `RegisterSerialWidth` 与宽版格式化，注册 SG/JS/PD/RK/XG/ZC/MP/CP/QC 前缀；补单测验证 3 位与 4 位不串号
- [x] 1.2 新增 `models.Attachment` 与服务/控制器：上传、下载、按归属查询；文件落 `data/uploads/YYYYMM/`，下载校验 JWT 与归属权限；`config` 增加上传目录
- [x] 1.3 新增 `models.AuditChange` 与 `services.RecordChanges`：按实体 Diff 写入前后值，提供查询与导出接口；接入 AutoMigrate
- [x] 1.4 数据范围增加仓库维度：`DataScope.WarehouseIDs`、常量 `warehouse`、`data_scope_rule_warehouses` 表、`ScopeColumns.Warehouse`、解析与 upsert；补 `datascope` 单测（含空集 fail-closed）
- [x] 1.5 新增通用 Excel 导入/导出助手（excelize）：模板下载、逐行校验、错误行号汇总、整批失败不落库；补单测
- [x] 1.6 权限码与 12 角色种子：在 `database.go` 的 `【gen:permissions】` 注册本次全部权限码；新增幂等角色种子与按矩阵授权；`make test` 的权限注册护栏通过

## 2. 基础资料后端（第 2 批）

- [x] 2.1 物料：`models.Material` + service/controller/router；编码生成、分类与必填校验、停用后不可选；列表支持分类与关键字过滤
- [x] 2.2 供应商/农户与客户：两张模型与三层；评估状态拦截开单、出口客户必填校验、资质附件关联附件表
- [x] 2.3 仓库/库位与池罐：三张模型与三层；库位编码仓内唯一、有库存不可删、池号只停用不删除、容量校验
- [x] 2.4 收购价格表：头 + 明细模型与三层；生效日/品种/等级唯一、发布与失效、取价函数（含统果回落）；补取价单测
- [x] 2.5 工序模板：模板/工序行/参数行三层；版本化、复制、内置 3 套种子（盐渍梅坯/凉果蜜饯/果酒）、内置不可删
- [x] 2.6 历史批次映射与期初批次导入：映射表 + 期初导入服务，标历史来源、只读校验、旧号→新号查询
- [x] 2.7 主数据 Excel 导入接入：物料、供应商、池罐、历史映射四类模板与导入，错误行号回显
- [x] 2.8 基础资料路由与权限接线：`router.go` 新增四组路由、权限码挂载、OpenAPI 契约补齐；`make test` 通过

## 3. 基础资料 PC 前端（第 3 批）

- [x] 3.1 物料页 `views/master/material/index.vue`：列表/筛选/抽屉表单/停用/导入导出，接入 `usePagedList` 与 `LookupSelect`
- [x] 3.2 供应商与客户页 `views/master/supplier|client/index.vue`：表单含评估状态、附件上传、类型联动必填
- [x] 3.3 仓库/库位与池罐页 `views/master/warehouse|pool/index.vue`：库位子表编辑、池号校验、状态与容量展示
- [x] 3.4 价格表页 `views/master/price/index.vue`：按生效日期维护明细、发布生效、停用、取价预览
- [x] 3.5 工序模板页 `views/master/process/index.vue`：版本列表、工序/参数编辑、复制新版本、内置模板只读
- [x] 3.6 历史批次页与菜单分组：`views/master/batch-map/index.vue` 导入与映射查询；`router/index.js` 增加 master 分组并满足 menu-grouping 规则

## 4. 鲜果收购后端（第 4 批）

- [x] 4.1 收购单模型与开单：`models.PurchaseReceipt` + service；净重计算、斤换算、扣杂原因、结算方式、事项校验；补单测
- [x] 4.2 取价、改价与审核：开单自动取价、无价拒绝、偏离 ±10% 待审、审核接口（制单≠审核、超管特批留痕）；补单测
- [x] 4.3 验收与批次联动：验收判定接口，合格/降级生成鲜果批次与入库流水（事务），拒收记录原因与处置；补状态机单测
- [x] 4.4 离线同步接口：`POST /purchase-receipts/sync`，逐条事务、`client_uuid` 唯一索引幂等、冲突逐单返回；补并发重复上传单测
- [x] 4.5 结算与付款：结算单/明细模型与三层，批量选未结算单、防重复结算、部分付款、凭证附件；补单测
- [x] 4.6 报表与导出：进货查验记录 Excel（法定字段）、收购日报统计（按点/供应商/品种/等级、扣杂率、拒收率）；扩展 `/dashboard/summary` 收购三项
- [x] 4.7 收购路由、权限码与契约：路由接线、权限码注册、OpenAPI 补齐；`make test` 通过

## 5. 收购 PC 前端（第 5 批）

- [x] 5.1 收购单列表 `views/purchase/receipt/index.vue`：多条件筛选、状态标签、分页、导出入口、审核入口权限控制
- [x] 5.2 收购单详情抽屉：明细、验收记录、批次关联、审核/作废/改价（超限提示待审）、操作留痕
- [x] 5.3 结算页 `views/purchase/settlement/index.vue`：按供应商选未结算单、金额汇总、付款登记、凭证上传
- [x] 5.4 收购日报页 `views/purchase/report/index.vue`：日期区间与维度筛选、指标卡与表格、导出；`purchase` 分组路由接线

## 6. 移动端收购（第 6 批）

- [x] 6.1 开单页 `mobile/src/views/purchase/Create.vue`：三步单屏（交付方/品种/等级 → 毛重/皮重/扣杂/斤kg → 确认），≤6 次输入，价格自动带出，按钮 ≥48px
- [x] 6.2 离线队列 `mobile/src/utils/offlineQueue.js`：localStorage 队列、client_uuid、网络恢复自动同步、失败待处理列表、重复上传去重
- [x] 6.3 单据列表与详情 `views/purchase/List.vue`、`Detail.vue`：下拉刷新 + 触底加载、状态筛选、待同步标记
- [x] 6.4 工作台配置：`config/workbench.js` 增加今日收购三项统计与「收购开单」主操作；后端 stats key 对齐
- [x] 6.5 移动端 API 与路由：`api/index.js` 登记收购接口、`router/index.js` 注册三页（流程页不加 tabbar）；`npm run build` 与 `make smoke-mobile` 通过

## 7. 批次库存（第 7 批）

- [x] 7.1 批次台账与流水：`InventoryBatch`/`InventoryTxn`/`BatchRelation` 模型与 service；事务内写流水 + 更新余额、可用量非负、批次号生成；补单测
- [x] 7.2 出库状态校验与冻结解冻：合格/冻结/过期/陈化期四类拦截、审批放行留痕、冻结解冻接口；补单测
- [x] 7.3 批次查询与效期：按物料/仓库/批次/状态筛选、库位分布、库龄、30/60/90 临期分档、Excel 导出
- [x] 7.4 盘点：盘点单/明细模型与三层；账面快照、实盘录入、差异原因、审核后生成调整流水、审核人≠录入人；补单测
- [x] 7.5 期初导入接口：按期初批次导入并写历史映射、标记历史来源、只读校验
- [x] 7.6 库存与盘点页面 `views/inventory/batch|check/index.vue`：查询、冻结、盘点录入与审核、导出；`inventory` 分组路由接线

## 8. 种子、测试与验收（第 8 批）

- [x] 8.1 开发环境演示主数据种子：物料（鲜果/梅坯/成品/辅料/包材/副产品）、仓库与库位、池罐 9 个、当日价格表；仅非生产环境写入
- [x] 8.2 收购链路冒烟脚本 `backend/scripts/smoke-purchase.sh` 并接入 Makefile：登录 → 建供应商 → 建价格 → 开单 → 审核 → 验收 → 批次查询 → 盘点 → 导出
- [x] 8.3 Go 测试补齐：净重与斤换算、取价回退、改价阈值、幂等、状态机、仓库范围、盘点调整，覆盖关键分支
- [x] 8.4 三端构建与静态检查：`make test`、`make lint`、`make smoke`、`frontend/npm run build`、`mobile/npm run build`、`make smoke-mobile`
- [x] 8.5 UAT-01 验收清单：200 单模拟（20 拒收/10 降级）、进货查验导出、结算金额对账、离线 50 单演练（H5 断网模拟；真机待业务方），记录到 `docs/验收记录-I-1.md`
- [x] 8.6 文档更新：`docs/map.md` 导航、`README.md` 功能清单、`contracts/openapi.yaml` 复盘、`openspec` 状态同步
