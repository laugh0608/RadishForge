# 当前状态

2026-12-15，[PR #3](https://github.com/laugh0608/RadishForge/pull/3) 以 `848964d` 合入 master 并快进回流 dev。随后五笔本地功能提交截至 `3196b89`，涵盖 OpenAPI 整理、Issue 关闭与重开、三类分配、组合筛选和创建预设（尚未进入托管 CI）。[当日提交与代码复核](../records/2026-12-15-day-review.md) · [架构与进度图](../architecture/architecture-map.html)

**下一项是 [M2-02 同版连续验收](#m2-02-接续事项)。** M2-01 已通过，M2-02 功能已分项验证，尚未在同一候选版本贯通 ISSUE-01 与 UI-01；[M3-01 开工条件](#m2-01-接续事项)仍未齐，M0 出口与 M1 晋级分别评审。

- **近期前序基线**：12 月 11 日完成 Issue 只读、独立写授权与创建编辑、评论与回查（`324f9f4`、`2d63ad7`、`fabac1e`，[回顾](../records/2026-12-11-day-review.md)）；12 月 7 日完成 M1-02/03/04、M1 阶段复核、显式解绑与托管 x64 日志取证（[当日回顾](../records/2026-12-07-day-review.md) · [M1 复核](../records/2026-12-07-m1-stage-review.md)）；2026-11 阶段 M0 日志与 27 条上游差异实验明细已归档至[2026-11 M0 历史实验与进展归档](../records/2026-11-m0-summary.md)。
- **规划阅读链**：[整体范围](../product-plan.md) / [阶段路线图](../planning/roadmap.md) → [大专题与子专题](../planning/topics.md) → [任务状态](../planning/tasks.md) / [验收标准](../planning/acceptance.md)（规则统一见[记录](../records/2026-11-01-planning-rules-alignment.md)）。

## 下一步

1. **在本机 Mac 推进 M2-02 同版连续验收**：按下方顺序在同一候选版本连续验收普通用户的 Issue 主路径和页面交互。
2. **按独立条件补 GitHub 普通角色并评审 M0 出口**：独立身份及目标仓库获准后核对普通角色读写与撤权，按开发采用的 arm64 组合及[验收矩阵](../planning/acceptance.md#m0-exit)评审 M0。[角色条件](../records/2026-11-17-m0-rest-evidence-review.md)
3. **发布准备期集中做 Linux / Windows 宿主兼容**：功能完善、准备正式发布并转入长期维护时，再接续 amd64 `setup-node` 有界日志取证与跨平台复测。[下批建议](../planning/m0-validation.md#下批建议) · [托管 x64 实测](../records/2026-12-07-m0-x64-log-readback-run.md)

本地联调前须核对 Docker 环境、可用空间、数据归属与清理范围；结束或中止仅清理本轮测试数据、临时卷和实例，保留共享资源与宿主原件。

### M2-02 接续事项

**下次先固定候选版本。** 当前功能基线为 `3196b89`。开始前记录实际 dev 提交、迁移账本、Web 构建和上游版本（若其后仅有文档变更，注明与功能基线的关系），核对隔离环境和本批授权（上次资源已清理），再按[验收矩阵](../planning/acceptance.md)依次核对：

1. **贯通普通用户操作。** 使用同一个人仓库、普通协作者和同一条 Issue，核对项目归属、独立读写授权与稳定 ID。带预设创建，复核三类关联，再组合筛选、跨页排除真实 PR、返回详情、编辑、评论、关闭与重开；增删标签和负责人，更换及清空里程碑；用另一有权账号从 Gitea 独立回读对象与实际写入次数。
2. **核对失败与恢复。** 用读者核对允许的纯文本创建与分配拒绝；覆盖候选失效、失权、并发修改、仅部分预设生效、断网和超时。已知编号只回查同一对象，无编号先人工核对；若越权、意外重发、筛选扩大或结果无法解释，保留证据并停止判定通过。
3. **核对页面交互。** 在 PC 和窄屏检查键盘与焦点、加载、长内容、空态、失权后旧数据隐藏、失败后草稿保留和标记文本安全显示；自动化与人工交互分别记录并注明未覆盖面。
4. **分别评审。** 将同版结果逐项对照 ISSUE-01 和 UI-01，判断 M2-02 是否可完成；另按[构建接续条件](#m2-01-接续事项)复评 M3-01，不能用 Issue 写授权替代 Actions 权限。

已验证分项可作复测依据：[标签](../records/2026-12-15-m2-issue-labels.md)、[负责人](../records/2026-12-15-m2-issue-assignees.md)（`3e6aa23`）、[里程碑](../records/2026-12-15-m2-issue-milestones.md)（`511a1c0`）、[筛选](../records/2026-12-15-m2-issue-filters.md)（`c2c2d0f`）、[创建预设](../records/2026-12-15-m2-issue-presets.md)（`3196b89`）。组织继承标签、自定义单元权限与分类目录管理未在本批验收。

### M2-01 接续事项

M2-01 已在 `163d2a5` 完成。OpenAPI 按职责拆分，客户端仍从[同一入口](../../api/openapi.json)生成；关闭与重开复用独立写授权与编辑锁，重复操作跳过写入，结果未知仅回查。[状态契约](../architecture/workbench-and-issues.md#关闭与重开-issue) · [状态实测](../records/2026-12-15-m2-issue-state.md)

**M3-01 暂不启动。** 等目标工作流接口、普通用户 Actions 权限与本路径缓存/后台作业失权处理可核验，并取得[隔离 Runner 准入](../planning/m0-s01-baseline.md#runner-resumption)后复评。先从固定提交或 Tag 找到对应 run、attempt、job，区分失败、取消、失联与结果未知；M3-02 再按同一来源核对镜像 Digest 与独立读回。[开工评估](../records/2026-12-15-m2-issue-state.md#m3-01-开工评估) · [任务依赖](../planning/tasks.md) · [阶段路线图](../planning/roadmap.md)

### M1-02 接续事项

1. 2026-12-07 所有者确认保留标准 OIDC 会话合同，Radish 发行方联测后置；已实测两套合成发行方与同主体同邮箱身份隔离。[M1 阶段复核](../records/2026-12-07-m1-stage-review.md)
2. 显式账号解绑已验，覆盖本地授权清除、私有读取拒绝及解绑后重新授权；完整 IAM-02 缓存与后台作业失权随相应能力继续验证，G06 公开单用户撤销接口缺口保留。[解绑验证](../records/2026-12-07-m1-gitea-unbind.md) · [撤销时序](../records/2026-11-17-m0-oauth-revocation-timing-review.md)

## 当前事实与治理基线

- **产品方向（[ADR 0001](../adr/0001-foundation.md)）**：独立 Gitea + Go 模块化单体 + TypeScript / React；首版纳入 OIDC、Issue、Actions / API 兼容子集、镜像与 Release、Compose CD，不修改 Gitea 核心。自有 Go / React / PostgreSQL 入口见 [BASE-02 记录](../records/2026-11-30-m1-web-foundation.md)。
- **M0 状态**：保持进行中。arm64 协议与单镜像到 Release 组合已有证据，27 条上游差异基线继续适用；正式发行支持组合、GitHub 普通角色与阶段交接待评审（详情见[2026-11 M0 归档](../records/2026-11-m0-summary.md)与[接续事项](../planning/m0-validation.md#接续事项)）。
- **仓库与远端治理（[ADR 0002](../adr/0002-repository-governance.md)）**：`origin` 为 `https://github.com/laugh0608/RadishForge.git`（public），默认分支 `master`，日常开发 `dev`。远端 Ruleset `26129324` 已启用 strict `Candidate Quality`（Actions App `15368`）、零额外审批、无 bypass、允许 merge / rebase、禁用 squash；本地两份 Ruleset JSON 保持 disabled 模板。G0-01 / G0-03 已完成，G0-02 安全报告渠道与独立账号拒绝行为待验。[CI 取证](../records/2026-11-24-candidate-quality.md)
- **许可与后置范围**：原创内容许可见[项目许可证](../../LICENSE)，上游与发行产物见[许可专题](../governance/upstream-and-licensing.md#许可)。五组件发布、生产 CD、完整安装/升级/恢复、更广平台/IdP 与未入选兼容能力按原阶段后置；关键权限及首版保留/撤销保证不得直接后置。

## 当前授权与停止线

- 按[协作与授权](../governance/collaboration.md)核对本次任务；完成、撤销或范围变化后停止沿用旧授权。
- [历次执行记录](../records/2026-12-13-authorization-history.md)仅供追溯，不授予依赖安装、Docker / VM 启动、账号凭据使用、远端写入或资源清理权限；下一步验证计划不授予执行权限。

## 当前验证入口

```bash
python3 scripts/check-repo.py
python3 -B -m unittest discover -s scripts/tests -v
```

以上验证本地治理及 M0 离线契约测试，无需启动服务。[PR Checks](../../.github/workflows/pr-checks.yml) 另运行 `go test -mod=readonly ./...` 与 `apps/web` 的 `npm run build`（安装依赖前须核对授权与锁文件，见[验证分层](../development/validation.md)与[候选检查记录](../records/2026-12-13-candidate-checks.md)）。[PR #3 托管检查](https://github.com/laugh0608/RadishForge/actions/runs/49522850949)四项及汇总均已通过。上游协议通过 [M0 契约入口](../../tests/contracts/m0/README.md) 在获准隔离环境中另行取证。

详细任务见[任务清单](../planning/tasks.md)；起步历史记录见[规划记录](../records/2026-10-29-planning-bootstrap.md)、[治理记录](../records/2026-10-29-governance-foundation.md)、[本地初始化记录](../records/2026-10-29-local-git-bootstrap.md)与[远端配置记录](../records/2026-10-29-remote-governance.md)。
