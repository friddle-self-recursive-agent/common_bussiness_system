---
name: company-info-pages
docType: WorkflowDesign
scope: company-info-system
---

# 公司信息：页面声明（Plugin Pages）

> 按 `specs/plugin-pages.md` 声明本系统自带页面；控制台只负责发现/审批/挂载，不代写页面逻辑（R-BIZ-10）。

## 页面清单

| id | kind | section | title | entry | selfControlled | dataRefs |
|---|---|---|---|---|---|---|
| `company-info-dashboard` | plugin | tools | 公司信息驾驶舱 | 独立域名入口（部署侧声明） | true | `system-catalog:read`, `entity-status:read` |
| `company-info-native` | native | welcome | 公司信息总览 | — | true | — |

## 安全边界

1. **无凭据透传**：驾驶舱拿不到控制台会话凭据；需要身份时走本系统的用户系统绑定（`bound` 模式，principal 映射）。
2. **受限投影**：v1 只读数据引用（上表 dataRefs 逐条审批），不做通用 API 代理。
3. **版本必审**：`version` 变更=重新走 BIZ-WF-3 挂载审批；结构性变更不放宽到 auto。
4. **下线留痕**：声明 retired 或审批撤销挂载 → 入口移除，声明行留档（审计不删）。

## 可行性

| 风险 | 说明 | 缓解 |
|---|---|---|
| 第三方页面注入面 | 自带页面窃取控制台凭据 | 独立域名 + 无凭据 + dataRefs 逐条审；iframe 沙箱列 impl 演进 |
| dataRefs 扩权 | 越要越宽变通用代理 | 引用词表白名单；扩表=审批 + 规范变更 |

**结论：可行。控制台渲染器尚未实现（declared-unwired），落地需先在 `core_system_workservice/web/src` 补 section 挂载组件；此事实已如实记录，不冒充已上线。**
