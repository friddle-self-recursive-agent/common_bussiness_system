---
name: spec-system-import
docType: Rule
scope: common-bussiness-system
---

# 系统导入规范（System Import Spec v1）

> 独立业务系统接入业务控制台的标准格式。设计权威=本文件；schema 即合同。状态=设计初稿（2026-11-27，待评审）。

## 1. 原则

1. **导入=文档与描述接入**：接入的是 manifest 声明的 docs、workflow 描述、页面声明、绑定声明——不是代码打包、不是机制接管（R-BIZ-8）。
2. **manifest 即事实**（R-BIZ-9）：未声明的能力不出现在业务控制台（无声明不投影）。
3. **独立运行**：被导入系统独立运行，运行面归 deploy-system；控制台只消费其声明与现实态投影。
4. **高权限缺省**：导入全程默认人审（specs/permissions.md）。

## 2. Manifest Schema v1（五段）

```yaml
apiVersion: biz/v1
kind: SystemImport
metadata:
  name: <system-name>          # kebab-case；=居住地 scope（目录即 scope 惯例）
  displayName: <人话名>
  revision: <int>
  domains: [core|business|shared]   # 2026-11-29 业务域切面（权威=core_system concepts/business-scope.md；本仓 specs/scope-domains.md）
spec:
  goal: <一句话使命>
  origin:
    repo: <org>/<repo>          # 设计文档权威仓
    layout: standard            # standard=本仓目录形（docs/ specs/ examples/ impl/）
    role: business              # business | mechanism-base（core_system 专用受限角色）
  deploy:
    managedBy: deploy-system
    runtime: standalone
    lossyAllowed: <bool>        # true=内置侧语义（独立 sqlite 可丢失隔离）；false=主线持久化
  docs:                         # 段1：文档接入（docType 对齐 core_design 词表）
    - { path, docType, importance: 0-100, tags: [type:tag] }
  workflows:                    # 段2：默认 workflow 描述（声明面）
    - { name, doc: <path#anchor>, trigger: <eventType|reconcile> }
  pages:                        # 段3：自带页面声明（可整段缺席=无自定义页面）
    - { id, kind: native|plugin, section, title, entry?, selfControlled: true }
  userSystemBinding:            # 段4：用户系统绑定（可缺席=未绑定，诚实降级）
    mode: owned|bound|shared
    userSystemRef: { name, scope }
    accountMapping: principal
  permissions:                  # 段5：权限缺省（profile 必填；gates 缺省=五闸全闭）
    profile: strict-default
    gates: [system-import, page-mount, binding-change, workflow-change, permission-change]
    exemptions?: [ { gate, reason, approvedBy } ]   # 逐条豁免，必带理由+审批人
```

**缺席语义**：pages/userSystemBinding/exemptions 可缺席（缺席=诚实降级：无自定义页面/未绑定/无豁免）；docs 段非空为导入最低要求（空 docs=没东西可导入，拒绝）。

## 3. 静态校验闸（导入即验，BIZ-WF-1 validating 相）

| 闸 | 判据 | 违反 |
|---|---|---|
| schema 完整 | apiVersion/kind/五段结构合法 | 拒绝+列缺失段 |
| 命名 | name kebab-case 且=scope；全局唯一 | 拒绝 |
| docs 可达 | 每个 path 在 origin.repo 存在且含 frontmatter | 拒绝+列坏行 |
| docType 合法 | 在 core_design DocType 词表内 | 拒绝+建议最近合法值 |
| 规则红线 | schema 无放宽表达（R-BIZ-3/需求 BIZ-REQ-003）；exemptions 逐条带理由 | 拒绝或转人审 |
| 角色受限 | role=mechanism-base 时禁声明 pages/binding 段 | 拒绝（BIZ-REQ-007） |

## 4. 导入流程（BIZ-WF-1 的业务面）

```
用户提交 manifest → 静态闸（秒级，显式拒绝词形）
→ 人审（五段逐项+豁免逐条；审批点=业务控制台审批区）
→ 接入：docs 进设计文档面（design-docs 投影）；workflows 声明进业务工作流区；
       pages 进发现区待挂载审批（BIZ-WF-3）；binding 进绑定审批（BIZ-WF-2）
→ 首轮对账（BIZ-WF-5①导入态）→ imported（系统目录投影置 imported）
```

