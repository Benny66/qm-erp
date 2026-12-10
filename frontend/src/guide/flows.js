// 引导内容表：业务侧唯一需要维护的文件。
//
// 字段契约（与 docs/基座可抽取能力-功能描述.md P0-1 一致）：
//   GUIDE_VERSION  数字。版本 +1 后所有账号的「已看过」记录失效，重新引导一次。
//   GUIDE_FLOWS    流程数组。
//     key          流程唯一标识，重看入口与 useGuide().start(key) 都用它。
//     title/desc   重看入口列表中的标题与一句话说明。
//     permission   字符串或数组（任一满足）；不满足则整条流程不展示、不自动启动。
//     auto         是否在首次进入时自动启动（仅登录后、且当前路由能命中该流程）。
//     steps[].route      该步所在路由，与当前路由不同时引擎会先跳转再等目标出现。
//     steps[].target     对应页面里 data-tour 的值。
//     steps[].placement  top / bottom / left / right，空间不足时引擎自动翻转。
//     steps[].permission 可选；不满足则跳过该步且不计入进度总数。
//
// 增加引导不需要改引擎：页面加 data-tour → 这里加一条步骤 → 跑 make smoke-guide 校验。
export const GUIDE_VERSION = 3

export const GUIDE_FLOWS = [
  {
    key: 'dashboard',
    title: '仪表盘怎么看',
    desc: '今日收购、待办事项、库存概览与异常提示',
    permission: 'reports:view',
    auto: true,
    steps: [
      {
        route: '/dashboard',
        target: 'dash-kpis',
        title: '先看今天的经营盘子',
        desc: '今日收购单、净重、金额与拒收率一眼看完；数字异常时再进收购单核对明细。',
        placement: 'bottom',
        permission: 'reports:view',
      },
      {
        route: '/dashboard',
        target: 'dash-todo',
        title: '待办直接点进去处理',
        desc: '待审价格表、大额收购与待审结算都从这里进入；数字是当前待处理条数。',
        placement: 'left',
        permission: 'reports:view',
      },
      {
        route: '/dashboard',
        target: 'dash-inventory',
        title: '库存概览看结构',
        desc: '按物料类别看库存量与批次数；过期批次会单独提示，先处理风险再排产。',
        placement: 'top',
        permission: 'reports:view',
      },
    ],
  },
  {
    key: 'system-user',
    title: '用户管理怎么用',
    desc: '先筛人、再建人、最后在表格里核对与维护',
    permission: 'users:view',
    auto: true,
    steps: [
      {
        route: '/system/user',
        target: 'user-search',
        title: '先筛出目标用户',
        desc: '用户多的时候先在这里按用户名、姓名或手机号收窄范围，再操作表格。',
        placement: 'bottom',
        permission: 'users:view',
      },
      {
        route: '/system/user',
        target: 'user-create',
        title: '新人从这里建',
        desc: '点「新增用户」填账号、姓名与部门；留空密码时默认初始密码为 123456。',
        placement: 'bottom',
        permission: 'users:create',
      },
      {
        route: '/system/user',
        target: 'user-table',
        title: '日常维护都在这一张表',
        desc: '每行的编辑、重置密码、启停用与删除都在最右侧操作列；删除不可恢复。',
        placement: 'top',
        permission: 'users:view',
      },
    ],
  },
  {
    key: 'purchase-receipt',
    title: '鲜果收购怎么查',
    desc: '筛选收购单、核对过磅与验收结果、导出进货查验台账',
    permission: 'purchase_receipts:view',
    auto: true,
    steps: [
      {
        route: '/purchase/receipt',
        target: 'receipt-filters',
        title: '先按供应商、状态与日期筛选',
        desc: '现场开单在移动收购 H5；PC 端负责核对、验收、大额审核与导出。',
        placement: 'bottom',
        permission: 'purchase_receipts:view',
      },
      {
        route: '/purchase/receipt',
        target: 'receipt-table',
        title: '一行就是一笔收购',
        desc: '净重 = 毛重 − 皮重 − 扣杂；状态「已过磅」可验收，大额单需先完成审核。',
        placement: 'top',
        permission: 'purchase_receipts:view',
      },
      {
        route: '/purchase/receipt',
        target: 'receipt-export',
        title: '进货查验一键导出',
        desc: '导出当前筛选结果为台账，供市场监管进货查验或内部对账使用。',
        placement: 'bottom',
        permission: 'purchase_receipts:export',
      },
    ],
  },
  {
    key: 'purchase-settlement',
    title: '收购结算怎么付',
    desc: '筛未结清、批量结算、审核后付款并留凭证',
    permission: 'settlements:view',
    auto: true,
    steps: [
      {
        route: '/purchase/settlement',
        target: 'settlement-filters',
        title: '先筛出要结的供应商',
        desc: '按供应商、结算状态与日期收窄；新单从未结算或部分结算开始。',
        placement: 'bottom',
        permission: 'settlements:view',
      },
      {
        route: '/purchase/settlement',
        target: 'settlement-create',
        title: '同供应商合并结算',
        desc: '选供应商后勾选未结算收购单，系统带出金额与已付/未付；防重复结算由后端校验。',
        placement: 'bottom',
        permission: 'settlements:create',
      },
      {
        route: '/purchase/settlement',
        target: 'settlement-table',
        title: '审核后才能付款',
        desc: '先审核再付款；部分付款会回写未付金额，付款凭证可在详情里上传。',
        placement: 'top',
        permission: 'settlements:view',
      },
    ],
  },
  {
    key: 'pool-board',
    title: '池位看板怎么用',
    desc: '看池位占用、入池、异常预警与出池状态',
    permission: 'pools:view',
    auto: true,
    steps: [
      {
        route: '/production/pool',
        target: 'pool-cards',
        title: '池卡一眼看占用',
        desc: '空闲池可直接入池；「在用」池会显示批次、在池量与天数，异常/逾期未翻/盐度低会亮预警。',
        placement: 'bottom',
        permission: 'pools:view',
      },
      {
        route: '/production/pool',
        target: 'pool-actions',
        title: '入池与预警筛选在这里',
        desc: '「鲜果入池」支持一池多批来源；左侧可按逾期未翻、盐度低、到期未出、未关闭异常筛选。',
        placement: 'bottom',
        permission: 'pools:view',
      },
      {
        route: '/production/pool',
        target: 'pool-table',
        title: '批次去向看这张表',
        desc: '点「详情」记录翻池/补盐/巡池、发起池检、登记异常；异常未关闭时不能出池。',
        placement: 'top',
        permission: 'pools:view',
      },
    ],
  },
  {
    key: 'work-order',
    title: '生产工单怎么跑',
    desc: '建工单、下达、领料、报工、末道检验与入库',
    permission: 'production_orders:view',
    auto: true,
    steps: [
      {
        route: '/production/orders',
        target: 'order-actions',
        title: '从新建工单开始',
        desc: '选成品、配方与计划量；下达后工单锁定配方版本，再进入领料。',
        placement: 'bottom',
        permission: 'production_orders:create',
      },
      {
        route: '/production/orders',
        target: 'order-table',
        title: '按状态推进，不跳步',
        desc: '草稿→已下达→领料中→加工中→已完工待检→已入库。领料按 BOM 展开、库存 FEFO 选批。',
        placement: 'top',
        permission: 'production_orders:view',
      },
      {
        route: '/production/orders',
        target: 'order-table',
        title: '报工与末道检验',
        desc: '每道工序填投入/产出/损耗原因；末道关键工序自动发起过程检验，合格后才能入库。',
        placement: 'top',
        permission: 'production_orders:report',
      },
    ],
  },
  {
    key: 'production-inbound',
    title: '入库单怎么确认',
    desc: '梅坯/辅料入库、来源工单与池批次追溯',
    permission: 'inbound_orders:view',
    auto: true,
    steps: [
      {
        route: '/production/inbound',
        target: 'inbound-filters',
        title: '先按类型与状态查',
        desc: '梅坯与辅料包材分开看；草稿可继续编辑，已入库只读并可追溯来源。',
        placement: 'bottom',
        permission: 'inbound_orders:view',
      },
      {
        route: '/production/inbound',
        target: 'inbound-create',
        title: '新建入库单',
        desc: '选类型、仓库与来源工单/池批次，再填物料、数量与袋数；保存后仍是草稿。',
        placement: 'bottom',
        permission: 'inbound_orders:create',
      },
      {
        route: '/production/inbound',
        target: 'inbound-table',
        title: '草稿确认后才算入库',
        desc: '点「确认入库」才会生成库存与流水；已入库单据不会再显示确认按钮。',
        placement: 'top',
        permission: 'inbound_orders:view',
      },
    ],
  },
  {
    key: 'quality-flow',
    title: '质检与不合格怎么处理',
    desc: '检验单录入、判定复核、不合格冻结与降级/报废审批',
    permission: 'qc_inspections:view',
    auto: true,
    steps: [
      {
        route: '/quality/inspections',
        target: 'qc-filters',
        title: '先找待检与不合格',
        desc: '按状态、类型、单号/来源/批次筛选；池检、过程检、原料检都在这里。',
        placement: 'bottom',
        permission: 'qc_inspections:view',
      },
      {
        route: '/quality/inspections',
        target: 'qc-table',
        title: '录入实测值并提交判定',
        desc: '点「检验」填实测值；必检项不合格会自动冻结批次，并生成不合格处置单。',
        placement: 'top',
        permission: 'qc_inspections:view',
      },
      {
        route: '/quality/nonconformities',
        target: 'nc-table',
        title: '不合格品在这里闭环',
        desc: '返工/降级/报废/退回四类处置；报废销毁与退回供应商必须两名不同审批人。',
        placement: 'top',
        permission: 'nonconformities:view',
      },
      {
        route: '/quality/nonconformities',
        target: 'nc-actions',
        title: '审批前先看处置口径',
        desc: '降级会转「让步接收 + 正常」放行；返工转「待处理/待检」，不会直接恢复可用。',
        placement: 'bottom',
        permission: 'nonconformities:view',
      },
    ],
  },
  {
    key: 'inventory-batch',
    title: '批次台账怎么查',
    desc: '按物料、仓库、检验与效期筛选，冻结异常批次',
    permission: 'inventory:view',
    auto: true,
    steps: [
      {
        route: '/inventory/batch',
        target: 'batch-filters',
        title: '组合筛选批次',
        desc: '支持批次号/来源单号、物料、仓库、检验状态、库存状态与效期分档。',
        placement: 'bottom',
        permission: 'inventory:view',
      },
      {
        route: '/inventory/batch',
        target: 'batch-table',
        title: '可用量才是可出库量',
        desc: '点「详情」看流水与质检记录；冻结/不合格/过期/陈化期未到会被出库拦截。',
        placement: 'top',
        permission: 'inventory:view',
      },
    ],
  },
]
