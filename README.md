<p align="center">
  <img src="docs/images/banner.png" alt="青梅 ERP — 普宁青梅加工厂全链路管理" width="100%">
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/Vue-3-42B883?logo=vuedotjs&logoColor=white" alt="Vue 3">
  <img src="https://img.shields.io/badge/Element_Plus-2-409EFF" alt="Element Plus">
  <img src="https://img.shields.io/badge/SQLite-WAL-003B57?logo=sqlite&logoColor=white" alt="SQLite">
  <img src="https://img.shields.io/badge/I--2-46%2F49-D9A441" alt="I-2 进度 46/49">
  <img src="https://img.shields.io/badge/License-MIT-2E7D5B" alt="MIT License">
</p>

<p align="center">
  <b>鲜果收购 · 池与在制品 · 生产工单 · 质量检验 · 批次追溯 · 经营仪表盘</b><br>
  面向普宁青梅加工厂的私有化部署 ERP，PC 管理端 + 移动收购 H5 + 微信小程序三端同源。
</p>

---

## 项目状态

| 迭代 | 交付范围 | 状态 |
|---|---|---|
| **I-1 基座与收购** | 基础资料、鲜果收购、收购结算、批次库存、四类审批、经营仪表盘、权限审计 | ✅ 已完成并归档 |
| **I-2 池与生产** | 入池/出池、池内作业与异常、配方/工单/BOM/领料/报工、过程质检、不合格处置、梅坯入库与四类出库拦截 | ✅ 核心链路通过真实联调（46/49） |
| **I-3 成品与销售** | 成品入库、出厂检验、销售发货、追溯报告 | 规划中 |

> I-2 仍有 3 项增强未纳入本轮：领料超 5% 审批与改选原因、配方版本对比、PC 领料改选批次原因。缺口与证据均如实记录在 [`docs/验收记录-I-2.md`](docs/验收记录-I-2.md)。

---

## 界面预览

![鲜果收购](docs/images/preview-purchase.png)

| 池位看板（一池多批 / 四类预警） | 生产工单（领料 / 报工 / 入库） |
|---|---|
| ![池位看板](docs/images/preview-pool-board-crop.png) | ![生产工单](docs/images/preview-work-order.png) |

| 不合格处置（降级 / 报废两级审批） | 登录与品牌配置 |
|---|---|
| ![不合格处置](docs/images/preview-quality.png) | ![登录页](docs/images/preview-login.png) |

---

## 产品海报

<p align="center">
  <a href="docs/poster/青梅ERP_产品海报_3240x4320.png">
    <img src="docs/poster/青梅ERP_产品海报_3240x4320.png" alt="青梅 ERP 产品海报" width="420">
  </a>
</p>

3:4 竖版，3240×4320 高清输出，使用真实收购单、池位看板与不合格处置界面排版。可编辑源文件见 [`docs/poster/海报源文件.html`](docs/poster/海报源文件.html)。

---

## 核心能力

- **鲜果收购**：过磅开单（净重 = 毛重 − 皮重 − 扣杂）、自动取价与超阈值改价审批、验收生成鲜果批次、离线 `client_uuid` 幂等同步。
- **收购结算**：同供应商批量结算、防重复结算、审核后付款、部分付款回写、付款凭证附件。
- **批次库存**：批次台账与流水、冻结/解冻、效期分档、过期自动冻结、盘点审核调整、期初导入。
- **池与在制品**：一池多批 / 一批多池、翻池/补盐/巡池/清洗、盐度异常单、异常关闭后才可出池、部分/全部出池转梅坯。
- **生产与配方**：配方版本与保密等级、工单锁版本、BOM 需求展开、FEFO 领料、关键工序报工、出成率与偏差原因。
- **质量与追溯**：检验项目/方案版本、池检与过程检、自动判定、不合格即冻结、返工/降级/退回/报废处置、批次反查检验记录。
- **出库拦截**：冻结/待处理、质检不合格、过期、陈化期未到四类拦截，扣减流水可追溯。
- **仪表盘与审计**：登录默认进入仪表盘，今日收购、本季汇总、库存概览与待办一屏看完；无仪表盘权限时自动落到第一个有权限的菜单。关键单据动作留痕，操作日志保留不少于 3 年。
- **演示模式**：系统管理 → 演示配置一键开启；开启后仅允许新增、修改、查看，所有删除请求与管理员密码修改由后端拦截，界面同步隐藏删除按钮并给出提示。
- **页内引导**：核心页面内置手指引导，首次进入自动弹出，也可从顶栏「重看引导」按页面选择流程。

