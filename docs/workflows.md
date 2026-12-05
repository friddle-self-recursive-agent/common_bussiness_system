---
name: biz-workflows
docType: WorkflowDesign
scope: common-bussiness-system
---

# 默认 Workflow 描述（BIZ-WF）

> 业务管理层默认流程的声明面。编号稳定（BIZ-WF-x）；运行承载=core-system Workflow 机制（相位机/审批闸/对账循环），本文件只做业务描述。状态=定稿（终态制）。

> **默认 Workflow 层级（2026-11-29）**：`builtin-default`（core 出厂，immutableNodes 不动）→ `business-template`（scope-service 的 `defaultWorkflows` 自带，导入即带）→ `instance`（fork 副本，只改绑定值/审批档）。Concern 命中执行的 workflow 落在本层级内。权威=core_system `concepts/business-scope.md` §4 + `specs/scope-domains.md` §3。

## BIZ-WF-1 系统导入（biz-system-import）

- **触发**：SystemImportRequested（用户在业务控制台提交导入，或 CLI）
- **相位**：`drafted（清单起草）→ validating（schema/lint 静态闸）→ awaiting-approval（人审：五段+豁免逐项）→ importing（docs/工作流描述/页面声明接入设计文档面）→ reconciling（BIZ-WF-5 首轮对账）→ imported`
- **闸**：awaiting-approval 必人审（R-BIZ-9/高权限缺省）；豁免声明逐条审
- **失败**：静态闸拒绝=退回起草并显式列拒绝项；对账失败=转 BIZ-WF-5 升级路
- **业务词形**：导入、清单、审阅、接入、对账（机制词不出现在业务面）

## BIZ-WF-2 用户系统绑定审批（biz-binding-approval）

- **触发**：BindingRequested（绑定建立/角色变更/撤销）
- **相位**：`requested → least-privilege-review（最小角色集核对，R-BIZ-11）→ awaiting-approval → applied → reconciling（绑定态对账）→ bound|unbound`
- **闸**：一切绑定变更必人审；撤销绑定同审（防静默抽权）
- **留痕**：绑定台账逐次记录（谁、授了什么、为什么、何时撤）

## BIZ-WF-3 页面挂载（biz-page-mount）

- **触发**：PageMountRequested（被导入系统声明/更新自带页面）
- **相位**：`declared → discovering（控制台发现新页面声明）→ awaiting-approval（挂载/版本变更人审，R-BIZ-10）→ mounted → reconciling（挂载态对账）→ 挂载生效`
- **闸**：首次挂载与每次版本变更都审；未审批页面绝不出现在业务控制台
- **权限域**：页面运行无控制台凭据（受限投影起步，沙箱演进见 specs/plugin-pages.md）

## BIZ-WF-4 权限变更（biz-permission-change）

- **触发**：PermissionChangeRequested（闸点分级调整/豁免申请）
- **相位**：`requested → impact-review（影响面：哪些系统/动作被放宽）→ awaiting-approval → applied → reconciling（闸点态对账）→ done`
- **闸**：人审必经；豁免申请逐条带理由并进台账（豁免率巡检可见）

## BIZ-WF-5 业务对账循环（biz-reconcile）

- **触发**：reconcile（ReconcileTick/定时；level-triggered、幂等、全量）
- **对账四态**：①导入态（manifest ↔ 接入文档面一致）②绑定态（声明 ↔ 绑定台账一致）③挂载态（声明页面 ↔ 控制台呈现一致）④文档同步态（本仓文档 ↔ 设计文档面一致）
- **收敛语义**：只有 InSync（此刻一致），没有"结完"；差异=对账失败事件+DriftReport，升级三路（owner-workflow、root、通知）——静默吞差异=缺陷

## BIZ-WF-6 文档维护（biz-docs-maintain）

- **触发**：DriftReport（声明与实现不符）或常规提案
- **相位**：`proposed（对话/提案起草）→ awaiting-approval → applied（Apply 落库）→ synced（对账确认同步态）`
- **纪律**：本仓文档变更同走审批；编号稳定性检查入 lint（R-BIZ-x/BIZ-WF-x/BIZ-REQ-x 不改名）

## 可行性分析

| 风险 | 等级 | 说明 | 缓解 |
|---|---|---|---|
| 六条流程全走人审，吞吐低 | ⚠️ 中 | 导入批次大时审批堆积 | 分级配置保留（strict-default 可按系统放宽）；低危系统可声明 semi 档（豁免台账） |
| 对账四态判据的数据面未齐 | ⚠️ 中 | 挂载态/绑定态投影需要控制台面支持 | v1 先收①④态（纯文档面零新机制）；②③随投影面落地接入 |
| workflow 描述与引擎词形漂移 | ⚠️ 低 | 业务相位词 ↔ 引擎 transitions 映射 | 映射表随导入清单落 manifest.workflows；BIZ-WF-5④ 对账把关 |

**结论：可行。全部六条落在既有 Workflow 机制（相位机+审批闸+对账循环）上，新增的只有业务判据与词形；v1 可先跑①④态对账（零新投影面），②③随控制台投影面接入。**
