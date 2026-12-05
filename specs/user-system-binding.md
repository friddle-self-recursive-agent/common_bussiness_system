---
name: spec-user-system-binding
docType: Rule
scope: common-bussiness-system
---

# 用户系统绑定规范（User System Binding Spec）

> 被导入系统可以**自己绑定用户系统**——账号从哪来、谁是谁、能以什么角色进本系统。本规范定绑定的声明、审批与生命周期。状态=设计初稿（2026-11-27，待评审）。

## 1. 三个模式（mode）

| mode | 语义 | 例 |
|---|---|---|
| `owned` | 被导入系统自带用户系统（自己是权威） | 一个自带账号体系的 SaaS 面板 |
| `bound` | 绑定既有用户系统（引用其身份与角色） | codie-bi 绑定统一用户系统；本系统绑定 core-user-system |
| `shared` | 与其他系统共享同一用户系统实例 | 同一组织的多个业务系统共享一套账号 |

缺席=未绑定：只能匿名/本地能力，控制台对其投影**不冒充已登录态**（R-BIZ-11）。

## 2. 绑定声明（manifest 段4）

```yaml
userSystemBinding:
  mode: bound
  userSystemRef: { name: core-user-system, scope: global }   # 用户系统引用（系统目录内可解析）
  accountMapping: principal      # 主体映射（principal 一对一认领）；禁止逐账号复制（R-BIZ-11）
  roles: [biz-viewer, biz-operator]   # 申请授予的最小角色集（缺省=只读 biz-viewer）
```

## 3. 最小化纪律（R-BIZ-11 执行口径）

1. **principal 映射**：用户在用户系统认领主体后映射到本系统身份；不复制账号表、不同步口令；
2. **最小角色集**：roles 逐个声明、逐个人审；缺省只读；申请更高角色=BIZ-WF-2 审批；
3. **变更留痕**：绑定建立/角色变更/撤销都进绑定台账（谁、授了什么、为什么、何时撤）；
4. **撤销同审**：撤销绑定也是变更（防静默抽权导致业务中断）；
5. **对账**：绑定态对账（BIZ-WF-5②）核对声明 ↔ 台账 ↔ 用户系统现实授权三方一致。

## 4. 与 core-system 权限系统的关系

- 用户系统的角色（biz-viewer/biz-operator…）映射到 core-system 权限系统的 Role 绑定（机制复用）；
- 映射关系本身是声明面（本仓 roles 词表 = 权限系统 Role 声明的业务视角投影）；
- 权限变更永远走 BIZ-WF-4（人审），本规范不给任何自动提权通道。

## 5. 角色词表 v1

| 角色 | 能做什么 | 对应闸 |
|---|---|---|
| `biz-viewer` | 看业务控制台投影（目录/事件/审批列表） | 无（缺省可授） |
| `biz-operator` | 发起导入/对账/文档提案 | system-import、workflow-change |
| `biz-approver` | 批五类闸（导入/挂载/绑定/workflow/权限） | 全部 |
| `biz-admin` | 闸点分级调整、豁免审批 | permission-change（必人审，不可豁免自身） |

## 验收条款（验收锚=examples/ + BIZ-WF-2）

> 每条判据可机械判定；正例=codie-bi/company-info/service.yaml 的 binding 段，缺席例=sre-system.pages.yaml。

| # | 验收项 | 判据（可机械判定） | 锚点 |
|---|---|---|---|
| USB-A1 | 三模式+缺席 | `mode ∈ {owned,bound,shared}`；缺席=未绑定（不冒充已登录态） | 正例=三件 manifest `mode: bound`；缺席例=`sre-system.pages.yaml`（注释已声明） |
| USB-A2 | principal 映射 | `accountMapping: principal`；schema 无逐账号复制字段 | 三件 manifest 均 `principal` |
| USB-A3 | 最小角色集 | `roles ⊆ v1 四角色词表`（biz-viewer/operator/approver/admin）；缺省只读 | company-info 三角色；codie-bi 单 `biz-viewer` |
| USB-A4 | 变更审批+留痕 | BIZ-WF-2 相位齐；撤销同审；台账字段=谁/授了什么/为什么/何时撤 | `docs/workflows.md` BIZ-WF-2；本文件 §3 |
| USB-A5 | 绑定态对账 | BIZ-WF-5② 声明↔台账↔用户系统现实授权三方一致；漂移=对账失败事件 | `docs/workflows.md` BIZ-WF-5②；`impl/business-console.md` 演进项 2 |

## 可行性分析

| 风险 | 等级 | 说明 | 缓解 |
|---|---|---|---|
| 用户系统不可用时业务面失登 | ⚠️ 中 | bound 模式强依赖外部用户系统 | degraded 投影（缓存授权快照+显式降级词形）；不静默放行 |
| principal 认领冒领 | ⚠️ 中 | 认领环节被冒充 | 认领动作本身走用户系统认证；首次认领人审可选（strict 档默认开） |
| 角色爆炸 | ⚠️ 低 | 每系统自造角色失控 | 词表 v1 固定四角色；新角色=本规范变更（审批+lint） |
| shared 模式租户隔离 | ⚠️ 中 | 共享账号体系跨系统越权 | shared 绑定逐系统独立 roles 声明；对账②校验跨系统角色无串扰 |

**结论：可行。绑定是纯声明+既有权限系统映射，零新机制；principal 映射与四角色词表 v1 足够起步；最大风险（外部用户系统可用性）用降级投影+缓存快照兜住。**