---

## 架构

```mermaid
flowchart TB
  subgraph Client["客户端"]
    A["PC 管理端<br/>Vue3 + Element Plus"]
    B["移动收购 H5<br/>Vue3 + Vant"]
    C["微信小程序<br/>uniapp + Vue3"]
  end

  A & B & C --> D["Go + Gin API"]
  D --> E["JWT 鉴权 · RBAC 权限 · 操作日志 · 数据范围"]
  E --> F["Controller → Service → Model"]
  F --> G[("SQLite WAL / MySQL")]
  F --> H["附件 · Excel 导入导出 · 品牌配置"]
```

四个端共享同一套协议与工程铁律，由护栏（Go guard + ESLint）强制：

- **统一响应**：`{code, message, data}`，分页 `{list, total, page, page_size}`。
- **统一鉴权**：JWT（`Authorization: Bearer <token>`），401/403 由前端拦截器统一处理。
- **RBAC**：用户—角色—权限三级模型，受保护路由挂 `PermissionRequired("<资源>:<动作>")`。
- **多端统一**：状态管理固定 `stores/`、路径别名 `@` → `src/`、JSON tag 使用 snake_case。
- **架构护栏**：分层、响应协议、权限注册、依赖登记、菜单归组、关联字段选择器均编译为会失败的检查。

---

## 技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go 1.21+ / Gin / GORM / SQLite（纯 Go，WAL）+ MySQL / JWT / bcrypt / excelize |
| 前端 | Vue 3 / Vite / Element Plus / Pinia / Vue Router / axios / dayjs |
| 移动端 | Vue 3 / Vite / Vant / Pinia / Vue Router / axios |
| 小程序 | uniapp（@dcloudio CLI）/ Vue 3 / Pinia / uni-mp-weixin |

依赖清单的唯一真相见 [`deps.yaml`](deps.yaml)。新增依赖必须登记并附理由，否则 `make test` 失败。

---

## 快速开始

**环境要求**：Go ≥ 1.21、Node.js ≥ 18、npm ≥ 9。

```bash
# 1. 安装依赖
cd backend && go mod tidy && cd ..
cd frontend && npm install && cd ..

# 2. 同时启动后端与前端
make dev
```

访问 `http://localhost:5173`，登录后默认进入「仪表盘」，默认账号 `admin / admin123`。开发模式另建 `boss`、`buyer1`、`wh1`、`qc1`、`qc2`、`pool1` 六个演示成员（密码均为 `123456`），角色分工见 [`docs/操作指引.md`](docs/操作指引.md)。

| 服务 | 默认地址 |
|---|---|
| 后端 API | `http://localhost:8080` |
| PC 管理端 | `http://localhost:5173` |
| 移动端 H5（可选） | `http://localhost:5174` |
| 微信小程序（可选） | `miniapp/dist/dev/mp-weixin/` |

移动端与小程序启动方式：

```bash
cd mobile && npm install && npm run dev
cd miniapp && npm install && npm run dev:mp-weixin
```

小程序真机联调需在 `miniapp/src/manifest.json` 填入 `mp-weixin.appid`，并在小程序后台配置后端 HTTPS 域名；微信登录需在 `backend/config.yaml` 的 `wechat` 段配置 `app_id` / `secret`。

---

## 验证

