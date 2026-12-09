# purchase-approval Specification

## Purpose

TBD - created by archiving change i1-gap-closure. Update Purpose after archive.

## Requirements

### Requirement: 价格表审批权限

价格表发布前 MUST 由具备 `purchase_prices:audit` 的用户审核。默认「采购/收购主管」角色 MUST 拥有该权限。制单人 MUST NOT 审核本人创建的价格表，超管特批 MUST 留痕。

#### Scenario: 采购主管审核价格表
- **WHEN** 采购主管打开一张「待审核」价格表并点击审核
- **THEN** 价格表状态变为「已生效」，记录审核人与审核时间

#### Scenario: 制单人审核自己的价格表
- **WHEN** 创建价格表的采购主管尝试审核本人单据
- **THEN** 系统拒绝并提示「制单人不能审核本人单据」

### Requirement: 原料验收角色

原料验收 MUST 允许具备 `purchase_receipts:audit` 的用户执行。默认「质检员」与「品控/质量主管」角色 MUST 拥有该权限，且验收人 MUST NOT 为收购单制单人（超管特批除外）。

#### Scenario: 质检员验收鲜果
- **WHEN** 质检员打开一张「已过磅」收购单并提交验收结论
- **THEN** 系统完成验收并按结论生成鲜果批次或记录拒收

#### Scenario: 质检员验收本人制单
- **WHEN** 质检员尝试验收自己创建的收购单
- **THEN** 系统拒绝并提示「制单人与验收人不能是同一人」

### Requirement: 大额收购净重审核

单笔收购净重超过配置阈值（默认 5000 kg）时，单据 MUST 标记为「大额待审」，未审核通过 MUST NOT 验收或生成批次。审核 MUST 由具备 `purchase_receipts:audit` 且非制单人的用户执行，并 MUST 记录审核人、时间与原因。

#### Scenario: 超阈值自动待审
- **WHEN** 过磅员提交净重 5001 kg 的收购单
- **THEN** 单据保存成功但标记「大额待审」，验收按钮不可用

#### Scenario: 主管放行大额单
- **WHEN** 采购主管填写原因并审核通过该单
- **THEN** 「大额待审」标记解除，质检员可以继续验收

#### Scenario: 未审核直接验收
- **WHEN** 质检员对仍处于「大额待审」的单据提交验收
- **THEN** 系统拒绝并提示先完成大额审核

### Requirement: 结算单审核与付款门槛

结算单创建后 MUST 处于「待审核」。付款登记 MUST 仅允许「已审核」结算单执行。审核 MUST 由具备 `settlements:audit` 且非制单人的用户完成，并 MUST 记录审核人、审核时间。部分付款与付清后的状态流转 MUST 保持不变。

#### Scenario: 未审核结算单付款
- **WHEN** 财务对「待审核」结算单点击付款登记
- **THEN** 系统拒绝并提示「结算单审核通过后才能付款」

#### Scenario: 财务审核并付款
- **WHEN** 财务先审核结算单，再登记一笔部分付款
- **THEN** 审核状态为「已审核」，付款状态为「部分付」，未付金额正确

#### Scenario: 制单人审核自己的结算单
- **WHEN** 创建结算单的用户尝试审核该单
- **THEN** 系统拒绝并提示「制单人不能审核本人单据」
