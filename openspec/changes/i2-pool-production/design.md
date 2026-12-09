# I-2 设计：池与在制品、生产工单、过程质检、梅坯库存

## Context

- 现有 `Pool` 只有台账字段（容量、当前量、状态），没有在池批次、来源、作业与异常。
- 现有 `InventoryBatch` / `InventoryTxn` / `BatchRelation` 已能承载批次台账、流水与追溯，I-2 必须复用，不另起库存表。
- 现有 `ProcessTemplate` / `ProcessStep` / `ProcessParam` 已能表达工序序列与参数上下限，配方 BOM 通过 `template_id` 引用，避免重复造工序。
- 现有 `Attachment` 可挂池异常照片、检验报告、销毁凭证；沿用 `attachment-records` 的归属权限。
- 现有审批模式为「状态 + 审核人 + `audit_changes`」，I-2 的异常关闭、BOM、让步接收、陈化期放行沿用同一模式。

## Goals / Non-Goals

**Goals**

- 跑通「鲜果批 → 入池 → 池内作业 → 出池 → 梅坯入库」并保留完整追溯。
- 跑通「BOM → 工单 → 领料 → 5 道工序报工 → 过程检验」的可执行闭环。
- 检验项目/方案可由品控在界面维护并版本化；不合格处置能冻结批次。
- 所有库存变动走统一服务，出库四类拦截在服务层强制。

**Non-Goals**

- 不做成品入库、成品出厂检验、销售发货、追溯报告（I-3）。
- 不做配方多级 BOM、联产品分摊、果酒陈酿。
- 不改 I-1 鲜果收购验收表单；新检验引擎先覆盖辅料/包材与过程检验。

## Decisions

### 1. 池批次是池模块的主实体

新增：

- `pool_batches`：`batch_no`、`pool_id`、`status`（在池/异常/待出池/已出池/已清洗）、`input_qty`、`salt_qty`、`salt_ratio`、`lime_qty`、`alum_qty`、`pressed`、`stone_weight`、`in_at`、`expected_out_at`、`remaining_qty`、`out_qty`、`created_by`、`reviewed_by`、`reviewed_at`。
- `pool_batch_sources`：`pool_batch_id`、`fresh_batch_id`、`fresh_batch_no`、`qty`、`ratio`。
- `pool_operations`：`pool_batch_id`、`type`、`operated_at`、`operator_id`、`reviewer_id`、`params_json`、`abnormal`、`remark`。
- `pool_abnormals`：`serial_no`、`pool_batch_id`、`type`、`found_at`、`found_by`、`description`、`disposal`、`result`、`status`、`qc_approved_by/at`。
- `pool_outbounds` + `pool_outbound_items`：支持一个池批次分多次出池，每次记录数量、盐度、果肉状态、去向。

入池事务：锁定鲜果批次 → 校验状态/可用量/池容量 → 扣减鲜果可用量并写 `InventoryTxn` → 建在池批次/来源 → 更新池当前量与状态。一池多批的占比按投料量计算，保留 4 位小数。

### 2. 追溯用 BatchRelation，不新建追溯表

- 入池：鲜果批 → 在池批，`relation_type=入池`，`ratio=投料占比`。
- 出池：在池批 → 梅坯批，`relation_type=出池`，`ratio=本次出池量/出池前在池量`。
- 梅坯入库：在池批 → 梅坯批，`relation_type=梅坯入库`。
- 追溯查询直接递归 `BatchRelation`，I-3 的成品追溯复用同一底层。

### 3. 池内作业参数用 JSON，查询字段单独冗余

四类作业字段差异大，`params_json` 存完整参数；同时把 `salt_degree`、`ph`、`liquid_level_ok`、`abnormal` 冗余为列，便于看板筛选与预警。作业类型固定枚举，新增类型走配置需另立变更。

预警口径：

- 翻池：`last_operation_at + interval_days < today`；
- 补盐：巡池 `salt_degree < 18` 或 `abnormal=true`；
- 出池：`expected_out_at < today` 且仍有在池量；
- 异常：存在 `status != 已关闭` 的异常单。

### 4. 配方引用工序模板，工单锁定快照

`recipes`：`code`、`product_id`、`version`、`status`、`std_batch_qty`、`std_yield_rate`、`secrecy_level`、`template_id`、`effective_at`、`created_by`、`audited_by/at`。
`recipe_items`：`material_id`、`qty`、`unit`、`loss_rate`、`key_material`、`step_id`。
`recipe_steps` 不重复建表，直接引用 `process_steps`；`recipe.template_id` 锁定工序序列版本。

工单下达时把 `recipe_id`、`recipe_version`、`template_id`、`std_yield_rate` 写入工单快照；后续配方升版不影响在途工单。

### 5. 领料/报工与库存事务

- `production_orders`：工单头、计划/实际数量、状态、优先级、类型、关联销售订单（可空）、审核人。
- `material_issues` + `material_issue_items`：工单、仓库、发料人、领料人、批次、数量、是否建议批次、改选原因。
- `work_reports`：工单、工序、投入/产出/损耗、损耗原因、`params_json`、设备/班组/操作人/起止时间、是否触发检验。

