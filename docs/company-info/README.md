---
name: company-info-readme
docType: Requirements
scope: company-info-system
---

# 公司信息业务系统（company-info-system）

> 用 common_bussiness_system 的五域框架构建的第一个完整业务流设计。状态=设计初稿（2026-11-29，待评审）；权威=本目录 + `examples/company-info.manifest.yaml`。编号稳定（CI-x），新增只追加不改名。

## 1. 定义与边界

company-info-system 是**被 common_bussiness_system 导入管理的业务系统**（`origin.role: business`），承载公司主体与经营要素的**声明、审批、观测与对账**。

**是**：公司信息类业务对象的状态机、信息流、闸门、指标、对账循环的完整声明；可被业务控制台导入投影；自带"公司信息驾驶舱"页面（plugin page）。

**不是**：不是公司流水账本（逐笔发生额归公司自有业务代码与自有账本库，R-BIZ-2）；不是机制层（Apply/Workflow/Permission/Event 全复用 core-system）；不替代工商/税务/银行等外部权威源——只做声明与投影，现实态由外部权威源回写。

## 2. 五域总览

| 域 | 本文 | 核心产物 |
|---|---|---|
| 对象 | [state-model.md](state-model.md) | 7 个业务对象的闭合状态集 + 迁移表 + 主体纪律 |
| 流 | [data-design.md](data-design.md) | 8 条信息流（source→sink + 幂等 + 留痕） |
| 控制 | [data-design.md#控制闸门](data-design.md#3-控制闸门) | 6 个闸门（高危动作人审，自动化只判定不定夺） |
| 观测 | [metrics.md](metrics.md) | 7 项指标 + 阈值 + 告警词形 |
| 循环 | [reconcile.md](reconcile.md) | 5 条对账循环 + DriftReport 升级三路 |

## 3. 与 CBS 规则的对应

| CBS 规则 | 本系统的落点 |
|---|---|
| R-BIZ-1 状态闭合集 | 每个对象一张 StateModel，未注册状态词不入 Status |
| R-BIZ-2 账实分离 | 流水/发生额不进控制面；`dataRefs` 只读投影 |
| R-BIZ-3 钱动必审 | G3 银行账户、G4 合同超阈值默认人审 |
| R-BIZ-4 流必须声明 | 8 条流逐条声明 source→sink + 幂等 + 留痕 |
| R-BIZ-5 无指标不上线 | 7 项指标注册完成才算可投产 |
| R-BIZ-6 事务可回退 | 每个对外动作声明幂等性 + undo 等级 |
| R-BIZ-7 循环对账 | 5 条对账循环，差异抛事件 + DriftReport |
| R-BIZ-10 页面自控 | 驾驶舱独立域名入口，无凭据透传 |

## 4. 可行性分析

| 风险 | 等级 | 说明 | 缓解 |
|---|---|---|---|
| 外部权威源不可达 | ⚠️ 中 | 工商/银行接口不可用时现实态陈旧 | degraded 投影 + 缓存快照 + 显式降级词形，不静默放行 |
| 状态词爆炸 | ⚠️ 低 | 7 对象状态集过大 | 闭合集扩充需走 BIZ-WF-6，不即兴加词 |
| 对账误报 | ⚠️ 中 | 外部源延迟导致差异假阳性 | 对账窗口 + 幂等键 + 阈值分级，连续 N 拍差异才升级 |
| 驾驶舱注入面 | ⚠️ 高 | plugin 页面触碰控制台凭据 | 无凭据透传 + 独立域名 + dataRefs 逐条审批（plugin-pages spec） |

**结论：可行。全部落在既有五域框架与 CBS 六条 BIZ-WF 上，零新机制；主要风险在外部源可用性与页面权限域，按上表压住。**
