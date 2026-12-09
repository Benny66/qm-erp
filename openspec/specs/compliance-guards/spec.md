# compliance-guards Specification

## Purpose

TBD - created by archiving change i1-gap-closure. Update Purpose after archive.

## Requirements

### Requirement: 拒收处置方式必填

验收结论为「拒收」时，系统 MUST 要求同时填写拒收原因与处置方式（退回/当场分选/其他），任一为空 MUST 拒绝提交。

#### Scenario: 只填原因不填处置
- **WHEN** 质检员提交拒收结论并只填写原因
- **THEN** 系统拒绝并提示「拒收必须填写处置方式」

### Requirement: 过期批次自动冻结

系统 MUST 在启动时与每日定时任务中扫描到期日期早于当天的批次，将其库存状态置为「冻结」。已过期批次 MUST NOT 被解冻；人工解冻 MUST 返回明确错误。

#### Scenario: 启动时冻结过期批次
- **WHEN** 系统启动时存在到期日期为昨天的正常批次
- **THEN** 该批次库存状态变为「冻结」，可用量为 0

#### Scenario: 解冻过期批次
- **WHEN** 仓管员尝试解冻一个已过期批次
- **THEN** 系统拒绝并提示「已过期批次不能解冻，请走报废或处置流程」

### Requirement: 操作日志保留

操作日志 MUST 只追加、不可清空。系统 MUST NOT 提供清空全部操作日志的接口或界面入口，日志保存期限 MUST 满足 PRD 的 ≥3 年要求。

#### Scenario: 管理员寻找清空入口
- **WHEN** 管理员打开操作日志页
- **THEN** 页面不显示「清空操作日志」按钮，后端也不存在清空路由

#### Scenario: 直接调用旧清空接口
- **WHEN** 使用旧地址 `DELETE /api/logs/operation` 发起请求
- **THEN** 返回 404 或 403，日志不被删除
