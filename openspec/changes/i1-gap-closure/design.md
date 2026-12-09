## Context

- 既有 I-1 规格已经写明：价格表审核、原料验收、大额收购审核、结算审核、过期批次冻结、供应商资质附件、付款凭证附件。实现只完成了主路径，本次按规格补齐，不新增产品口径。
- 现有权限中间件只做「有没有某个权限码」，附件接口只校验登录，不校验附件归属对象的权限；本次需要补一层归属权限。
- 现有结算单直接用付款状态驱动，须新增独立的审核状态，避免把「已付款」误当「已审核」。
- 现有 `settlements:audit`、`purchase_prices:audit` 权限码已注册但部分未授角色、部分无路由；本次把权限码、路由、页面三端接齐。
- 开发库 SQLite，生产 MySQL；新增字段必须进 `AutoMigrate`，种子必须幂等。

## Goals / Non-Goals

**Goals:**

- 补齐 6 类 P0 缺口：驾驶舱、价格表审批、质检验收、大额净重审核、结算审核、供应商/付款附件。
- 补齐 3 条合规护栏：拒收处置必填、过期自动冻结、操作日志不可清空。
- 保持既有收购、结算、批次库存主流程不回归；UAT-01 可重跑。
- 为 I-2 的池/生产/质检审批复用同一套「状态 + 审核人 + 留痕」模型。

**Non-Goals:**

- 不实现 I-2 的入池/出池、生产工单、过程检验、不合格处置。
- 不实现 I-3 的成品入库、销售发货、追溯报告。
- 不引入工作流引擎、消息队列、定时任务框架；每日冻结用进程内 ticker。
- 不迁移历史单据；历史结算单升级后默认「待审核」，由财务补审。

## Decisions

### 1. 审批统一模型：状态字段 + 显式审核接口 + 审核人校验

不引入工作流。所有新增审批沿用 I-1 既有模式：

- 单据上有 `audit_status` 或 `*_pending` 标记；
- 审核接口显式接收原因（可选）；
- 服务层统一校验 `created_by != auditor_id`，超管特批写审计；
- `audit_changes` 记录审核动作、审核人、时间、原因。

结算单新增 `audit_status`：`待审核 / 已审核`，默认 `待审核`；`audited_by/audited_at` 已有字段复用。付款接口在事务外先校验 `audit_status=已审核`。

大额收购新增 `large_weight_pending`、`large_weight_approved_by`、`large_weight_approved_at`。创建/修改净重时按阈值重算；净重变更会清空旧审批，必须重新审核。

### 2. 大额阈值配置

在 `Config` 新增 `purchase.large_weight_kg`，默认 5000；`config.example.yaml` 增加示例；支持 `QM_ERP_PURCHASE_LARGE_WEIGHT_KG` 环境变量覆盖。阈值只影响新开单与修改，不追溯历史单。

### 3. 审核权限归属

默认角色种子补齐：

| 权限码 | 新增授予角色 | 说明 |
|---|---|---|
| `purchase_prices:audit` | `purchase_manager` | PRD D-05：采购主管审批价格 |
| `purchase_receipts:audit` | `qc`、`qc_manager` | PRD R-09/R-10：质检做原料验收 |
| `settlements:audit` | 已有 `boss`、`finance` | 补路由与页面，不新增角色 |

已有角色不覆盖用户后续调整；种子只在角色首次创建时授权。对已存在的角色，提供一次幂等「补齐缺失权限」的种子逻辑（只加不减），否则老库升级后仍然点不了。

### 4. 结算审核与付款顺序

结算单创建即「待审核」；审核通过才允许 `PUT /settlements/:id/payments`。付款后状态仍按未付/部分付/已付流转，不改变金额计算。审核人不能是制单人（超管除外）。

接口：`PUT /api/settlements/:id/audit`，权限 `settlements:audit`，body `{reason}`；返回最新结算单。前端结算详情增加「审核」按钮与审核状态标签；未审核时付款按钮 disabled 并提示。

兼容：升级后历史结算单 `audit_status` 为空，服务层把空值视为「待审核」；UAT 脚本在付款前补一次审核。

### 5. 附件归属权限

附件继续用 `attachments(owner_type, owner_id)`，新增映射：

| owner_type | 上传权限 | 查看/下载权限 | 归属校验 |
|---|---|---|---|
| `supplier` | `suppliers:edit` | `suppliers:view` | 供应商必须存在 |
| `supplier_evaluation` | `suppliers:edit` | `suppliers:view` | 评估记录必须存在 |
| `settlement_payment` | `settlements:pay` | `settlements:view` | 结算单必须存在 |

