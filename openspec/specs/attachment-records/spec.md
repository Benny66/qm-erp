# attachment-records Specification

## Purpose

TBD - created by archiving change i1-gap-closure. Update Purpose after archive.

## Requirements

### Requirement: 供应商资质附件

供应商档案 MUST 支持上传、查看和下载资质附件（许可证、合格证明、检验报告、采购协议）。附件 MUST 通过 `owner_type=supplier` 与 `owner_id=供应商ID` 归属，上传与查看 MUST 受供应商查看/编辑权限控制。

#### Scenario: 上传供应商资质
- **WHEN** 采购主管在供应商抽屉上传一份 PDF 资质文件
- **THEN** 附件记录保存成功，抽屉附件列表出现该文件

#### Scenario: 停用供应商仍可查看历史资质
- **WHEN** 仓管员查看已停用供应商的历史资质
- **THEN** 系统允许查看与下载，不允许新增或修改

### Requirement: 供应商评估记录

供应商 MUST 支持结构化评估记录，至少包含评估日期、评估人、评估结论、备注和附件。评估记录 MUST 按时间倒序展示，新增 MUST 记录创建人。评估结论 MUST 与供应商当前评估状态分开保存，避免历史记录被覆盖。

#### Scenario: 新增评估记录
- **WHEN** 品控主管为供应商新增一条「合格」评估并上传报告
- **THEN** 评估记录出现在列表顶部，附件可下载，供应商当前评估状态不被自动改写

#### Scenario: 非授权用户新增评估
- **WHEN** 无 `suppliers:edit` 权限的用户尝试新增评估
- **THEN** 系统拒绝并返回 403

### Requirement: 结算付款凭证附件

结算单付款登记 MUST 支持上传付款凭证，凭证 MUST 通过 `owner_type=settlement_payment` 与 `owner_id=结算单ID` 归属。未上传凭证不阻塞付款，但界面 MUST 提示补传。

#### Scenario: 付款后补传凭证
- **WHEN** 财务完成一笔付款后上传银行回单
- **THEN** 结算详情显示凭证文件，可下载

#### Scenario: 付款无凭证
- **WHEN** 财务登记付款但未上传凭证
- **THEN** 付款成功，详情页显示「待补凭证」提示
