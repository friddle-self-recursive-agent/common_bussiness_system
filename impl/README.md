# 实现占位（impl）

> 2026-11-27 用户裁决：**core 是一个 go 运行程序，但剩下的系统不跟 go 一起打包——单独运行，deploy-system 管理，作为标准格式导入**。本目录承载本系统的运行形态声明与（未来的）实现。

## 运行形态

| 项 | 值 |
|---|---|
| 运行方式 | 独立运行（独立进程；不与 core-system 的 Go 二进制打包） |
| 部署管理 | deploy-system（标准格式：本仓 service.yaml 即部署声明雏形；部署面细节由 deploy-system 规范承接） |
| 机制依赖 | 复用 core-system 机制（Apply/Workflow/Permission/Event）——以独立 cored 实例或轻量接入运行，形态随实现轮裁决 |
| 持久化 | 主线持久化（lossyAllowed: false）；观测类运行数据可落独立 sqlite（可丢失隔离，event.md 规则 21③ 同口径） |
| connectops | 4 个声明 op 以独立 CLI binary 实现（cmd/lintctl/driftctl/statusctl/signctl；cli|http 决策=docs/ops-decision.md，全部 cli） |

## 实现轮待裁决（open items）

1. 独立 cored 实例 vs 轻量接入 core API 的取舍（业务量小则后者起步）；
2. manifest 静态校验器的落点（本仓自带 lint 脚本 vs 控制台导入面内置校验）；
3. plugin 页面沙箱（iframe 隔离）的实现轮次（v1 受限投影起步，见 specs/plugin-pages.md §3）；
4. codie-bi 真实导入的首窗范围（docs+pages 起步，binding 第二步）。

## 纪律

- 本目录不放业务逻辑实现以外的东西；实现代码若独立成仓，本 README 只留指针；
- 临时/验证产物一律 `tmp/`（R-ENG-8），永不入库。
