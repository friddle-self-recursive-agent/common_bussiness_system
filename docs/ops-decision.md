# ops-decision.md — 声明 op 的 cli|http 通道决策表

> 权威参考：core_system_workservice/connectors/opsconnector.go（五方法契约）与 opschannel.go（cli|http 双通道）。
> 本系统归属外部业务系统（R-BIZ-8 独立性红线 / architecture.md §6.1）：**不内嵌 cored、不进 core Go 二进制**——
> interface 通道（builtin 随 core 编译）对本系统禁用；所有声明 op 以独立 CLI binary（`cmd/*ctl`）实现，经 cli 通道被 core 调用。
> 信封与 opswire 一致：入站 `{op, scheme, payload}`，出站 `{ok, result, error, decision}`；exit 0 但 ok=false=显式失败（不静默、不假数据）。
> 调用词形：`<binary> <method> --payload-file -`，method ∈ get|plan|apply|verify|undo。

## 1. 声明 op 清单（权威=examples/workflows/*.yaml 的 `unit: connectops` 条目）

全仓 workflow 声明中 connectops 型 op 共 4 个（agent/gate/service 型 op 不在本表——非工具调用域）：

| op | 声明出处 | 现实态 | CLI binary | 五方法 |
|---|---|---|---|---|
| `lint-manifest` | biz-system-import.yaml（BIZ-WF-1 validating 相） | ✅ 已实现（internal/lint 六判据） | `cmd/lintctl` | get/plan/apply/verify/undo（undo=none） |
| `emit-drift` | biz-reconcile.yaml（BIZ-WF-5② reporting 相） | ✅ 已实现（HTTP sink 上报） | `cmd/driftctl` | get/plan/apply/verify/undo（undo=none） |
| `status-writeback` | ci-reconcile.yaml（BIZ-WF-5① reporting 相） | ✅ 已实现（系统目录 API） | `cmd/statusctl` | get/plan/apply/verify/undo（undo=by-step） |
| `ci-contract-sign` | ci-contract-sign.yaml（BIZ-WF-6 signing 相） | ✅ 已实现（外部合同系统 API） | `cmd/signctl` | get/plan/apply/verify/undo（undo=by-step，强制 approvalRef） |

## 2. cli|http 决策表

**判据（取自 opschannel.go 通道语义）**：cli=一次性进程调用、本机信任、无长连接；http=常驻服务、流式/高频调用、需 HMAC 签名的 pod 部署形态。**默认 cli，只有常驻/流式需求才 http。**

| op | 决策 | 理由 | http 例外条件 |
|---|---|---|---|
| `lint-manifest` | **cli** | 一次性静态闸：单文件读判、毫秒级返回、无状态；进程级隔离最安全 | 无（导入频率低，永不构成常驻需求） |
| `emit-drift` | **cli** | 事件发送是离散动作（对账拍触发一次 POST）；无订阅/无回推流 | 若未来改事件流（websocket 长连批量上报）再评估 http |
| `status-writeback` | **cli** | 对账拍触发一次读-比-写；状态在系统目录 API 侧常驻，本工具无状态 | 无（写回频率=对账频率，离散） |
| `ci-contract-sign` | **cli** | 签署是低频高危离散动作（人审通过后一次调用）；常驻反而扩大攻击面 | 无 |

**结论：4 个 op 全部 cli 通道，无 http 例外**——本系统 ops 均为离散低频动作，无常驻/流式需求；且独立运行形态（deploy-system 管理）下 CLI binary 生命周期最简单、与本系统"不内嵌 cored"红线天然一致。

## 3. 实现与环境引用

| binary | 环境（引用式取值，声明面/日志不落明文） | 未配置时行为 |
|---|---|---|
| `lintctl` | `CBS_SCHEME_REGISTRY`（core/scheme.yaml 路径）、`CBS_REPO_ROOT` | 显式 ok=false（docType 判据无法真实执行，拒绝假判） |
| `driftctl` | `CBS_DRIFT_SINK_URL`、`CBS_DRIFT_SINK_TOKEN`（env:NAME） | 显式 ok=false（拒绝假装已上报，不落假事件） |
| `statusctl` | `CBS_CORE_API_BASE`、`CBS_CORE_TOKEN` | 显式 ok=false（拒绝读写假现实态） |
| `signctl` | `CBS_CONTRACT_API_BASE`、`CBS_CONTRACT_TOKEN` | 显式 ok=false（拒绝伪造签署）；缺 `approvalRef` 即拒绝（R-BIZ-3） |

## 4. 验证记录（真实环境，2026-12-05）

- 工具链：go1.27.4；`go build ./...`、`go vet ./...` 全绿。
- **lintctl 真实验证**：`CBS_SCHEME_REGISTRY=core_system/core/scheme.yaml` 下对 3 份真实 manifest 执行——
  - `service.yaml`（自举）与 `examples/company-info.manifest.yaml`：首轮 apply 检出 17 份 doc 无 frontmatter（真实缺口），补齐 frontmatter 后复跑 **allow**（六判据全过，docType 均在真实注册表内）；
  - `examples/codie-bi.manifest.yaml`：**reject**——其清单指向 codie-bi 仓的 README.md/docs/datamodel.md，本机无该检出（datamodel.md 不可达、无 frontmatter）。**如实保留 reject**：codie-bi 真实仓未在本机检出，不伪造通过。
- **传输路径真实验证**：driftctl/statusctl/signctl 对真实本地 HTTP 端点（127.0.0.1 临时 sink）全五方法往返通过（emit→accepted、plan→apply→verify→undo、plan 缺 approvalRef=reject→sign→verify→by-step undo）。
- **显式失败路径真实验证**：本机无任何 `CBS_*` 生产端点，三 op 未配置时全部显式 ok=false 报错（未返回任何假数据）。生产端点连通性**未验证**（端点未提供，显式记录，不冒充已对接）。
