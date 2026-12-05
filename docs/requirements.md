---
name: biz-requirements
docType: Requirements
scope: common-bussiness-system
---

# 基础商业需求（BIZ-REQ）

> 本系统的需求面：商业系统抽象层要满足什么、业务管理层要能做什么。编号稳定（BIZ-REQ-xxx），新增只追加不改名；每条带验收判据。状态=设计初稿（2026-11-27，待评审）。

## A. 商业系统抽象层（放"业务系统设计规则/知识/规范"的家）

### BIZ-REQ-001 商业需求与知识的单一权威
商业需求、商业知识、业务设计规则、默认 workflow 描述在本仓单点维护；core_design 只留概念页指针，不双写。
**验收**：任一业务规则全仓唯一权威文本；core_design/business-system.md 指针可达。

### BIZ-REQ-002 五域知识框架可用
企业分析五域元模式（对象→流→控制→观测→循环）+ StateModel/Finance 两 DocType + R-BIZ 规则族构成第一版知识骨架；新业务系统导入时按此框架归类自己的对象/流/闸门/指标/循环。
**验收**：codie-bi 导入清单能用五域框架完整归类其业务对象（示例即验）。

### BIZ-REQ-003 规则可继承可收紧
被导入系统继承 R-BIZ 规则族；允许收紧（更严的主体纪律/更多闸门），不允许放宽红线（账实分离/现实态系统回写/无指标不上线）。
**验收**：manifest 无 `rules.relax` 字段（schema 层面不存在放宽表达）。

## B. 业务管理层（导入并管理其他系统）

### BIZ-REQ-004 标准导入格式
任一业务系统以 manifest（五段：docs/workflows/pages/userSystemBinding/permissions）+ 文档本体导入；导入=文档与描述接入业务控制台，零代码打包进 core。
**验收**：codie-bi 以 examples/codie-bi.manifest.yaml 形态可导入；schema 校验拒绝缺段。

### BIZ-REQ-005 插件式自定义页面
系统可自带页面、自己控制（发现/导入/挂载/权限域独立）；业务控制台不代写页面逻辑；挂载默认人审。
**验收**：sre-system 示例 pages 声明可被发现→审批→挂载；未审批页面不出现在业务控制台。

### BIZ-REQ-006 用户系统绑定
被导入系统可声明绑定用户系统（账号映射/角色授予/撤销）；绑定变更走审批；无绑定系统只能用匿名/本地能力。
**验收**：binding 段 schema 校验 + 绑定变更触发 BIZ-WF-2 审批。

### BIZ-REQ-007 导入/管理 core_system 的业务视角
core_system 可被导入，但其角色标注为 `mechanism-base`：业务管理视角（看它作为业务资源：服务目录/成本/审批），不是机制托管（不接管其 cored/文档库）。
**验收**：manifest `origin.role: mechanism-base` 时导入面只投影服务目录与状态，不出现文档库管理动作。

### BIZ-REQ-008 管理动作业务视角词形
对被导入系统的管理动作（启停/升级/对账/审批）在业务控制台以业务词形呈现（不暴露机制黑话）；机制细节回系统控制台看。
**验收**：业务控制台无 cored/docsRoot 等机制词；同一对象两台各说各话。

## C. 运行与治理

### BIZ-REQ-009 高权限缺省
导入、页面挂载、绑定变更、workflow 变更、权限变更五类闸默认人审；分级配置可按系统/动作收紧放宽，但缺省不放宽。
**验收**：specs/permissions.md 闸点表五项齐；schema gates 缺省=全闸。

### BIZ-REQ-010 独立运行与部署管理
本系统独立运行（不与 core Go 打包）；运行面由 deploy-system 管理；主线持久化（本系统不可丢失，对照内置侧独立 sqlite 可丢失隔离）。
**验收**：impl/README 声明运行形态；service.yaml deploy 段完整。

### BIZ-REQ-011 循环对账纪律
导入态、绑定态、页面挂载态、文档同步态都有 level-triggered 对账（BIZ-WF-5）；对账失败抛对账失败事件+DriftReport，不静默。
**验收**：BIZ-WF-5 声明四态判据；失败词形=对账失败事件。

### BIZ-REQ-012 文档维护闭环
本仓文档的变更走对话/提案→人审→落库（与 core-system Apply 同机制）；漂移（声明与实现不符）由对账发现并生成 DriftReport。
**验收**：BIZ-WF-6 声明维护流；示例漂移样例可走通词形。

## 可行性分析

| 风险 | 等级 | 说明 | 缓解 |
|---|---|---|---|
| 抽象层内容空心（只有框架没有货） | ⚠️ 中 | 知识/规则若全是骨架，导入失去意义 | 第一批货=R-BIZ 族+五域元模式已实；codie-bi 导入作为第一批真实填充 |
| 管理面过度机制化 | ⚠️ 中 | 业务管理退化为第二个系统控制台 | BIZ-REQ-008 词形纪律+管理动作白名单（导入/绑定/页面/审批/对账） |
| 导入格式霸权 | ⚠️ 低 | manifest 要求过严导致系统接不进来 | schema v1 五段最小化；pages/binding 可缺席（缺席=诚实降级不冒充） |
| core_system 双角色混淆 | ⚠️ 中 | 既当底座又当被管理对象，视角打架 | BIZ-REQ-007 role 标注机制化（mechanism-base 投影受限） |

**结论：可行。全部需求落在"manifest+文档接入+既有审批/对账机制"上，零新机制；真实工作量在第一批知识填充与 codie-bi 导入实测。**
