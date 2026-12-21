---
maintenance: living
---

# 当前状态

**[M1-04 事件与对账](#m1-04-接续事项)已修复末次失败时丢失重查请求的问题，待在隔离库核对恢复过程。** M2-01 与 [M2-02](#m2-02-接续事项) 已按各自交付范围完成。个人私库 Issue 路径已取得同版自动化与代理模拟键鼠证据。[M3-01 开工条件](#m3-01-entry)未齐，M0 出口与 M1 晋级分别评审。

- **功能基线**　[PR #3](https://github.com/laugh0608/RadishForge/pull/3) 回流后，`fd19239` 修复 Issue 失权后详情残留，`5174974` 修复预设误提交，Web 构建 `index-BA23Zy9I.js`。`0069439` 修复对账队列，`9b1dafa` 补充事件回归测试。上述变更均不在该 PR 的托管检查范围内。[键鼠复核](../records/2026-12-21-m2-issue-keyboard.md) · [事件复核](../records/2026-12-21-m1-event-review.md) · [架构与进度图](../architecture/architecture-map.html)
- **M1 已验范围**　工程基础、工作台登录与绑定、资源只读授权和解绑、个人项目仓库浏览及单分支事件对账已有分项证据。[缓存和后台失权](#m1-02-接续事项)仍待验收。[只读 PR 摘要](../architecture/workbench-and-issues.md#pr-summary)归 M1-03，原生链接已验，摘要单独排期。[M1 阶段复核](../records/2026-12-07-m1-stage-review.md) · [12 月 7 日回顾](../records/2026-12-07-day-review.md)
- **规划阅读链**　[整体范围](../product-plan.md) / [阶段路线图](../planning/roadmap.md) → [大专题与子专题](../planning/topics.md) → [任务状态](../planning/tasks.md) / [验收标准](../planning/acceptance.md)。

## 下一步

1. **补验 M1-04 恢复期间的队列状态。** 获准使用隔离 PostgreSQL 后，按[接续事项](#m1-04-接续事项)核对新增断言及实际跳过项，再评审单分支 EVENT-01。
2. **按独立条件补 GitHub 普通角色并评审 M0 出口**：独立身份及目标仓库获准后核对普通角色读写与撤权，按开发采用的 arm64 组合及[验收矩阵](../planning/acceptance.md#m0-exit)评审 M0。[角色条件](../records/2026-11-17-m0-rest-evidence-review.md)
3. **发布准备期集中做 Linux / Windows 宿主兼容**：功能完善、准备正式发布并转入长期维护时，再接续 amd64 `setup-node` 有界日志取证与跨平台复测。[下批建议](../planning/m0-validation.md#下批建议) · [托管 x64 实测](../records/2026-12-07-m0-x64-log-readback-run.md)

本地联调前须核对 Docker 环境、可用空间、数据归属与清理范围；结束或中止仅清理本轮测试数据、临时卷和实例，保留共享资源与宿主原件。

### M1-04 接续事项

[12 月 7 日实测](../records/2026-12-07-m1-gitea-event-reconciliation.md)覆盖漏投补查和失权停止。[12 月 21 日复核](../records/2026-12-21-m1-event-review.md)确认数据库提交前不应答、重复投递不增排、乱序通知以当前分支为准、处理中断后按租约接管。第四次尝试期间收到新通知，随后读取失败或租约耗尽，这两种情况已在隔离库验证，未与真实 Gitea 联合复测。

上次隔离环境已清理。下次仅需已迁移的 `rf_events_test`，按[验证入口](../development/validation.md)运行事件测试。确认两组 PostgreSQL 用例均实际执行，核对 `9b1dafa` 新增断言。重查期间应能同时看到旧任务的失败记录与新任务的租约，重查成功后旧任务的完成时间保持不变。工作流消费者和权限仍按各自阶段核验。

### M2-02 接续事项

**个人私库范围已完成。** [ISSUE-01 同版连续路径](../records/2026-12-21-m2-issue-continuity.md)覆盖普通协作者在同一 Issue 上的读写、分类、筛选、排除真实 PR 及失败恢复，所有者逐次核对 12 次写入。[UI-01 键鼠复核](../records/2026-12-21-m2-issue-keyboard.md)按本次指定方式由代理逐步模拟用户操作。修正选择框 Enter 误创建后，已复验桌面、窄屏、焦点、草稿、撤权、并发、预设差异和未知结果。未进行自然人试用。

回归时保持同一候选、普通协作者、同一个人私库与同一条 Issue，按[验证分层](../development/validation.md)记录实际写入次数。遇到越权、非预期提交、筛选扩大或结果无法解释，保留证据并停止判定通过。组织继承标签、自定义单元权限与分类目录管理仍未覆盖。此前隔离资源已清理。

### M2-01 接续事项

M2-01 已在 `163d2a5` 完成。OpenAPI 按职责拆分，客户端仍从[同一入口](../../api/openapi.json)生成；关闭与重开复用独立写授权与编辑锁，重复操作跳过写入，结果未知仅回查。[状态契约](../architecture/workbench-and-issues.md#关闭与重开-issue) · [状态实测](../records/2026-12-15-m2-issue-state.md)

<a id="m3-01-entry"></a>

### M3-01 开工条件

**M3-01 暂不启动。** 等目标工作流接口、普通用户 Actions 权限与本路径缓存/后台作业失权处理可核验，并取得[隔离 Runner 准入](../planning/m0-s01-baseline.md#runner-resumption)后复评。先从固定提交或 Tag 找到对应 run、attempt、job，区分失败、取消、失联与结果未知；M3-02 再按同一来源核对镜像 Digest 与独立读回。[12 月 21 日复评](../records/2026-12-21-m2-issue-continuity.md#第三批-评审与交接) · [任务依赖](../planning/tasks.md) · [阶段路线图](../planning/roadmap.md)

### M1-02 接续事项

1. 2026-12-07 所有者确认保留标准 OIDC 会话合同，Radish 发行方联测后置；已实测两套合成发行方与同主体同邮箱身份隔离。[M1 阶段复核](../records/2026-12-07-m1-stage-review.md)
2. 显式账号解绑已验，覆盖本地授权清除、私有读取拒绝及解绑后重新授权；完整 IAM-02 缓存与后台作业失权随相应能力继续验证，G06 公开单用户撤销接口缺口保留。[解绑验证](../records/2026-12-07-m1-gitea-unbind.md) · [撤销时序](../records/2026-11-17-m0-oauth-revocation-timing-review.md)

## 当前事实与治理基线

- **产品方向（[ADR 0001](../adr/0001-foundation.md)）**：独立 Gitea + Go 模块化单体 + TypeScript / React；首版纳入 OIDC、Issue、Actions / API 兼容子集、镜像与 Release、Compose CD，不修改 Gitea 核心。自有 Go / React / PostgreSQL 入口见 [BASE-02 记录](../records/2026-11-30-m1-web-foundation.md)。
- **M0 状态**：保持进行中。arm64 协议与单镜像到 Release 组合已有证据，27 条上游差异基线继续适用；正式发行支持组合、GitHub 普通角色与阶段交接待评审（详情见[2026-11 M0 归档](../records/2026-11-m0-summary.md)与[接续事项](../planning/m0-validation.md#接续事项)）。
- **仓库与远端治理（[ADR 0002](../adr/0002-repository-governance.md)）**：`origin` 为 `https://github.com/laugh0608/RadishForge.git`（public），默认分支 `master`，日常开发 `dev`。按上次读回，远端 Ruleset `26129324` 已启用 strict `Candidate Quality`（Actions App `15368`）、零额外审批、无 bypass、允许 merge / rebase、禁用 squash；本地两份 Ruleset JSON 保持 disabled 模板。G0-01 / G0-03 已完成，G0-02 安全报告渠道与独立账号拒绝行为待验。[CI 取证](../records/2026-11-24-candidate-quality.md)
- **许可与后置范围**：原创内容许可见[项目许可证](../../LICENSE)，上游与发行产物见[许可专题](../governance/upstream-and-licensing.md#许可)。五组件发布、生产 CD、完整安装/升级/恢复、更广平台/IdP 与未入选兼容能力按原阶段后置；关键权限及首版保留/撤销保证不得直接后置。

## 当前授权与停止线

- 按[协作与授权](../governance/collaboration.md)核对本次任务；完成、撤销或范围变化后停止沿用旧授权。
- [历次执行记录](../records/2026-12-13-authorization-history.md)仅供追溯，不授予依赖安装、Docker / VM 启动、账号凭据使用、远端写入或资源清理权限；下一步验证计划不授予执行权限。

## 当前验证入口

```bash
python3 scripts/check-repo.py
python3 -B -m unittest discover -s scripts/tests -v
```

以上验证本地治理、M0 离线契约及 OpenAPI 本地引用与操作名，无需启动服务。[PR Checks](../../.github/workflows/pr-checks.yml) 另运行 `go test -mod=readonly ./...` 与 `apps/web` 的 `npm run build`（安装依赖前须核对授权与锁文件，见[验证分层](../development/validation.md)与[候选检查记录](../records/2026-12-13-candidate-checks.md)）。[PR #3 托管检查](https://github.com/laugh0608/RadishForge/actions/runs/49522850949)四项及汇总均已通过。上游协议通过 [M0 契约入口](../../tests/contracts/m0/README.md) 在获准隔离环境中另行取证。

[任务状态](../planning/tasks.md) · [按主题追溯证据](../records/README.md) · [12 月 21 日文档与离线检查复核](../records/2026-12-21-documentation-review.md)