未列入映射的历史 owner_type 保持现状（仅登录校验），避免破坏既有附件；新类型必须走映射。附件控制器新增 `HasPermission` 辅助函数，复用权限中间件的角色查询逻辑。

### 6. 供应商评估记录

新增 `supplier_evaluations`：

| 字段 | 说明 |
|---|---|
| supplier_id | 关联供应商，索引 |
| evaluated_at | 评估日期 |
| evaluator_id | 评估人 |
| conclusion | 合格/观察/暂停/黑名单 |
| remark | 评估说明 |
| created_by | 创建人 |

附件挂在 `supplier_evaluation`。供应商抽屉新增「评估记录」页签：列表 + 新增弹窗 + 附件上传；新增不自动改写供应商当前 `assessment_status`，由管理员显式维护。

### 7. 驾驶舱聚合接口

新增 `GET /api/dashboard/cockpit`，权限 `reports:view`。一次返回：

- 今日收购：单数、净重、金额、拒收率；
- 本季收购：单数、净重、金额（自然年 4 月 1 日–6 月 30 日）；
- 库存：鲜果/梅坯/成品 kg 合计、批次总数、过期批次数；
- 待办：待审核价格表、大额待审收购单、待审核结算单；
- 未上线标记：`in_pool_available=false`、`orders_available=false`。

聚合查询各自独立执行；单个指标失败返回该指标 `null` 并带 `warnings`，不整页 500。前端 `views/dashboard/index.vue` 增加卡片与「I-2/I-3 上线后开放」占位，不显示假 0。

路由按菜单分组规范增加「经营看板」分组，叶子 `path: ''`，权限 `reports:view`。

### 8. 过期自动冻结

新增 `FreezeExpiredBatches(now)`：把 `expiry_date < 当天` 且 `stock_status in (正常, 待处理)` 的批次改为 `冻结`，`available_qty=0`；不写库存流水（数量未变）。启动时执行一次，之后每 24 小时执行一次；失败只记日志，不影响启动。

`FreezeBatch` 解冻路径增加校验：已过期批次禁止解冻，提示走报废/处置。人工冻结仍可执行。

### 9. 拒收处置与日志保留

- `InspectReceipt` 在拒收分支校验 `disposal` 非空；前端验收弹窗把处置方式设为必填。
- 删除 `DELETE /api/logs/operation` 路由、控制器、服务与前端「清空操作日志」按钮/API；保留查询与导出。旧地址返回 404。

### 10. 前端与测试

- 收购详情：大额待审标签 + 「大额审核」按钮（权限 `purchase_receipts:audit`），验收按钮在待审时禁用。
- 结算页：审核状态列、审核按钮、付款门槛提示；付款弹窗支持凭证上传。
- 供应商抽屉：资质附件上传/列表；评估记录页签。
- 驾驶舱：卡片 + 待办跳转 + 未上线占位。
- 更新 `backend/scripts/uat-i1.sh`：结算创建后先审核再付款；补充大额单与拒收处置断言。
- 新增 `backend/scripts/smoke-approvals.sh`（或并入 smoke-purchase）：价格审核、质检验收、大额审核、结算审核四条链路。
- 前端 build、`make test`、`make lint`、`make smoke-purchase`、`make uat-i1` 全绿；浏览器走查驾驶舱、审核按钮、附件上传。

## Risks / Trade-offs

- **老库角色不补权**：种子只首次授权，已存在的角色不会自动获得新权限。必须实现「只加不减」的幂等补权；否则升级后采购主管/质检员仍点不了。补权会改变现网角色，需在升级说明中列出。
- **结算付款门槛变严**：历史结算单默认待审核，升级后付款会被拦截，需财务补审；这是有意的合规收紧。
- **过期自动冻结**：定时任务按服务器本地时区计算「当天」，与现有 `normalizeDate` 口径一致；若部署时区非 GMT+8，需在配置层确认。
- **驾驶舱性能**：库存按类别聚合在 100 万批次时可能变慢；先给 `material_id/category/stock_status/expiry_date` 索引，后续可加汇总表。
- **附件权限收紧**：只对新 owner_type 生效，历史附件不回归；但新增类型若漏映射会被拒绝，需在测试中覆盖。
- **日志清空移除**：基座自带的清空能力被删除，开发环境清理日志需直接操作数据库；这是合规要求，接受该不便。
