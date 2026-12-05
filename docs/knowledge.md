---
name: biz-knowledge
docType: Desc
scope: common-bussiness-system
---

# 商业知识（Knowledge）

> 商业系统抽象层的知识面：怎么用同一把刀分析任何企业/业务系统。编号引用词形 `knowledge.md#K-x`。状态=设计初稿（2026-11-27，待评审）。

## K-1 企业分析元模式：对象→流→控制→观测→循环

任何企业的实际运行状态可用同一套切法归类（与 core-system 架构决策树同构）：

| 步 | 问的问题 | 落点 |
|---|---|---|
| 对象 | 企业在管什么（单据/合同/项目/资产/事项） | 每个业务对象=一个状态机（StateModel），现实态=Status |
| 流 | 数据/信息在对象与角色间怎么走 | 声明侧 DataDesign（entities/flows）；未声明的流不得投产 |
| 控制 | 哪里有闸门（审批/预算/权限） | 权限系统 + Proposal 审批 + ApprovalNeeded |
| 观测 | 怎么知道运行正常 | Metrics 声明 + MetricsInfo 序列 + 阈值事件；观测只读 |
| 循环 | 怎么持续拉齐现实与账面 | Workflow 循环（level-triggered；收敛而非完成） |

**用途**：导入一个业务系统时，用这五问把它的业务语义逐项归类进 manifest（docs/workflows/binding）；归类不出的=还没想清楚，先补声明再导入。

## K-2 状态基词表（继承缺省，可扩充不可改名）

```
draft → submitted → approved → executing → done
任意态 → cancelled（留痕）；submitted → rejected
```

迁移主体纪律：提出人提交 / 审批主体定夺 / 执行体推进 / 验证通过完结 / 有权限者取消。实例（被导入系统）只允许：新增状态词（闭合集扩充）、收紧主体纪律；不允许放宽"现实态系统回写"。

## K-3 账实分离观（业务铁律）

- **账面**（预算/计划/科目/闸门规则）= 意图，声明在文档（Spec 侧）；
- **实况**（逐笔流水/发生额）= 业务系统自有代码与自有账本库承接——**控制面事件总线绝不当账本**（带去重、可丢弃）；
- **现状数字**禁止手填，只许从流水推导投影；
- 对账失败必须上报（对账失败事件+DriftReport），"跑完即忘"=缺陷。

## K-4 闸门观（钱动必审、高权限缺省）

企业动作的风险不是均匀的：财务闸门动作（超预算/预算变更/对外付款）、权限变更、系统导入/挂载=高危档，默认人审。自动化只吃"判定"，不吃"定夺"——判定是计算，定夺是责任。

## K-5 系统目录观（业务管理层的世界模型）

业务管理层的世界=一张**系统目录**：

| 字段 | 含义 | 例 |
|---|---|---|
| 系统 | 一个独立运行业务体 | codie-bi、sre_system、core_system |
| 角色 | `business`（业务系统）/ `mechanism-base`（机制底座，导入受限）/ `abstraction`（本系统自己） | codie-bi=business |
| 状态 | imported / running / degraded / drifting | 对账产出现实态 |
| 绑定 | 用户系统绑定态 | bound / unbound |
| 页面 | 自带页面挂载态 | mounted / pending-approval |

目录是投影（现实态系统回写），不是手填账。

## K-6 术语表（机读友好词形）

| 术语 | 英文 | 定义 |
|---|---|---|
| 导入 | Import | 按标准格式把一个系统的文档/工作流描述/页面/绑定接入业务控制台 |
| 绑定 | Binding | 被导入系统与用户系统之间的账号映射与角色授予关系 |
| 页面挂载 | Page mount | 被导入系统自带页面在业务控制台的发现→审批→呈现 |
| 业务事件 | Business event | 核心业务层的系统级事件（导入/审批/漂移/生命周期），非高频业务流水 |
| 业务工作流 | Business workflow | 本仓 docs/workflows.md 声明的默认流程（导入对账/绑定审批等） |
| 描述 | Description | 被导入系统的 goal/desc 文档（业务控制台 Welcome 区的"描述"来源） |

## K-7 业务域（Scope Domain）

scope 顶层切面 `core`/`business`/`shared`，目录即域+scope；每个 business 域有一个 scope-service（一 scope 一 service 一 agent），承载概念/默认 workflow/规则，通过 Interface 契约注册到 core。**隔离是切面不是墙**：默认看多少（docsPolicy.read 收敛）≠ 能看到多少（onDemand 下钻 + eventScopes 全域）。权威=core_system `concepts/business-scope.md`；本仓规范=`specs/scope-domains.md`。

## K-8 关注项（Concern）

"我声明关心什么、系统替我盯着、命中先给我看再按规矩处理" = Concern 声明（target/watch/condition/action/gate）。**只声明不执行**，命中落 workflow；引用 Metrics/DataMetrics 不复制（BusinessMetrics 不建）。业务层所有"实时监控/替我处理"需求统一为 Concern 实例。权威=`docs/concerns.md`。

## 可行性分析

| 风险 | 等级 | 说明 | 缓解 |
|---|---|---|---|
| 知识面停在元模式、缺行业知识 | ⚠️ 中 | 五域框架通用但各行业细节不同 | 框架+实例填充制：每导入一个系统沉淀一份领域知识附录（docs/ 下追加） |
| 基词表覆盖不了复杂业务态 | ⚠️ 低 | 财务/履约有更细状态 | K-2 允许闭合集扩充；扩展词随 StateModel 声明入库 |
| 术语中英混用漂移 | ⚠️ 低 | 页面/manifest/文档词形不一致 | K-6 表为准；lint 可查未注册术语 |

**结论：可行。知识面是"框架+填充"制，第一版五节即可支撑导入；深度靠每次真实导入积累，不预先空想。**
