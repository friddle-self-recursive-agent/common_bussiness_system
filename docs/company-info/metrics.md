---
name: company-info-metrics
docType: Metrics
scope: company-info-system
---

# 公司信息：观测指标（Metrics）

> 无指标不上线（R-BIZ-5）。指标只读，阈值只在声明面注册；越限产事件，不直接改业务对象状态。

## 指标表

| ID | 标识 | 指标 | 计算 | 阈值 | 越限事件 | 处理 |
|---|---|---|---|---|---|---|
| M1 | `license-efficiency` | 证照有效率 | effective / 总数 | < 0.98 | `LicenseEfficiencyLow` warn | 通知证照管理员 |
| M2 | `license-expired-count` | 证照到期未续数 | 状态=expired 且未 renewed 的计数 | > 0 | `LicenseExpired` danger | 人审续期（G1 关联） |
| M3 | `seal-misuse-count` | 用印违规次数 | 无审批用印记录数 | > 0 | `SealMisuse` danger | 冻结印章 + 人审 |
| M4 | `bank-reconcile-diff-count` | 银行对账差异笔数 | F5 对账差异 | > 0 | `BankReconcileDiff` danger | 触发 L2 对账循环 |
| M5 | `contract-approval-slow-rate` | 合同审批超时率 | 超时审批数 / 总审批数 | > 0.05 | `ContractApprovalSlow` warn | 通知审批主体 |
| M6 | `disclosure-on-time-rate` | 披露准时率 | 按期披露数 / 应披露数 | < 0.99 | `DisclosureLate` danger | 触发 L5 + 人审 |
| M7 | `entity-drift-count` | 主体信息漂移数 | L1 对账差异 | > 0 | `EntityDrift` warn | 触发 L1 对账循环 |

> **标识=机读引用名**：Concern 的 `watch.metrics`、`condition` 阈值注册、`MetricThreshold` 事件引用一律用「标识」列（如 `contract-approval-slow-rate`），不复制指标定义（R-BIZ-15）；`examples/concerns/company-info.contract-slow.yaml` 即按 M5 标识引用。

## 观测纪律

1. **现状数字禁止手填**：全部从流水/现实态投影推导（R-BIZ-2）。
2. **观测只读**：指标面无写动作；越限只产事件 + 通知，不改对象状态。
3. **阈值注册**：阈值在本文件声明，变更走 BIZ-WF-6（文档维护流）；代码不硬编码阈值。
4. **可丢失隔离**：指标采样落独立 sqlite（内置侧口径，event.md 规则 21③），主线文档库强一致性域不含观测流水。

## 可行性

| 风险 | 说明 | 缓解 |
|---|---|---|
| 采样延迟误报 | 外部源同步滞后导致假越限 | 连续 N 拍（缺省 2）越限才产事件；窗口聚合去重 |
| 指标缺失 | 某些对象暂无指标 | 上线门槛：7 项全部注册才置 running，否则 degraded 投影 |
