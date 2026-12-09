# 任务分解（i1-gap-closure）

> 模式 standard，档位 L：跨后端/前端/数据/权限，34 条任务，6 个实现批次。
> 每批完成后按编号逐条核对，验证命令以 `make test` / 前端 `npm run build` 为准。

## 1. 数据与配置（第 1 批）

- [x] 1.1 新增 `config.PurchaseConfig`（`large_weight_kg` 默认 5000），补环境变量覆盖与 `config.example.yaml` 示例（验证：配置单测 + `go build`）
- [x] 1.2 扩展模型：结算单 `audit_status`，收购单大额待审三字段，新增 `supplier_evaluations` 并进 `AutoMigrate`（验证：启动建表 + 模型完整性 guard）
- [x] 1.3 角色种子补权：`purchase_prices:audit` 给采购主管，`purchase_receipts:audit` 给质检员/品控主管；新增「只加不减」的幂等补权（验证：单测断言 12 角色权限矩阵）
- [x] 1.4 更新 `contracts/openapi.yaml` 中结算审核、大额审核、供应商评估、驾驶舱接口（验证：`make test` 契约检查）

## 2. 审批闭环后端（第 2 批）

- [x] 2.1 价格表审批：服务层增加制单人≠审核人校验，超管特批留痕（验证：价格审核单测）
- [x] 2.2 大额收购：创建/修改按阈值设置 `large_weight_pending`，净重变更清空旧审批（验证：5000/5001kg 边界单测）
- [x] 2.3 大额审核接口 `PUT /purchase-receipts/:id/approve-weight`，权限 `purchase_receipts:audit`，非制单人校验 + 审计记录（验证：接口单测）
- [x] 2.4 验收拦截：`large_weight_pending=true` 时拒绝验收并提示（验证：状态机单测）
- [x] 2.5 结算单审核服务与 `PUT /settlements/:id/audit`，默认「待审核」，记录审核人/时间（验证：结算审核单测）
- [x] 2.6 付款门槛：未审核结算单拒绝 `PUT /settlements/:id/payments`；付清状态流转保持不变（验证：付款单测）
- [x] 2.7 审批动作写 `audit_changes`，覆盖价格、大额、验收、结算四类（验证：审计查询单测）

## 3. 附件与供应商评估后端（第 3 批）

- [x] 3.1 供应商评估：模型服务/控制器/路由 `GET|POST /suppliers/:id/evaluations`，权限 `suppliers:view|edit`（验证：CRUD 单测）
- [x] 3.2 附件归属权限：`HasPermission` 辅助函数 + `supplier/supplier_evaluation/settlement_payment` 上传/下载映射（验证：无权限 403 单测）
- [x] 3.3 附件归属校验：供应商、评估记录、结算单必须存在，未知 owner_type 保留旧行为（验证：非法 owner_id 单测）
- [x] 3.4 供应商资质附件：上传/列表/下载走 `owner_type=supplier`（验证：附件接口单测）
- [x] 3.5 结算付款凭证：上传/列表走 `owner_type=settlement_payment`，付款后补传不阻塞（验证：附件接口单测）

## 4. 驾驶舱与合规后端（第 4 批）

- [x] 4.1 驾驶舱聚合服务：今日/本季收购、库存分类、待审批、过期批次（验证：固定数据单测）
- [x] 4.2 `GET /dashboard/cockpit` + `reports:view` 权限 + 未上线标记 + 单指标降级 warnings（验证：接口单测）
- [x] 4.3 拒收处置必填：`InspectReceipt` 拒收分支校验 `disposal`（验证：拒收无处置 400 单测）
- [x] 4.4 过期自动冻结：`FreezeExpiredBatches` + 启动执行 + 24h ticker；解冻过期批次拒绝（验证：冻结/解冻单测）
- [x] 4.5 操作日志保留：删除清空路由、控制器与服务（验证：旧接口 404 单测）

## 5. 前端页面（第 5 批）

- [x] 5.1 新增 `views/dashboard/index.vue` 与「经营看板」两级路由，展示指标、待办跳转、未上线占位（验证：`npm run build`）
- [x] 5.2 收购详情：大额待审标签、「大额审核」按钮、验收按钮禁用与提示（验证：浏览器走查）
- [x] 5.3 结算页：审核状态列、审核按钮、未审核付款禁用（验证：浏览器走查）
- [x] 5.4 结算付款弹窗：凭证文件选择 + 付款后上传 + 「待补凭证」提示（验证：上传走查）
- [x] 5.5 供应商抽屉：资质附件上传/列表/下载（验证：上传走查）
- [x] 5.6 供应商抽屉：评估记录页签、新增弹窗、评估附件（验证：新增走查）
- [x] 5.7 操作日志页移除清空按钮；验收弹窗拒收处置必填（验证：lint + 走查）

## 6. 测试、脚本与验收（第 6 批）

- [x] 6.1 Go 单测补齐：价格/大额/结算审核、附件权限、过期冻结、驾驶舱聚合（验证：`make test`）
- [x] 6.2 新增 `backend/scripts/smoke-approvals.sh`：价格审核→质检验收→大额审核→结算审核四条链路（验证：脚本退出码 0）
- [x] 6.3 更新 `backend/scripts/uat-i1.sh`：结算付款前审核；补大额与拒收处置断言（验证：`make uat-i1`）
- [x] 6.4 三端构建与静态检查：`make test`、`make lint`、`make smoke-purchase`、`frontend/npm run build`、`make smoke-mobile`（验证：全绿）
- [x] 6.5 浏览器走查驾驶舱、四类审核、附件上传、过期冻结，记录到 `docs/验收记录-I-1.md`（验证：截图 + 记录）
- [x] 6.6 更新 README 与 `docs/map.md` 页面/权限说明（验证：文档 diff 核对）
