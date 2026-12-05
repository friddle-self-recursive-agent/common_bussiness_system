---
name: company-info-workflows
docType: WorkflowDesign
scope: company-info-system
---

# 公司信息：业务工作流声明（BIZ-WF 映射）

> 本系统不定义新机制；每条 workflow 是 CBS `docs/workflows.md` 六条默认流的业务实例，运行承载=core-system Workflow 机制。
> 下表行首 `<a id="...">` 是 manifest.workflows[].doc 的锚点（如 `docs/company-info/workflows.md#ci-contract-sign`）；权威声明样例见 `examples/workflows/`（ci-reconcile/ci-contract-sign 已落位）。

| 本系统 workflow | 复用 BIZ-WF | 触发 | 相位（业务词形） | 闸 |
|---|---|---|---|---|
| <a id="ci-entity-change"></a>`ci-entity-change` | BIZ-WF-6 + BIZ-WF-1 | 主体变更提案 | proposed → reviewing → awaiting-approval → applied → synced | G1 |
| <a id="ci-seal-use"></a>`ci-seal-use` | 自定义（权限变更型） | 用印申请 | requested → awaiting-approval → executed → reconciled | G2 |
| <a id="ci-bank-change"></a>`ci-bank-change` | BIZ-WF-4 | 账户/权限变更 | requested → impact-review → awaiting-approval → applied → reconciled | G3 |
| <a id="ci-contract-sign"></a>`ci-contract-sign` | BIZ-WF-6 | 合同提交 | drafted → legal-review → finance-review → awaiting-approval → signed | G4 |
| <a id="ci-disclosure"></a>`ci-disclosure` | BIZ-WF-6 | 报表披露 | reviewed → awaiting-approval → published → reconciled | G5 |
| <a id="ci-org-role"></a>`ci-org-role` | BIZ-WF-2 | 组织/角色变更 | requested → least-privilege-review → awaiting-approval → applied | G6 |
| <a id="ci-reconcile"></a>`ci-reconcile` | BIZ-WF-5 | ReconcileTick / 定时 | checking → diff-detected → escalating → insync | 无（判定流） |

## 纪律

1. **业务词形**：相位用"提案/审阅/批准/签署/披露/对账"，机制词（cored/docsRoot/scope）不出现在业务面（R-BIZ-12）。
2. **人审闸不可自批**：审批主体不得批准自己发起的动作（permissions spec §4）。
3. **可自动化只吃判定**：`ci-reconcile` 全自动；其余流在 `awaiting-approval` 挂起等人批。
4. **对账收口**：每个写动作后必接 `reconciled/synced` 相位，跑完即忘=缺陷。

## 可行性

字段映射（业务相位 ↔ 引擎 transitions）随 manifest `workflows` 段落声明；引擎词形由 CBS 对账 BIZ-WF-5④ 把关，不即兴改。