发料事务：校验工单状态与 BOM 用量 → 校验批次四类状态 → 扣减 `available_qty` → 写流水 → 更新工单领料状态。报工只写生产记录，不直接改库存；产出通过「梅坯入库/半成品入库」入账，避免重复计量。

### 6. 质检项目库、方案与检验单

- `qc_items`：编码、名称、类别、单位、标准值、方法、依据、状态。
- `qc_schemes`：编码、名称、适用物料类别、检验类型、版本、状态、生效日期。
- `qc_scheme_items`：方案、项目、必检、频次、判定规则（`min/max/text`）。
- `qc_inspections`：单号、类型（原料辅料/过程/成品）、来源单据、批次、方案版本快照、结论、检验人、审核人、报告编号。
- `qc_inspection_values`：检验单、项目、实测值、判定、备注。
- `nonconformities`：单号、批次、数量、原因、处置方式、审批人、结果、凭证附件。

方案发布后不可改，只能新建版本；检验单保存 `scheme_id + scheme_version + 项目快照`。成品出厂检验表结构预留，I-3 接入。

### 7. 不合格处置与冻结

判定不合格时，在同一事务内：

1. 写不合格单；
2. 批次 `stock_status=待处理`、`available_qty=0`；
3. 生成处置待办。

处置审批：

- 返工/降级/退回：品控主管审批；
- 报废销毁：品控主管 + 老板两级审批；
- 通过后按处置方式改写批次状态/数量，写 `InventoryTxn` 与审计。

### 8. 梅坯入库与外购物料入库

新增 `inbound_orders` + `inbound_order_items`，类型：辅料/包材/梅坯。

- 辅料/包材：`supplier_id`、`supplier_batch_no` 必填；无供应商批号直接 400。
- 梅坯：来源 `pool_batch_id`、数量、袋数、等级、水分、出成率；数量不得超过该池批次可入库量。
- 入库统一生成 `InventoryBatch`，梅坯批 `source_type=出池转梅坯`，写 `BatchRelation`。

### 9. 出库四类拦截

统一在 `inventory_service` 提供 `CheckOutbound(batch, qty, purpose)`：

| 条件 | 结果 |
|---|---|
| `qc_status` 不是合格/让步接收 | 拒绝 |
| `stock_status` 是冻结/待处理/已报废 | 拒绝 |
| `expiry_date < today` | 拒绝 |
| `today < earliest_ship_date` | 默认拒绝；有 `inventory:outbound_override` 且填原因可放行，写审计 |

领料、调拨、报废都调用同一函数；I-3 销售出库直接复用。

### 10. 权限与角色

新增权限码：

- `pools:view/edit/approve`
- `production_orders:view/edit/issue/report/approve`
- `recipes:view/edit/approve`
- `qc_items:view/edit`
- `qc_schemes:view/edit/approve`
- `qc_inspections:view/edit/approve`
- `nonconformities:view/edit/approve`
- `inbound_orders:view/edit`
- `inventory:outbound_override`

角色最小授权：池工 `pools:edit`；车间主任 `production_orders:*`、`recipes:*`；品控 `qc_*`、`nonconformities:*`；仓管 `inbound_orders:*`、`production_orders:issue`；老板/品控主管有对应 `approve`。老库沿用「只加不减」补权。

## Risks / Trade-offs

- **范围大**：I-2 同时做池、生产、质检、梅坯库存，任一模块拖延都会影响验收。按 8 个批次拆分，池链路优先，生产与质检可并行但共用权限/审计底座。
- **配方数据未到位**：DA-01/DA-06 未提供时先用演示配方，正式验收前必须替换；否则 UAT-02 只验证链路，不验证业务标准。
- **移动端可用性**：池工年龄跨度大，入池/巡池/报工必须 ≤4–5 步；D-16 要求 3–5 人测试，开发完成不等于验收通过。
- **库存并发**：SQLite 开发库写并发弱，事务内必须 `SELECT ...` 后再校验；生产 MySQL 需行锁/乐观锁，先按事务串行实现，压测后再优化。
- **检验引擎与 I-1 鲜果验收并存**：I-2 不重构鲜果验收，避免 UAT-01 回归；两套入口在报表层统一。

## Migration

- 新增表全部 `AutoMigrate`，不改 I-1 表结构（除必要的索引）。
- 权限种子幂等补齐，不覆盖用户手工调整。
- 历史批次 `is_history=true` 不允许参与入池/领料/入库引用。
- 不迁移历史池记录；池台账从当前状态开始，历史在池量由期初盘点录入。

## Open Questions

1. 池批次编号规则是否沿用 `PC+日期+序号`？默认采用 `PC20261209001`，待确认。
2. 梅坯入库是否必须先过「曝晒/分级/包装」三道工序，还是允许直接入库？默认允许直接入库，工艺步骤作为可选记录。
3. 配方保密等级分几档？默认「公开/车间/品控/老板」四级。
