---
name: company-info-reconcile
docType: WorkflowDesign
scope: company-info-system
---

# 公司信息：对账循环（Reconcile）

> 5 条 level-triggered 对账循环，幂等、全量、收敛而非"结完"。差异=对账失败事件 + DriftReport，升级三路（BIZ-WF-5）。

## 循环表

| ID | 对账对象 | 判据（声明 ↔ 现实） | 周期 | 差异事件 |
|---|---|---|---|---|
| L1 | 主体信息 | manifest/docs 声明 ↔ 工商现实态 | 每日 | `EntityDrift` |
| L2 | 银行账实 | 账面记录 ↔ 银行对账单（逐笔） | 日终 | `BankReconcileDiff` |
| L3 | 组织架构 | OrgUnit 声明 ↔ HR 现实 + Role 绑定 | 每周 | `OrgRoleDrift` |
| L4 | 合同履约 | Contract 状态/节点 ↔ 业务系统现实 | 每日 | `ContractDrift` |
| L5 | 披露一致 | Report 已发布 ↔ 披露渠道现实 | 每次披露后 | `DisclosureDrift` |

## 升级三路

```
差异检出 → 对账失败事件 + DriftReport
  ├─ owner-workflow：触发对应业务工作流（BIZ-WF-6 文档维护 / 重提审批）
  ├─ root：升级到 root agent 重新判定
  └─ 通知：送达挂载 role 的人（审批主体）
```

**禁止跑完即忘**：每拍对账都产出 InSync 或差异；静默吞差异=缺陷（R-BIZ-7）。

## 与 BIZ-WF-5 四态的对应

| BIZ-WF-5 态 | 本系统落点 |
|---|---|
| ①导入态 | manifest ↔ 本目录 docs 一致（L1 附带） |
| ②绑定态 | userSystemBinding ↔ 绑定台账（L3 附带） |
| ③挂载态 | pages 声明 ↔ 驾驶舱挂载（页面对账） |
| ④文档同步态 | 本目录 ↔ 设计文档面（git HEAD sha 对比，零新机制） |

## 可行性

| 风险 | 说明 | 缓解 |
|---|---|---|
| 外部源延迟 | 对账窗口内现实未更新 | 窗口 + 幂等键 + 连续 N 拍升级 |
| 循环风暴 | 多循环同拍爆发 | 复用 core-system 事件 dedup：`reconcile:<system>:<loop>` 窗口聚合 |
