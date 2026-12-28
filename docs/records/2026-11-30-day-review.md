# 2026-11-30 提交回顾与收工交接

以北京时间的提交日期核对本地 Git。首轮收工复核覆盖从 `1ee77ee` 之后至 `4bd50b4` 的 10 个提交。随后保存收工文档，复核绑定实测代码与工作区逐字节一致，并单独提交绑定实现。

## 当日提交

| 提交 | 交付与证据 |
| --- | --- |
| `6125040` | 新增交互式架构与进度图，统一节点归属、上下游、任务和证据结构。治理检查器与回归用例覆盖失效来源及引用。 [架构与进度图](../architecture/architecture-map.html) · [同步约定](../governance/documentation.md#架构与进度图同步) |
| `b921c99` | 专用 arm64 VM 验证固定 Issue 列表模板的获准派发、改动模板与改动 `runs-on`。11 个负例经独立读者观察均为零新增 run / job。首次 CA 挂载失败保留，同一 SHA 补齐只读挂载后派发成功。 [准入实测](2026-11-30-m0-arm64-template-admission.md) |
| `3e06afe` | 按所有者决定实测 `environment` 单字段变体。模板写入、创建分支、手动派发均被拒绝，零新增 run / job。首版采纳固定模板的「需适配」路径，产品入口的明确拒绝仍归 M3 验收。 [单字段实测](2026-11-30-m0-arm64-environment-denial.md) · [首版范围](../architecture/github-compatibility.md#首版受控模板与环境审批边界) |
| `954069f` | 区分 OrbStack 协议组合、专用 UTM arm64 工作流组合与发行候选，静态核对五个 amd64 子 manifest / config。原样镜像工作流的 Docker daemon 边界仍待评审。 [首批支持组合](2026-11-30-m0-first-support-combination.md) |
| `a0a4608` | 补齐原生 Linux amd64 首次工具链实测的输入、预检、隔离、停止与清理流程。实际运行需要获准的独享目标。 [操作单](../../tests/contracts/gitea-upstream/compat/runner-runbook.md#原生-amd64-首条工作流) |
| `9f78402` | 完成 GitHub 托管 x64 候选的文档与测试仓只读评审。平台和仓库条件已记录，真实派发未执行。 [托管候选评审](2026-11-30-m0-exit-review.md#原生-amd64-执行位置评审) |
| `2fc2914` | 建立 Go HTTP 入口、环回默认监听和 `GET /api/v1/health` 存活契约，核对 OpenAPI 与运行入口。 [HTTP 基础](2026-11-30-m1-http-foundation.md) |
| `d931f40` | 接入自有 PostgreSQL、显式 `migrate apply / verify` 和只读 `GET /api/v1/ready`。隔离环境覆盖迁移重复执行、并发、回滚、校验和与只读 API 角色。 [迁移实测](2026-11-30-m1-postgres-migrations.md) |
| `286d2b2` | 接入 React / TypeScript 状态工作台，同源调用由 OpenAPI 生成的客户端。Chrome、Go 服务和隔离 PostgreSQL 跑通 BASE-02。 [工作台实测](2026-11-30-m1-web-foundation.md) |
| `4bd50b4` | 接入标准 OIDC 授权码、PKCE、回调校验、服务端会话与本地退出。使用合成发行方、Chrome 与隔离 PostgreSQL 验证。Radish 发行方与多发行方行为待验。 [会话实测](2026-11-30-m1-oidc-session.md) |
| `92be362` | 保存首轮 10 个提交的收工复核，同步架构图、验收与后续事项。 |
| `c1ad6b2` | 保存已实测的显式 Gitea 绑定，包括 Go、React、OpenAPI、迁移与定向回归。 [绑定实测](2026-11-30-m1-gitea-binding.md) |

## 代码、文档与证据复核

- 复算固定 Runner YAML 的 SHA-256，与两份 M0 实测 JSON 的记录一致。两批的正向 SHA 和成功终态均一致，11 项准入负例和 3 项审批字段负例均为零新增 run / job。清理回执显示本批 VM、容器、网络、卷、镜像和任务目录均已清理，回环端口可重新绑定。 [准入结果](2026-11-30-m0-arm64-template-admission-results.json) · [审批字段结果](2026-11-30-m0-arm64-environment-denial-results.json)
- 对照 Go 路由、迁移 CLI、OpenAPI 和 React 生成客户端，核对存活与数据库就绪、迁移与运行角色分工、同源代理及 OIDC 会话。根入口和正式专题已记录当前可运行范围。本地开发工具链与 M0 固定版工作流、发行候选各使用自己的证据。 [总体架构](../architecture/overview.md) · [本地入口](../../README.md) · [部署策略](../deployment/strategy.md)
- 对照绑定回调、确认事务、迁移与 React 页面，核对绑定只在原会话确认后保存、账号唯一性与短期凭据处置。真实 Gitea 授权和浏览器确认使用预置工作台会话夹具。任务、验收与架构图同步了绑定证据，架构图将资源授权设为接续焦点。 [绑定记录](2026-11-30-m1-gitea-binding.md) · [验收矩阵](../planning/acceptance.md) · [架构与进度图](../architecture/architecture-map.html)

## 收工与接续

收工复核使用本地 Git 对象和归档证据。仓库治理、74 项本地检查与 HTML 地图脚本语法通过，另核对仅叠加本批文档的快照，确认全部本地文件链接可解析。先前绑定批的 Go 测试、前端构建、真实隔离实测和资源清理保留在该批记录。

下次接独立 `resource_read`、凭据加密与本地停用。原生 amd64、GitHub 普通角色补证及最终支持冻结按 M0 出口继续。绑定实现与收工文档分别保存在本地提交，未推送。 [M1-02 接续事项](../status/current.md#m1-02-接续事项) · [M0 接续事项](../planning/m0-validation.md#接续事项)
