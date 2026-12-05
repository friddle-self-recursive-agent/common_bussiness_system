---
name: spec-plugin-pages
docType: Rule
scope: common-bussiness-system
---

# 自定义页面规范（Plugin Pages Spec）

> 被导入系统像插件一样**自带页面、自己控制**——业务控制台只负责发现、审批与挂载，不代写页面逻辑。场景样例：未来做一个 sre_system，这里能发现它有自定义界面并导入。状态=设计初稿（2026-11-27，待评审）。

## 1. 生命周期（发现→审批→挂载→对账）

```
被导入系统在 manifest.pages 声明页面（或运行期经 PageMountRequested 事件上报新页面）
→ 控制台发现区出现新页面声明（discovering）
→ 人审（BIZ-WF-3：首次挂载与每次版本变更都审）
→ 挂载（mounted）：控制台业务视角区呈现入口
→ 对账（BIZ-WF-5③）：声明页面 ↔ 控制台呈现一致；下线/变更不同步=drifting
```

## 2. 页面两类（kind）

| kind | 形态 | 权限域 | 适用 |
|---|---|---|---|
| `native` | 控制台原生区渲染（welcome/workflows 等既有 section 的声明式投影：标题+条目+深链） | 控制台自身 | 本系统 service.yaml 的 biz-welcome/biz-workflows |
| `plugin` | 被导入系统自带的独立页面（URL/入口声明），控制台只给挂载点 | **页面自控域**（与控制台主体权限域分离） | sre_system 的自定义 SRE 界面 |

## 3. 页面自控域（R-BIZ-10 的机制化）

1. **无凭据透传**：plugin 页面拿不到控制台会话凭据；页面需要身份时走被导入系统自己的用户系统绑定（specs/user-system-binding.md）；
2. **受限投影起步**：v1 页面消费控制台数据只经显式声明的只读数据引用（manifest.pages[].dataRefs，逐条审批），不做通用 API 代理；
3. **沙箱演进**：完整 iframe/沙箱隔离列入 impl 演进（v1 词形=受限投影+独立域名入口）；
4. **自控边界**：页面内容、版本、下线由被导入系统自己控制（selfControlled: true）；控制台只控制"挂不挂、给不给数据引用"。

## 4. 声明词形（manifest.pages[].plugin 附加字段）

```yaml
pages:
  - id: sre-dashboard
    kind: plugin
    section: tools            # 挂载区（控制台预置区词表；未知 section=拒绝）
    title: SRE 运行面板
    entry: https://sre.example/panel    # 独立入口（独立域名；非控制台路径注入）
    selfControlled: true
    dataRefs:                 # 只读数据引用（逐条审批；缺省空）
      - { ref: system-catalog, access: read }
    version: 1.2.0            # 版本变更=重新人审
```

## 5. 拒绝与下线

- 静态闸拒绝：未知 section、缺 entry/selfControlled、dataRefs 未逐条声明；
- 审批拒绝：页面不出现在发现区以外任何位置（发现区保留声明行=诚实可见）；
- 下线：被导入系统声明 `retired` 或审批撤销挂载 → 控制台入口移除，声明行留档（审计不删）。

## 验收条款（验收锚=examples/ + BIZ-WF-3）

> 每条判据可机械判定；正例=`examples/sre-system.pages.yaml` + `service.yaml` 页面段。验收=声明面自检，挂载运行见 BIZ-WF-3。

| # | 验收项 | 判据（可机械判定） | 锚点 |
|---|---|---|---|
| PP-A1 | 两类 kind | `kind ∈ {native,plugin}`；plugin 必带 `entry`+`selfControlled`；native=标题+条目+深链 | 正例=`service.yaml` biz-welcome/biz-workflows（native）；`sre-system.pages.yaml` sre-dashboard（plugin） |
| PP-A2 | section 词表 | `section` ∈ 控制台预置区词表（tools/welcome/workflows）；未知=静态闸拒绝 | sre-dashboard `section: tools` |
| PP-A3 | 权限域独立 | plugin `entry` 为独立域名（非控制台路径注入）；无凭据透传；`dataRefs` 逐条 `access: read` | sre-dashboard `entry: https://sre.example/panel`；`dataRefs: [{ref: system-catalog, access: read}]` |
| PP-A4 | 挂载审批 | 首次挂载/version 变更均走 BIZ-WF-3 `awaiting-approval`；未审批页面不出现在发现区外 | `docs/workflows.md` BIZ-WF-3；sre 示例 `version: 1.2.0` |
| PP-A5 | 诚实降级 | 渲染器未实现时声明面标 declared-unwired，不冒充上线 | `impl/business-console.md` how 表 + 演进项 1 |
| PP-A6 | 对账与下线 | BIZ-WF-5③ 挂载态对账；retired/撤销挂载→入口移除+声明行留档（审计不删） | `docs/workflows.md` BIZ-WF-5；本文件 §5 |

## 可行性分析

| 风险 | 等级 | 说明 | 缓解 |
|---|---|---|---|
| 第三方页面成注入面 | ⚠️ 高 | 恶意/被攻陷页面窃取控制台会话 | 无凭据透传+独立域名入口+dataRefs 逐条审；沙箱后置但 v1 已隔离凭据 |
| dataRefs 变成通用代理 | ⚠️ 中 | 引用面越要越宽 | 引用词表白名单（system-catalog 等预置投影）；扩表=审批+规范变更 |
| section 词表膨胀 | ⚠️ 低 | 页面挂载区失控 | 预置区词表固定；新增区=控制台版本事件 |
| 版本审批摩擦 | ⚠️ 低 | 页面迭代快、每次审烦 | 小版本可声明 auto 档（豁免台账）；结构性变更必审 |

**结论：可行。v1 用"发现+审批+受限投影+无凭据透传"四件套把插件式页面做实；最高风险（注入面）凭独立域名+无凭据原则压住，完整沙箱作为 impl 演进项而非 v1 阻塞。**
