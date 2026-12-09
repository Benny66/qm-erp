# operations-cockpit Specification

## Purpose

TBD - created by archiving change i1-gap-closure. Update Purpose after archive.

## Requirements

### Requirement: 老板驾驶舱页面

PC 端 MUST 提供「老板驾驶舱」页面，至少展示当前 I-1 可用的：今日收购单数/净重/金额、本季累计收购量/金额、拒收率、鲜果/梅坯/成品库存、待审批数量（价格表、大额收购、结算单）、过期批次数量。指标 MUST 来自后端实时查询，不得在前端写死。

#### Scenario: 老板查看今日收购
- **WHEN** 老板打开驾驶舱
- **THEN** 首屏显示今日收购单数、净重、金额与本季累计，数据与收购日报一致

#### Scenario: 待审批跳转
- **WHEN** 驾驶舱显示 2 张待审核价格表
- **THEN** 点击该卡片可进入价格表列表并自动带上「待审核」筛选

### Requirement: 未上线模块的展示规则

驾驶舱对 I-2/I-3 才有的「在池总量、在手订单、交付率」MUST 显示为「I-2/I-3 上线后开放」，MUST NOT 用 0 或假数据冒充。

#### Scenario: 在池指标未上线
- **WHEN** 当前版本尚未实现入池
- **THEN** 驾驶舱在池卡片显示「I-2 上线后开放」，不显示 0 kg

### Requirement: 驾驶舱权限与性能

驾驶舱 MUST 要求 `reports:view` 权限。首屏接口 MUST 在 3 秒内返回（P95，开发库 1 万批次以内），且 MUST NOT 因单个指标查询失败导致整页 500，失败指标 MUST 单独降级并提示。

#### Scenario: 无报表权限
- **WHEN** 无 `reports:view` 的用户直接访问 `/cockpit`
- **THEN** 前端进入 403，后端接口返回 403