## 5. 现实态投影（系统目录）

导入后系统目录字段（docs/knowledge.md K-5）：状态（imported/running/degraded/drifting，对账产出现实态）、绑定态、挂载态。目录只读手填，现实态系统回写（P2 移植）。

## 6. 版本与退役

- manifest.revision 递增=变更声明；变更走 BIZ-WF-1 的变更路（静态闸+人审，不需要重导 docs 面已同步部分——对账④态判增量）；
- 退役=manifest 标注 `spec.retired: true` + 审批 → 目录置 retired（投影降为只读历史），接入文档面保留（审计不删）。

## 验收条款（验收锚=examples/ + 静态闸）

> 每条判据可机械判定；正例=本仓三件 manifest，反例=构造后过静态闸应拒绝。验收=声明面自检，运行承载见 BIZ-WF-1。

| # | 验收项 | 判据（可机械判定） | 锚点 |
|---|---|---|---|
| SI-A1 | 五段 schema 完整 | `apiVersion: biz/v1`+`kind: SystemImport`；docs 段非空；yaml.parse 通过；五段结构合法 | 正例=`examples/codie-bi.manifest.yaml`/`examples/company-info.manifest.yaml`/`service.yaml`；反例=删 docs→拒绝并列缺失段 |
| SI-A2 | docType 合法 | 所有 `docs[].docType` ∈ `core/scheme.yaml` docTypes 注册表；出现 `Description`/`Knowledge`/`Spec`=拒绝 | 三件已全量对齐（Desc/Requirements/DataDesign/StateModel/Metrics/WorkflowDesign/Rule）；反例=codie-bi 旧 `Description` 词形 |
| SI-A3 | 命名与域切面 | `name` kebab-case 且=`scope`（缺省 scope=name）；`domains ⊆ {core,business,shared}` | 三件 name/domains 合规（均 `[business]`） |
| SI-A4 | docs 可达 | 每条 `path` 在 `origin.repo` 可达且含 frontmatter；失败=显式暂缓不冒充通过 | `service.yaml` 8 条 docs 路径本机可达（见 §7 校验记录） |
| SI-A5 | 无放宽表达 | schema 无 `rules.relax`；`exemptions` 逐条带 `reason`+`approvedBy` | codie-bi 注释留痕（Description→Desc 校正）；反例=无理由 exemption |
| SI-A6 | 角色受限 | `role: mechanism-base` 时 pages/binding 段必缺 | 反例=给 mechanism-base 加 pages→拒绝（BIZ-REQ-007） |
| SI-A7 | 流程闭环 | BIZ-WF-1 六相位齐且 awaiting-approval 必人审；首轮对账置 imported | `docs/workflows.md` BIZ-WF-1；`examples/workflows/biz-system-import.yaml` |

## 7. YAML 校验记录（2026-11-29）

本仓三件 manifest + 页面/concern/workflow 样例全量 `yaml.safe_load` 通过；曾发现 `examples/concerns/company-info.contract-slow.yaml` 的 `ref` 含 `data.entities[contract]` 未加引号导致 flow mapping 解析失败，已按 YAML 规范加引号修复（docs/concerns.md §2 schema 例同修）。校验即 SI-A1/SI-A2 的第一道机械判据。

## 可行性分析

| 风险 | 等级 | 说明 | 缓解 |
|---|---|---|---|
| schema 五段不够表达复杂系统 | ⚠️ 中 | 大系统有路由/依赖/数据面等更多语义 | v1 锁五段（最小可接入）；扩展走 apiVersion v2 提案，不即兴加段 |
| docs 可达校验需要读远端仓 | ⚠️ 低 | 私仓读权限/网络 | 校验器按 deploy-system 侧代理读取；失败=显式暂缓不冒充通过 |
| mechanism-base 受限投影漏权 | ⚠️ 中 | core_system 导入后误出管理动作 | schema 层禁 pages/binding 段+投影白名单（服务目录/状态只读） |
| 对账④态增量判据实现 | ⚠️ 低 | 文档面同步比对 | 复用 design-docs HEAD sha 对比（既有 git 词形，零新机制） |

**结论：可行。schema 是纯声明面，静态闸全可机械判定；导入流程落在既有审批+design-docs+对账机制上；最大不确定项（复杂系统表达）用 v1 锁段+版本演进兜住。**
