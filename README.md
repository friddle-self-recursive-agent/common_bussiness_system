# common_bussiness_system — 独立企业业务系统（商业系统抽象层 + 业务管理层）

| 项 | 值 |
|---|---|
| 定位 | **独立 system**（2026-11-27 用户裁决：不在 core_system 里面）——与 sre_system、codie-bi 同一地位：独立仓、独立运行（不与 core 的 Go 二进制打包）、deploy-system 管理、标准导入格式接入 |
| 双角色 | ① **商业系统抽象层**：基础商业需求/知识/规则/默认 workflow 描述的家；② **业务管理层**：导入并管理其他业务系统（codie-bi、未来的 sre_system…；core_system 也可导入但角色不同——本质是业务管理，非机制托管） |
| 控制台承载 | **业务控制台的默认入口=业务工作台**；对话 / Welcome（核心业务事件·审批·描述）/ Workflow（核心业务层）都以本系统为承载，**主要是业务视角** |
| 权限 | **缺省高权限档**：导入/绑定/页面挂载/workflow 变更默认人审（[specs/permissions.md](specs/permissions.md)） |
| 机制 | 复用 core-system 机制零改造（Apply/Workflow/Permission/Event；P10）；本仓零机制定义，只有业务语义与规范 |
| 状态 | 设计初稿（2026-11-27，待用户评审） |

## 1. 为什么是独立 system

core-system 是机制底座（对象/工作流/审批/事件的通用控制面）；业务语义（商业需求、企业知识、业务规则、业务工作流）不属于机制层——把它们从 core_system 项目里拿出来，放进一个**独立的 system**，就是本仓。

三层关系（2026-11-27 纠偏后口径）：

```
core-system                    机制底座（独立 system）——系统控制台=它的操作视角
common_bussiness_system        本仓：商业抽象层 + 业务管理层（独立 system）——业务控制台=它的操作视角
  ├─ 导入并管理 → codie-bi（现有业务系统，examples/codie-bi.manifest.yaml）
  ├─ 导入并管理 → sre_system（未来；可像插件一样自带页面，自己控制）
  ├─ 可导入 → core_system（角色不同：业务管理视角，非机制托管）
  └─ 其他业务系统…（标准导入格式，specs/system-import.md）
```

旧口径勘误：core_design 曾把 common-business-system 描述为"core_system 里的约束层、实例继承"——**作废**。它不是层，不是继承骨架，是独立 system；被管理的业务系统（如某业务系统）与本系统是"导入/管理"关系，不是"实例继承"关系。

## 2. 本仓结构（= 一个业务 system 的标准仓形）

| 路径 | 内容 | 说明 |
|---|---|---|
| `service.yaml` | **标准导入清单（自举样板）** | 本系统自己就是第一个被导入的对象（dogfood） |
| `docs/requirements.md` | 基础商业需求 | BIZ-REQ-001..012 |
| `docs/knowledge.md` | 商业知识 | 企业分析五域元模式、术语表、领域骨架 |
| `docs/rules.md` | 业务设计规则 | R-BIZ-1..7（承接）+ R-BIZ-8..12（导入族）+ R-BIZ-13..16（关注族） |
| `docs/workflows.md` | 默认 workflow 描述 | BIZ-WF-1..6（导入对账/绑定审批/页面挂载/权限变更/业务对账/描述维护） |
| `docs/concerns.md` | **业务关注项规范** | Concern（关注项）=业务词形 Monitor+AgentRun 声明，只声明不执行（权威机制=core_system concepts/business-scope.md §4） |
| `specs/system-import.md` | **系统导入规范** | manifest schema v1（五段）+ 校验 + 导入流程 |
| `specs/plugin-pages.md` | 自定义页面规范 | 像插件一样自带页面、自己控制（发现/导入/挂载/权限域） |
| `specs/user-system-binding.md` | 用户系统绑定规范 | 被导入系统如何绑定用户系统（账号映射/角色授予/撤销） |
| `specs/permissions.md` | 权限缺省要求 | 高权限缺省：分级、闸点、缺省不放宽 |
| `specs/scope-domains.md` | **业务域规范** | scope 顶层域（core/business/shared）+ scope-service + 默认 workflow 层级 + 软隔离（权威机制=core_system concepts/business-scope.md） |
| `examples/` | 真实示例 | codie-bi/company-info 导入清单、sre-system 页面声明、`concerns/`（Concern 样例）、`workflows/`（4 件 workflow 权威声明样例） |
| `docs/company-info/` | **公司信息业务流完整设计** | 第一个按五域框架构建的具体业务系统实例（对象/流/控制/观测/循环），配套 `examples/company-info.manifest.yaml` |
| `impl/` | 实现占位 | 独立运行形态声明（deploy-system 管理；非 go 打包） |
| `cmd/` | **connectops CLI binary** | 4 个声明 op 的独立执行器（lintctl/driftctl/statusctl/signctl；五方法 get/plan/apply/verify/undo；决策表=docs/ops-decision.md） |
| `internal/` | Go 实现核心 | internal/lint（schema v1 六判据静态闸）+ internal/opswire（cli 信封与统一入口，词形对齐 opschannel.go） |

## 2.1 已构建的业务系统实例：company-info-system

[docs/company-info/README.md](docs/company-info/README.md) 是按本仓五域框架构建的**第一个完整业务流设计**：7 个对象状态机、8 条信息流、6 个控制闸门、7 项指标、5 条对账循环、7 条业务 workflow、2 个页面声明。导入清单 [examples/company-info.manifest.yaml](examples/company-info.manifest.yaml) 已按 schema v1 五段写好，docType 全部取自 core/scheme.yaml 注册表。

> 已知实现缺口（诚实记录，不冒充已上线）：业务控制台的 plugin-page 渲染器尚未实现（declared-unwired，见 impl/business-console.md 演进项）。docType 词形已于 2026-11-29 对齐 core/scheme.yaml 注册表（原 Knowledge/Spec→Desc/Rule，service.yaml 已校正）；manifest/concern/workflow 样例全量 yaml.parse 通过，校验记录见 specs/system-import.md §7。

**导入就是导入这些文档和描述**：把被导入系统的 docs/工作流描述/页面声明/绑定声明接入业务控制台（设计文档面 + 业务视角运行面），零代码打包进 core。

## 3. 与业务控制台的映射

| 业务控制台区 | 承载 |
|---|---|
| 业务工作台（默认入口） | 左=上下文文件树（本仓文档+被导入系统文档）、中=对话、右=详情介绍 |
| 对话 | 业务会话（core-system 会话机制，业务视角词形） |
| Welcome | 核心业务事件 · 审批 · 描述（本系统 scope 投影） |
| Workflow | 核心业务层的 workflow（本仓 docs/workflows.md 的声明面投影） |
| 系统导入 | specs/system-import.md 的流程与审批闸 |

## 4. 演进纪律

- **终态制**：文档只展示最终结果，历史看 git；每概念带可行性分析（用户审阅约定）；
- 规则族编号稳定（R-BIZ-x、BIZ-WF-x、BIZ-REQ-x），实例/被导入系统只允许收紧不允许改名；
- 对 core_design 的回写只走"概念页指针"（concepts/business-system.md 指到本仓），不在 core_design 里长业务语义。