```bash
make test              # 后端测试 + internal/guard 架构护栏
make lint              # go vet + 四端 ESLint
make smoke             # 基座冒烟：启动 → 登录 → 受保护路由 → 数据权限
make smoke-purchase    # 收购链路：开单 → 验收 → 批次 → 盘点 → 导出
make smoke-approvals   # 审批闭环：价格/质检/大额/结算、越权、附件、驾驶舱
make uat-i1            # UAT-01：200 单开单/验收、结算对账、审计留痕
make smoke-i2          # I-2：入池 → 池检 → 异常拦截 → 出池 → 工单 → 领料 → 报工 → 入库
make uat-i2            # I-2：一池多批 / 一批多池占比与出池追溯
make smoke-mobile      # 移动端页面、工作台配置与权限码
make smoke-theme       # 按钮/主题契约：Vant 跟随品牌色、PC 操作色统一
```

2026-12-10 最近一次结果：`make lint`、PC/移动端构建、`make smoke-theme`、`make smoke-guide` 全部通过；2026-12-09 的 `go test ./...`、I-1 回归、`uat-i2`、`smoke-i2` 同样通过。验收证据：

- [`docs/验收记录-I-1.md`](docs/验收记录-I-1.md) · [`docs/验收截图-i1-gap-closure/`](docs/验收截图-i1-gap-closure/)
- [`docs/验收记录-I-2.md`](docs/验收记录-I-2.md) · [`docs/验收截图-i2-pool-production/`](docs/验收截图-i2-pool-production/)

---

## 目录结构

```text
qm-erp/
├── backend/                 # Go + Gin + GORM，Controller → Service → Model
│   ├── _example/            # 新模块黄金路径唯一范例
│   ├── internal/guard/      # 架构护栏测试
│   └── static/              # 品牌 logo / favicon / 登录背景
├── frontend/                # Vue3 + Element Plus PC 管理端
├── mobile/                  # Vue3 + Vant 移动收购 H5
├── miniapp/                 # uniapp 微信小程序
├── contracts/openapi.yaml   # 接口契约（字段与响应形状唯一真相）
├── docs/                    # 规范文档、验收记录、截图、产品海报、代码导航
├── openspec/                # 规格驱动变更记录（changes + specs）
├── deps.yaml                # 依赖登记表
├── eslint.config.js         # 四端共享 ESLint 护栏
└── Makefile                 # 统一命令入口
```

具体到「哪类代码在哪个文件」，先读 [`docs/map.md`](docs/map.md)。

---

## 新增业务模块

```bash
make gen name=asset                         # 自建分组，URL /assets
make gen name=asset_categories group=asset  # 注入已有分组，URL /asset/asset_categories
```

生成器从 `backend/_example/` 产出后端三层骨架、路由/AutoMigrate/权限码接线，以及前端页面、API 与两级分组菜单。生成文件带 `// TODO: 业务逻辑` 锚点，填充即可。

> 新增模块禁止照抄 `views/system/` 五件套；唯一范例是 `backend/_example/`。详细约定见 [`AGENTS.md`](AGENTS.md)、[`backend/CLAUDE.md`](backend/CLAUDE.md)、[`frontend/CLAUDE.md`](frontend/CLAUDE.md)。

---

## 文档导航

| 想知道什么 | 读哪里 |
|---|---|
| 多端统一铁律、依赖登记、验证入口 | [`AGENTS.md`](AGENTS.md) |
| 后端分层 / RBAC 接线 / 数据库约定 | [`backend/CLAUDE.md`](backend/CLAUDE.md) |
| 前端请求封装 / 菜单结构 / 命名 | [`frontend/CLAUDE.md`](frontend/CLAUDE.md) |
| 代码导航地图、新模块命名 | [`docs/map.md`](docs/map.md) |
| 接口契约 | [`contracts/openapi.yaml`](contracts/openapi.yaml) |
| 协议 / 鉴权 / 配置 / 依赖 | `docs/API协议.md`、`docs/鉴权与权限.md`、`docs/配置体系.md`、`docs/依赖管理.md` |
| I-2 规格与设计 | [`openspec/changes/i2-pool-production/`](openspec/changes/i2-pool-production/) |
| 默认角色/成员/字典与操作指引 | [`docs/操作指引.md`](docs/操作指引.md) |
| 产品海报与可编辑源文件 | [`docs/poster/`](docs/poster/) |

---

## License

[MIT](./LICENSE) © Benny66
