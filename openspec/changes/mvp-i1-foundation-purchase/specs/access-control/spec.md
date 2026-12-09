## ADDED Requirements

### Requirement: 业务角色种子与权限分配

系统 MUST 内置 PRD 3.1 的 12 个角色（老板、过磅员、采购主管、财务、车间主任、池工、操作工、仓管、质检员、品控主管、销售跟单、系统管理员），并按 PRD 3.2 权限矩阵初始化菜单与操作权限。

角色初始化 MUST 幂等：重复启动 MUST NOT 覆盖管理员后续调整。

#### Scenario: 首次初始化生成角色
- **WHEN** 系统首次启动完成种子初始化
- **THEN** 12 个业务角色存在，且每个角色拥有矩阵中对应的权限码

#### Scenario: 重复启动不覆盖调整
- **WHEN** 管理员调整「仓管」权限后重启服务
- **THEN** 已调整的权限保持不变，缺失的内置角色才补齐

### Requirement: 权限码与最小权限

所有受保护接口 MUST 按权限码校验，权限码 MUST 采用「资源复数:动作」格式（如 `purchase_receipts:create`、`inventory:view`）。无权限请求 MUST 返回 403。

前端隐藏入口 MUST NOT 被视为权限边界；越权直达接口 MUST 被服务端拒绝。

#### Scenario: 越权直达接口
- **WHEN** 无 `purchase_receipts:audit` 权限的用户直接调用审核接口
- **THEN** 服务端返回 403，单据状态不变

### Requirement: 仓库级数据范围

角色 MUST 可按仓库配置数据范围。未配置仓库规则的资源 MUST 沿用现有「不受限」行为；配置后 MUST 仅返回授权仓库的数据。

数据范围解析失败 MUST 返回 500，MUST NOT 降级为全量数据。

#### Scenario: 仓管仅见授权仓库
- **WHEN** 仓管角色被授权仓库 A，查询批次库存
- **THEN** 只返回仓库 A 的批次，仓库 B 的批次不可见

#### Scenario: 未配置规则不受限
- **WHEN** 某角色对库存资源没有仓库规则
- **THEN** 该角色按既有行为可见全部仓库（超级管理员与默认全量口径不变）

#### Scenario: 解析失败不放全量
- **WHEN** 数据范围解析过程中数据库报错
- **THEN** 接口返回 500，不返回任何业务数据

### Requirement: 制单与审核分离

系统 MUST 强制制单人不能审核本人单据。超级管理员特批审核 MUST 记录特批原因。

该规则 MUST 同时作用于收购单、结算单与盘点单。

#### Scenario: 财务自审结算单
- **WHEN** 财务创建结算单后点击审核
- **THEN** 系统拒绝并提示「制单人不能审核本人单据」

#### Scenario: 超管特批留痕
- **WHEN** 超级管理员审核自己创建的单据并填写特批原因
- **THEN** 审核成功，审计记录包含「特批」标记与原因

### Requirement: 导出独立授权

供应商、客户、质检报告与配方数据的导出 MUST 使用独立权限码（如 `exports:supplier`、`exports:customer`），与查看权限分离。导出成功 MUST 记录操作人、导出对象、筛选条件与时间。

#### Scenario: 只有查看权限不能导出
- **WHEN** 用户拥有 `suppliers:view` 但没有 `exports:supplier`
- **THEN** 导出接口返回 403，且不生成文件

#### Scenario: 导出留痕
- **WHEN** 拥有导出权限的用户导出供应商名录
- **THEN** 审计日志记录本次导出及行数

### Requirement: 账号停用保留历史

账号停用后 MUST NOT 登录；其历史单据的操作人姓名 MUST 仍可显示，MUST NOT 因账号删除而丢失。

#### Scenario: 停用账号无法登录
- **WHEN** 已停用账号尝试登录
- **THEN** 系统返回账号已停用

#### Scenario: 历史单据仍显示操作人
- **WHEN** 查看该账号停用前创建的收购单
- **THEN** 制单人姓名正常显示
