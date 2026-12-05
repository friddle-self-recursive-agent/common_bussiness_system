---
name: spec-permissions
docType: Rule
scope: common-bussiness-system
---

# 权限缺省要求（Permissions Spec）

> 2026-11-27 用户裁决：**默认要求权限和权限要求很高**。本文件定业务管理层的权限缺省：五类闸、分级、豁免纪律。状态=设计初稿（2026-11-27，待评审）。

## 1. 缺省档（strict-default）

| 闸点 | 触发动作 | 缺省 | 说明 |
|---|---|---|---|
| `system-import` | 导入/manifest 变更 | 人审 | 五段逐项+豁免逐条（BIZ-WF-1） |
| `page-mount` | 自带页面首次挂载/版本变更 | 人审 | R-BIZ-10（BIZ-WF-3） |
| `binding-change` | 用户系统绑定建立/角色变更/撤销 | 人审 | R-BIZ-11（BIZ-WF-2） |
| `workflow-change` | 业务工作流声明变更 | 人审 | 默认 workflow 是业务纪律本体 |
| `permission-change` | 闸点分级调整/豁免审批 | 人审（不可自批） | biz-admin 也不能豁免自己 |

**缺省不放宽**：五闸全闭是出厂态；任何放宽必须是显式的分级配置（下节），且分级配置本身的变更走 permission-change 闸。

## 2. 分级配置（可收紧放宽的受控面）

```yaml
permissions:
  profile: strict-default          # 出厂档
  overrides:
    - system: codie-bi             # 逐系统逐闸分级
      gate: page-mount
      level: semi                  # strict（必审）| semi（小版本自动+结构性必审）| auto（豁免台账留痕）
      approvedBy: <审批人>
      reason: <为什么可以放宽>
```

约束：
1. `permission-change` 闸自身永不进 auto/semi（不得用豁免解锁豁免）；
2. overrides 逐条带 approvedBy+reason，进豁免台账；巡检统计豁免率（豁免率高=规范该改，不是常态旁路）；
3. 被导入系统不得自带 overrides（申请放宽=它向本系统提案，由本系统人审定夺）。

## 3. 主体与凭据纪律

1. **agent 无权定夺**：自动化只吃判定（校验/对账/起草），定夺（批准/驳回）是人审主体的事（R-BIZ-3 同源）；
2. **发布域与写域分立**：业务控制台的人（approver）经审批动作落库，凭据不经手被导入系统（凭据引用式，永不复制进控制台）；
3. **审批即留痕**：每个闸的通过/驳回都进台账（approval_log 同机制），主体/时间/理由可回查；
4. **最小知情面**：业务控制台投影只读声明与现实态；机制管理动作（重启/迁移/改库）不在业务面出现（R-BIZ-12）。

## 4. 与 core-system 权限系统的关系

机制全复用：闸=Apply 准入的人审档（P7/P8）+ApprovalNeeded 事件+审批区；本规范只是把五类业务动作**缺省钉在人审档**并加分级受控面。零新权限机制。

## 验收条款（验收锚=examples/ + 五闸）

> 每条判据可机械判定；正例=四件 manifest 的 permissions 段。验收=声明面自检，审批运行见 §4。

| # | 验收项 | 判据（可机械判定） | 锚点 |
|---|---|---|---|
| PM-A1 | 五闸齐+缺省全闭 | `permissions.gates` 五项齐（system-import/page-mount/binding-change/workflow-change/permission-change）；缺省=全闸 | 四件 manifest 均显式列五闸 |
| PM-A2 | profile 必填 | `profile` 存在且=`strict-default`（出厂档）；缺省拒绝 | 四件 manifest `profile: strict-default` |
| PM-A3 | 分级受控 | `overrides` 逐条带 `approvedBy`+`reason`；`permission-change` 闸永不进 auto/semi | 本文件 §2 约束 1/2 |
| PM-A4 | 不可自批 | biz-admin 不豁免自己；approver 不批自己发起的动作 | 本文件 §2/可行性；R-BIZ-16 |
| PM-A5 | 豁免留痕 | `exemptions` 逐条 `reason`+`approvedBy` 进台账；豁免率可巡检 | `specs/system-import.md` §2 `exemptions?`；本文件 §3 |
| PM-A6 | 零新机制 | 闸=Apply 人审档+ApprovalNeeded 事件+审批区；无第二套权限实现 | `impl/business-console.md` how 表；本文件 §4 |

## 可行性分析

| 风险 | 等级 | 说明 | 缓解 |
|---|---|---|---|
| 高门槛拖慢日常操作 | ⚠️ 中 | 每步人审在日常小操作上过重 | 分级受控面（semi/auto 留痕放宽）+豁免率巡检；闸只钉在五类高危动作上，日常查看零闸 |
| overrides 变相全开 | ⚠️ 中 | 逐系统放宽累积成事实上全开 | 豁免率指标+overrides 定期复审（对账⑤扩展态）；permission-change 不可自批 |
| 双角色越权（approver 兼 operator 自批） | ⚠️ 中 | 同一人起草+批准 | 角色互斥规则（biz-approver 不得批自己发起的动作；机制面同 core-system 审批既有纪律） |
| 台账膨胀 | ⚠️ 低 | 审批留痕长期堆积 | 台账=审计日志只增不减（观测面聚合视图），不进待办计数（event.md 规则 20 同口径） |

**结论：可行。五闸缺省全闭+分级受控面+豁免台账，全部落在既有 Apply 人审档/审批机制上，零新机制；运营成本靠分级与豁免率巡检平衡，安全底线（permission-change 不可自批、缺省不放宽）不可协商。**
