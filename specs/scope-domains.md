---
name: spec-scope-domains
docType: Rule
scope: common-bussiness-system
---

# 业务域规范（Scope Domains Spec）

> 2026-11-29 用户裁决：scope 加顶层域切面（core/business/shared），目录即域+scope，各注册面带 domains/defaultScope，控制台按域软隔离展示。**机制权威=core_system `concepts/business-scope.md` §2**；本文件是业务侧的接入规范。状态=定稿。

## 1. 三层域

| 域 | 目录 | 覆盖 | 视角 |
|---|---|---|---|
| `core/*` | core 树（改目录） | builtin、global 机制对象、底座 workflow | core 控制台 |
| `business/<system>/` | 新增物理目录 | business-system + 被导入系统（`origin.role=business`） | business 控制台 |
| `shared/*` | 共用机制对象 | Event / Role / Provider / 底座 Workflow | 两台只读投影 |

## 2. scope-service：域的唯一接缝

每个 business 域目录有一个 `scopeRole: scope-agent` 的 ServiceDesc（双向唯一绑一个 agent）：

```yaml
spec:
  scopeRole: scope-agent
  agentBinding: agent/<system>-agent
  concepts: { kinds: [Concern], metrics: [<biz-metric>@business] }
  defaultWorkflows: [ {name: <biz>-reconcile, tier: business-template} ]
  provides: [ {interface: scope-contract@v1, impl: ops}, {interface: concern-contract@v1, impl: ops} ]
  rules: [ {ruleId: R-BIZ-C1, type: lint, checker: concern-gate-check} ]
```

一 scope 一 service 一 agent；三条 lint（域前缀必带 / 每 scope 至多一个 / 一 agent 至多绑一个）。注册走 `provides` 契约对账 + Rule checker，core 零硬编码。

## 3. 默认 Workflow 层级

`builtin-default`（core 出厂，immutableNodes 不动）→ `business-template`（scope-service 自带，导入即带）→ `instance`（fork 副本，只改绑定/审批档）。业务扩展 = Apply 一个 scope-service，不改 core。

## 4. 软隔离（不是墙）

- 控制台默认视图：core profile=`core`、business profile=`business`（shared 折叠）；过渡期 `view=all`；
- **隔离的是"默认看多少"，不是"能看到多少"**：`docsPolicy.read` 默认收敛 + `onDemand=true` 下钻 + `eventScopes` 全域不硬拦；
- 涉及 service 的 agent 必须了解 core 实现（机制词形），文档不做硬隔离——不同切面、同一语境。

## 5. 与本仓其他规范的关系

- `system-import.md` manifest 增 `domains` 字段（被导入系统落哪个域）；
- `plugin-pages.md` 页面挂载按域过滤（business 页只在 business 控制台发现区）；
- `docs/concerns.md` Concern 落 `business/<system>/`；权限缺省仍走 `permissions.md` 五闸。

## 5.1 验收条款（验收锚=examples/ + scope-service）

| # | 验收项 | 判据（可机械判定） | 锚点 |
|---|---|---|---|
| SD-A1 | 三域切面 | `metadata.domains ⊆ {core,business,shared}`；business 系统落 `business/<system>/` | 三件 manifest `domains: [business]`；service.yaml `scope: common-bussiness-system` |
| SD-A2 | 一 scope 一 service 一 agent | scope-service `scopeRole: scope-agent`+`agentBinding`；三条 lint（域前缀/每 scope 至多一 service/一 agent 至多绑一） | 本文件 §2；`impl/business-console.md` mapping 备注 |
| SD-A3 | workflow 层级 | `tier ∈ {builtin-default,business-template,instance}`；样例 `labels.biz/tier` 合规 | `examples/workflows/biz-system-import.yaml`(builtin-default)、`biz-reconcile.yaml`/`ci-reconcile.yaml`(business-template) |
| SD-A4 | 默认 workflow 自带 | scope-service `defaultWorkflows` 声明即对账进业务工作流区；导入即带 | 本文件 §2/§3；`impl/business-console.md` how 表 |
| SD-A5 | 软隔离非墙 | 默认 `view=core`/`view=business`；过渡 `view=all`；`eventScopes` 全域不硬拦 | 本文件 §4 |
| SD-A6 | Concern 落域 | Concern `scope=business/<system>/`；`gate` 缺省 human；target/watch 只引用不复制 | `examples/concerns/company-info.contract-slow.yaml`；R-BIZ-13..16 |

## 6. 可行性

| 风险 | 缓解 |
|---|---|
| 域目录改造成本 | 过渡期 view=all 不阻塞；storage 模板按域前缀 |
| 软隔离误用为硬隔离 | 规范明确 eventScopes 全域，隔离只靠默认 read 范围 |
