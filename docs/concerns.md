---
name: biz-concerns
docType: Rule
scope: common-bussiness-system
---

# 业务关注项（Concern）规范

> 2026-11-29 用户裁决：业务上层概念用 **Concern（关注项）** 统一承载——"我声明关心什么，系统替我盯着，命中了先给我看、再按我定的规矩处理"。**权威分层**：业务语义与概念=本文件（2026-11-30 用户裁决：Concern 概念从 core_design BusinessScope 移入本仓）；机制/契约=core_system `concepts/scope-system.md` §4 指针 + `core/scheme.yaml` kind=Concern + `concern-contract` Interface；机制承载原理=core_system `concepts/doctype-scope.md`。状态=定稿。

## 1. 定义与边界

Concern 是**业务词形的 Monitor + AgentRun 声明**：只声明**关注什么、条件、命中做什么、闸档**，**本身不执行**——执行一律落 workflow（core-system-developer-loop 入口形态 / 指定 workflow）。

**是**：业务关注的声明面（target/watch/condition/action/gate/brakes）+ 编译映射到既有机制。

**不是**：不是新指标类型（Metrics/DataMetrics 不复制，只引用，见 §4）；不是执行器（不跑 agent、不发 op）；不是第二个系统控制台（业务词形投影，机制归 core）。

## 2. 声明 schema（与 core scheme kind=Concern 同形）

```yaml
apiVersion: biz/v1
kind: Concern
metadata: { name: vip-consumption-watch, scope: business/company-info-system, revision: 1 }
spec:
  target: { system: bi-system, entity: vip_consumption, ref: "WorkService/global/bi-system#data.entities[vip_consumption]" }
  watch: { metrics: [vip_daily_amount], dataMetrics: [vip_feed_slo], events: [MetricThreshold, ExternalChanged, DriftReport] }
  condition: { op: gt, limit: 100000, window: 1d, consecutive: 2 }
  action:
    - { kind: notify, target: role/biz-approver }
    - { kind: draft-report, target: DesignDoc/business/... }
    - { kind: workflow, target: workflows/ci-review, mode: propose }
  gate: human
  owner: role/biz-operator
  brakes: { cooldown: 2m, maxFiresPerWindow: 10 }
status: { phase: watching, lastFired: null, hitCount: 0, drift: null }
```

## 3. 生命周期

```
declared → validating（target 可达/watch 引用在册/condition 谓词合法/gate 档合法）
  → approved（人审闸 BIZ-WF-4 同档）→ watching
  → fired（命中：按 action 编译执行，brakes 限流，gate 人审）
  → reconciling（域一致态对账：声明↔绑定，BIZ-WF-5 扩展态）→ watching
  → retired（声明 retired + 审批）
```

## 4. 编译映射（零新机制）

| Concern 字段 | 落到既有机制 |
|---|---|
| `target` | WorkService `data` 面实体引用（不复制数据） |
| `watch` + `condition` | Metrics/DataMetrics 阈值 → `MetricThreshold` 事件；`DriftReport` 事件直接消费；连续 N 拍窗口聚合防抖 |
| `action.notify` | Event dispatch → notification/* |
| `action.draft-report` | 三段式 draft 管线（session 第 2 段，人 apply） |
| `action.workflow` | Event → dispatch → Workflow（core-system-developer-loop 入口形态） |
| `gate` | Apply 人审闸 + ApprovalNeeded（CBS 五闸之一） |
| `brakes` | 复用 workflow brakes 强制默认（cooldown 2m / 变更上限 10） |

**BusinessMetrics 不建**：Metrics 已 appliesTo ServiceDesc（业务系统也是 ServiceDesc），业务指标 = `Metrics@business scope`；再建即双源（R-BIZ 双权威漂移同款）。

## 5. 规则（R-BIZ-13 族，落地在 docs/rules.md）

- **R-BIZ-13 关注声明**：一切"实时关注替我处理"需求写成 Concern，禁止散落为散装脚本/硬编码阈值；
- **R-BIZ-14 只声明不执行**：Concern 无执行面，命中必落 workflow；禁止在 Concern 内嵌 op 调用；
- **R-BIZ-15 引用不复制**：target/watch 只引用 WorkService.data / Metrics / DataMetrics，不复制数据或指标定义；
- **R-BIZ-16 闸缺省**：gate 缺省 human；`auto` 必带 overrides+approvedBy（permissions spec），`permission-change` 不可自批。

**暂缓项（2026-11-29 裁决：暂时不做）**：Concern 的 `gate`/`brakes` 档位与 CBS 五闸（specs/permissions.md）的逐档对齐——当前各自保留独立档位词表，后续轮次再统一。

## 6. 场景例（同一概念、不同实例）

| 场景 | target | watch | action |
|---|---|---|---|
| BI 看 VIP 消费 | bi-system / vip_consumption | 消费额指标+流 SLO | notify + draft-report + workflow 复核 |
| 开源 ERP 库存监控 | erp / inventory | 同步流 SLO + 对账漂移 | DriftReport + propose-reconcile |
| 反馈系统工单积压 | feedback / tickets | 积压指标 + 外部变更 | notify + workflow（feedback 修复闭环入口） |

## 7. 可行性分析

| 风险 | 说明 | 缓解 |
|---|---|---|
| 声明与执行劈叉 | 声明业务层、执行 core workflow | 编译映射表入 scheme `concern-contract` Interface；对账 BIZ-WF-5 加域一致态 |
| 关注风暴 | 多 Concern 同拍命中 | `consecutive` + brakes + dedup 窗口聚合 |
| 越权执行 | action 直接发 op | R-BIZ-14 禁止内嵌 op；gate 缺省 human |
