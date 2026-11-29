---
name: impl-business-console
docType: ImplDoc
scope: common-bussiness-system
ownerRefs: [{kind: ServiceDesc, name: common-bussiness-system}]
---
# ImplDoc — common_bussiness_system 怎么实现（导入/挂载/对账的运行形态）

> 承接 impl/README.md 的运行形态声明；词形参照 core_system_instance 仓 impl/*.md（how/guarantees/mapping）。
> 本系统独立运行、deploy-system 管理（R-BIZ-8）；机制全复用 core-system（Apply/Workflow/Permission/Event），本文件只声明**接入面怎么落地**。

## how

| Desc 条款 | 实现 |
|---|---|
| manifest 静态校验闸（BIZ-WF-1 validating 相，specs/system-import.md §3） | 独立 lint 进程（schema v1 六判据：apiVersion/kind、五段结构、kebab-case 命名、docs 可达+frontmatter、docType 在 core/scheme.yaml 注册表内、红线规则无放宽表达）；落点待裁决（impl/README open item 2）——v1 本仓自带 lint 脚本起步，控制台导入面内置校验为演进项 |
| 系统导入（BIZ-WF-1） | manifest 入库=Apply（core-system 机制）；docs 段经 design-docs 投影接入设计文档面；workflows 声明进业务工作流区；awaiting-approval 挂 core-system 审批区（ApprovalNeeded 事件） |
| 页面挂载（BIZ-WF-3，specs/plugin-pages.md） | **declared-unwired**：plugin-page 渲染器尚未实现；落地需先在 `core_system_workservice/web/src` 补 section 挂载组件（tools/welcome 预置区词表）；v1 只有声明面（manifest.pages）+ 发现区声明行，不冒充已上线（docs/company-info/pages.md 同口径） |
| 用户系统绑定（specs/user-system-binding.md） | principal 映射到 core-system 权限系统 Role 绑定；四角色词表 v1（biz-viewer/operator/approver/admin）映射为 Role 声明的业务视角投影；零新权限机制 |
| 业务对账（BIZ-WF-5） | v1 先收①导入态（manifest↔接入文档面）与④文档同步态（git HEAD sha 对比）——纯文档面零新投影面；②绑定态③挂载态随投影面落地接入 |
| 观测面（docs/company-info/metrics.md） | 指标采样落独立 sqlite（可丢失隔离，lossyAllowed=false 的主线库不含观测流水）；阈值只在声明面注册，代码不硬编码 |

## guarantees

- 导入幂等：同 revision 重导入=no-op；revision 递增走变更路（specs/system-import.md §6）。
- 拒绝显式：静态闸拒绝=显式列缺失段/坏行，不静默；未声明能力不投影（R-BIZ-9）。
- 审批留痕：五闸通过/驳回进 approval_log（permissions spec §3）；审计不删。
- 对账不吞差异：每拍产 InSync 或对账失败事件+DriftReport（R-BIZ-7）。

## mapping 备注

- docType 对齐：本仓 docs 全部取 core/scheme.yaml 注册表（service.yaml 2026-11-29 已校正 Knowledge/Spec→Desc/Rule）；
- scope-service 接缝：`scopeRole: scope-agent` ServiceDesc + `defaultWorkflows: [ci-reconcile@business-template]`（specs/scope-domains.md §2；样例=examples/workflows/ci-reconcile.yaml）；
- 权威 workflow 声明形式=core_system_instance/examples/workflows/*.yaml（apiVersion core/v1, kind Workflow）；本仓 examples/workflows/ 四件（biz-system-import/biz-reconcile/ci-reconcile/ci-contract-sign）按同形落位。

## 演进项（declared-unwired 清单）

1. plugin-page 渲染器与 section 挂载组件（控制台侧）；
2. 绑定态/挂载态对账投影面（BIZ-WF-5②③）；
3. manifest 静态校验器从 lint 脚本收编进控制台导入面；
4. Concern 编译映射的 scheme `concern-contract` Interface 注册（docs/concerns.md §4）。

## 可行性分析（逐组件）

> 词形参照 I 仓 impl/*.md 的「可行性（逐组件）」表：评级 ✅/⚠️ + 风险/约束 + 缓解，落地顺序给退出条件。

| 组件 | 评级 | 风险/约束 | 缓解 | 验收锚 |
|---|---|---|---|---|
| manifest 静态闸 | ✅ | schema v1 六判据可机械判定 | 本仓 lint 脚本起步；docType 取注册表（service.yaml 已校正） | specs/system-import.md 验收 SI-A1..A6 |
| 系统导入（BIZ-WF-1） | ✅ | 纯文档/声明接入，复用 Apply+审批 | manifest 入库=Apply；awaiting-approval 挂人审 | examples/workflows/biz-system-import.yaml |
| 页面挂载（BIZ-WF-3） | ⚠️ 有条件 | plugin-page 渲染器未实现（declared-unwired） | v1 只声明面+发现区声明行，不冒充上线；渲染器列演进项 1 | examples/sre-system.pages.yaml；specs/plugin-pages.md PP-A5 |
| 用户系统绑定 | ✅ | principal 映射依赖外部用户系统可用性 | 四角色词表投影为 Role 声明；degraded 快照显式降级（不静默放行） | specs/user-system-binding.md USB-A1..A3 |
| 业务对账（BIZ-WF-5） | ⚠️ 有条件 | ②③态投影面未齐 | v1 先收①④态（纯文档面）；②③随投影面落地接入 | examples/workflows/biz-reconcile.yaml；specs/scope-domains.md SD-A4 |
| Concern 编译 | ⚠️ 有条件 | `concern-contract` Interface 未在 scheme 注册 | 只声明不执行（R-BIZ-14）；注册列演进项 4，不阻塞 v1 | examples/concerns/company-info.contract-slow.yaml |

## 落地顺序（阶段→退出条件）

| 阶段 | 范围 | 退出条件 |
|---|---|---|
| C0 | 三件 manifest + 页面/concern/workflow 样例全量 yaml.parse 通过；docType 对齐注册表 | §7 校验记录全绿；SI-A1/A2 通过 |
| C1 | 系统导入（BIZ-WF-1）+ 导入态/文档同步态对账（BIZ-WF-5① ④） | 首轮对账产 imported；diff 产 DriftReport 不静默 |
| C2 | 绑定态对账投影面（BIZ-WF-5②）+ 页面渲染器（演进项 1/2） | 挂载态声明↔呈现一致；未审批页面不上屏 |
| C3 | 静态校验器收编进控制台导入面（演进项 3）+ concern-contract 注册（演进项 4） | overrides/exemptions 台账可巡检；Concern 编译映射可机读 |

## 审阅标注区

| 标记 | 位置 | 说明 |
|---|---|---|
| | | |
