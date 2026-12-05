---
name: company-info-state-model
docType: StateModel
scope: company-info-system
---

# 公司信息：对象与状态模型（StateModel）

> 7 个业务对象，每个=闭合状态集 + 显式迁移表 + 主体纪律。状态词稳定（CI-S-x），现实态只由权威源回写（R-BIZ-1）。

## CI-S-1 企业主体 LegalEntity

| 项 | 值 |
|---|---|
| 标识 | 统一社会信用代码（唯一、幂等键） |
| 账面字段 | 名称/类型/法定代表人/注册资本/经营范围（声明侧，可提案变更） |
| 现实态字段 | 登记状态/核准日期/年报状态（工商权威源回写，禁手填） |

```
draft → submitted → verified → active → suspended → cancelled
submitted → rejected
任意非终态 → cancelled（留痕）
```

主体纪律：经办人提交 / 法务与负责人核验 / 登记机关回写现实态 / 有权限者撤销（G1 人审）。

## CI-S-2 组织架构 OrgUnit

```
draft → submitted → approved → active → frozen → archived
submitted → rejected
```

字段：部门/岗位/汇报关系/角色绑定。现实态由 HR 系统回写；变更触发角色重算（G6 人审）。

## CI-S-3 证照资质 License

```
draft → submitted → verified → effective → expiring → renewed → archived
expiring → expired（超期未续）
任意态 → revoked（吊销，留痕）
```

字段：证照类型/编号/发证机关/有效期起止/年检状态。有效期计算是**判定**（自动），续期动作是**定夺**（人审）。

## CI-S-4 印章 Seal

```
applied → approved → active → suspended → destroyed
```

字段：印章类型（公章/合同章/财务章）/保管人/用印记录。用印必审（G2），每次用印成对留痕（申请+审批+归还）。

## CI-S-5 银行账户 BankAccount

```
applied → approved → active → frozen → closed
```

字段：开户行/账号（脱敏）/用途/网银权限/预留印鉴。开户与权限变更高危人审（G3）；流水归自有账本，不进控制面。

## CI-S-6 合同 Contract

```
draft → submitted → approved → executing → completed
submitted → rejected
executing → suspended → resumed（变更/争议）
任意非终态 → cancelled（留痕）
```

字段：相对方/标的/金额/期限/付款节点/审批记录。超阈值金额人审（G4）；履约进度由业务系统回写。

## CI-S-7 报表与披露 Report

```
draft → collected → reviewed → approved → published → archived
reviewed → returned（退回补正）
```

字段：报表类型（月/季/年）/编制期间/披露渠道/披露时间。发布必审（G5）；已发布版本只读留档。

## 公共纪律

1. 未注册状态词不得写入 Status；每个对象只允许**收紧**主体纪律，不放宽。
2. 状态迁移成对产生审计行（谁、何时、因由、证据引用），机制复用 core-system Apply。
3. 终态（cancelled/expired/archived/destroyed/closed/completed）不可回退，重开=新建对象 + 关联旧对象。
