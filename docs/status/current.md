---
maintenance: living
projectLifecycle: active
---

# 当前状态

**[M2 已按限定范围正式交接](../records/2026-12-30-m2-handoff.md)，M3 暂不启动。** [M0 开发组合与 M1 已接入路径](../records/2026-12-30-stage-review.md)已通过。M2 以个人私库为主，组织团队限下述两项实测。下一步在获准的隔离环境中做[当前候选的同版回归](#m2-regression)。[GitHub 普通角色对照](../planning/acceptance.md#github-role-evidence)仍只约束对应兼容声明。

- **交接基线**　12 月 30 日完成[事件恢复](../records/2026-12-30-m1-event-recovery.md)与[权限复验](../records/2026-12-30-m1-permission-validation.md)。`49f7db0` 的 [M1-03 源码](../records/2026-12-30-m1-pull-summary.md)已在 Gitea 28.2.0 通过个人及组织私库验收。以上均为本地证据，超出 [PR #3](https://github.com/laugh0608/RadishForge/pull/3) 托管检查范围。[架构与进度图](../architecture/architecture-map.html)
- **M1 已验范围**　工程基础、[登录与授权](#m1-02-接续事项)、个人项目、仓库浏览、[只读 PR 摘要与原生跳转](#m1-03-接续事项)、[单分支对账](#m1-04-接续事项)分别有证据。[首轮复核](../records/2026-12-07-m1-stage-review.md) · [12 月 21 日回顾](../records/2026-12-21-day-review.md)
- **规划阅读链**　[整体范围](../product-plan.md) / [阶段路线图](../planning/roadmap.md) → [大专题与子专题](../planning/topics.md) → [任务状态](../planning/tasks.md) / [验收标准](../planning/acceptance.md)。

## 下一步

<a id="m2-regression"></a>

### 接续事项 · 同一候选复跑 M2 主路径

以 `a2c8c07` 为最近一次产品代码基线。[12 月 30 日收工复核](../records/2026-12-30-day-review.md)确认随后仅更新文档与 OpenAPI 说明。权限、标签和预设各批通过后，还需在同一构建上核对共用读写逻辑的配合。M2-01、M2-02 维持已完成。

1. **固定输入。** 开始前确认当次 Docker、无头浏览器和专属资源清理授权，记录实际检出提交、源码树、Web 构建与迁移。使用 Gitea 28.2.0、PostgreSQL 18.6、个人私库普通协作者和独立所有者。对照[同版场景](../records/2026-12-21-m2-issue-continuity.md)，把工作台请求与所有者准备数据的操作分开计数。
2. **贯通同一 Issue。** 从互斥预设拒绝和草稿修正开始，带三类预设创建一次。以稳定 ID 核对组合筛选、编辑、评论、关闭重开和三类分配，验证分页排除 PR、并发冲突、断网、降权、撤权与恢复。所有者逐步读回，按实际请求计数，单列故障注入。桌面与窄屏检查键盘、焦点、草稿及失权后隐藏旧内容。
3. **组织私库定向复验。** 保留代码读权，单列抽查 Issue 目录读取中撤权、同名仓库标签筛选和继承项互斥保护。按[验证分层](../development/validation.md#issue-验证)分别记录 ISSUE-01、UI-01 与 IAM-02。越权、筛选扩大、误提交、重复写入或结果无法解释时先定位修复，再用同一修复候选复验。结束时清理并核对专属资源。通过后按实际候选归档，结束本批回归，不自动转入 M3。

<a id="m2-handoff"></a>

## M2 正式交接范围

[交接复核](../records/2026-12-30-m2-handoff.md)确认[个人私库同版路径与键鼠复验](#m2-02-接续事项)按各自候选有效。下列三项补验的源码树与对应提交一致。自动化与代理键鼠分列，未做自然人试用或读屏器验收。

组织标签目录管理、继承项写入和组织创建预设均未开放，多团队叠加策略未验。新增权限单元、缓存与后台任务须按实际执行身份另验 IAM-02。

<a id="org-issue-check"></a>

### 组织私库 Issue 单元权限

**普通成员保留代码读取、单独失去 Issue 权限的组合已通过。** [Gitea 28.2.0 实测](../records/2026-12-30-m2-issue-unit.md)复现并修复在途列表与详情泄露、目录越权、筛选响应差异和迟到详情重现。拒绝后隐藏旧视图，重新授权后可读。评论已发出但确认时失权，恢复后核对原请求，每轮仅发送一次。静止页面没有实时撤权通知。

<a id="org-issue-labels"></a>

### 组织继承标签

**[组织私库普通团队成员实测通过](../records/2026-12-30-m2-inherited-labels.md)。** 保留现有授权，组织目录不可读。Issue 上已选的继承项按稳定 ID 显示为目录外只读。仓库标签按 ID 增删，按仓库目录筛选。同组互斥标签可能连带移除继承项，现已在发送前阻断。组织创建预设继续关闭。

<a id="preset-exclusive-labels"></a>

### 个人私库创建预设中的互斥标签

**[个人私库普通写者实测通过](../records/2026-12-30-m2-exclusive-presets.md)。** Gitea 28.2.0 创建时可同时保存同组互斥项。工作台按[创建约定](../architecture/workbench-and-issues.md#创建时预设分类)在写前拒绝冲突并保留草稿。末次核对后发生冲突，已确认创建的 Issue 保留，标签单列为未能确认。

跨组与非互斥多选、改名、标志变化、降权和响应丢失均已核对。最终连续验收上游创建 13 次，所有者读回 13 条，无补写。未扩展 OAuth，组织创建预设继续关闭。

## 其余接续事项与停止线

### M1-03 接续事项

**项目、代码和只读 PR 摘要已完成。** [工作台](../architecture/workbench-and-issues.md#pr-summary)按组件的稳定仓库 ID 与用户授权读取，已验两仓同号、三种状态、分页、空态、改名、转移、同名替换、删除与逐条跳转。[真实权限验收](../records/2026-12-30-m1-pull-summary.md)发现组织团队只失去 PR 权限时仓库元数据不变，现已增加 PR 单元复核。上游版本、权限模型或列表读取变化时按[验证步骤](../development/validation.md#只读-pr-摘要)复验在途失权与界面清除。评审和合并仍由 Gitea 处理。

### M1-04 接续事项

**单分支 EVENT-01 已完成。** [真实上游](../records/2026-12-07-m1-gitea-event-reconciliation.md)与[故障注入](../records/2026-12-21-m1-event-review.md)覆盖投递、去重、漏投、乱序、失权和中断接管。[12 月 30 日补验](../records/2026-12-30-m1-event-recovery.md)确认末次读取失败或租约耗尽时，旧失败记录与新租约并存，恢复后历史不变。两种末次故障仅在隔离库注入。队列或迁移变化时按[事件验证入口](../development/validation.md#事件与对账)复验，构建、发布和部署另验。

### M2-02 接续事项

**个人私库范围已完成。** `fd19239` 对应的 [ISSUE-01 同版路径](../records/2026-12-21-m2-issue-continuity.md)由所有者逐次核对 #34 的 12 次工作台写入。`5174974` 修正预设选择框 Enter 误创建，[UI-01 代理键鼠复验](../records/2026-12-21-m2-issue-keyboard.md)另计 10 次写入，其中 4 次创建。两批分别记录，未进行自然人试用或读屏器验收。

[下一批回归计划](#m2-regression)沿用原场景，另计[单元撤权](#org-issue-check)、[继承标签只读](#org-issue-labels)和[互斥标签预设](#preset-exclusive-labels)。

### M2-01 接续事项

M2-01 已在 `163d2a5` 完成。OpenAPI 按职责拆分，客户端仍从[同一入口](../../api/openapi.json)生成；关闭与重开复用独立写授权与编辑锁，重复操作跳过写入，结果未知仅回查。[状态契约](../architecture/workbench-and-issues.md#关闭与重开-issue) · [状态实测](../records/2026-12-15-m2-issue-state.md)

<a id="m3-01-entry"></a>

### M3-01 开工条件

**M3-01 仍待开始。** [开工复评](../records/2026-12-30-m2-handoff.md#m3-readiness)确认可沿用 M1 已验的会话、组件仓库定位及单分支对账。尚缺四项开工依据。

- 确定目标工作流和公开接口，说明如何从仓库、完整 ref 和 SHA 唯一核对 run、attempt 与 job。回执缺失或多解时不能猜最近一次运行。
- 明确工作台普通用户的 Actions 授权及读写、降权、撤权对照，逐项覆盖查询、日志、派发、取消和重跑。
- 明确本路径缓存和后台执行身份，准备排队后失权、在途响应、未知结果与恢复的验证办法。
- 按[隔离 Runner 准入](../planning/m0-s01-baseline.md#runner-resumption)复核实际环境和固定输入，明确资源上限、停止与清理方式，执行另需当次授权。

待明确恢复后再按[任务依赖](../planning/tasks.md)推进，产品接入后按 BUILD-01 和 IAM-02 验收。M2 回归完成不自动触发开工。

### M1-02 接续事项

**已按现有接入范围完成。** [已接入路径复核](../records/2026-12-30-m1-access-review.md)覆盖代码读取、Issue 写后回查等路径。[同版真实权限验收](../records/2026-12-30-m1-permission-validation.md)补齐工作台与独立对账身份的证据。

- **工作台用户**　私库撤权后重新检查返回 403，旧内容、路径、SHA 与链接清除，断网重试不带旧位置。本地停用后新读和延迟放行的在途读取均返回 409。静止页面无实时撤权通知。[验证方法](../development/validation.md#私有代码读取与停用)
- **独立后台身份**　任务排队后移除对账账号只读权限，四次尝试均被拒，成功观测不变。恢复权限后新任务取得新 SHA，已解绑用户仍不能读取。新增缓存或作业时按实际执行身份重验 [IAM-02](../planning/acceptance.md)。

1. 2026-12-07 所有者确认保留标准 OIDC 会话合同，Radish 发行方联测后置；已实测两套合成发行方与同主体同邮箱身份隔离。[M1 阶段复核](../records/2026-12-07-m1-stage-review.md)
2. 工作台停用与解绑清除对应本地凭据。G06 公开单用户撤销接口缺口保留，上游撤销状态仍须单独核对。[解绑验证](../records/2026-12-07-m1-gitea-unbind.md) · [撤销时序](../records/2026-11-17-m0-oauth-revocation-timing-review.md)

## 当前事实与治理基线

- **产品方向（[ADR 0001](../adr/0001-foundation.md)）**：独立 Gitea + Go 模块化单体 + TypeScript / React；首版纳入 OIDC、Issue、Actions / API 兼容子集、镜像与 Release、Compose CD，不修改 Gitea 核心。自有 Go / React / PostgreSQL 入口见 [BASE-02 记录](../records/2026-11-30-m1-web-foundation.md)。
- **M0 状态**　[两套 arm64 开发组合](../planning/m0-s01-baseline.md#首批组合与支持边界)已冻结，27 条[上游差异](../architecture/github-compatibility.md#closeout-disposition)按原限制保留。单镜像最小链路成立，原生 job 只读权限失败与环境审批不支持仍有效。托管 amd64 的 `setup-node` 失败在[发布准备期](../planning/m0-validation.md#下批建议)补证。
- **仓库与远端治理（[ADR 0002](../adr/0002-repository-governance.md)）**：`origin` 为 `https://github.com/laugh0608/RadishForge.git`（public），默认分支 `master`，日常开发 `dev`。按上次读回，远端 Ruleset `26129324` 已启用 strict `Candidate Quality`（Actions App `15368`）、零额外审批、无 bypass、允许 merge / rebase、禁用 squash；本地两份 Ruleset JSON 保持 disabled 模板。G0-01 / G0-03 已完成，G0-02 安全报告渠道与独立账号拒绝行为待验。[CI 取证](../records/2026-11-24-candidate-quality.md)
- **许可与后置范围**：原创内容许可见[项目许可证](../../LICENSE)，上游与发行产物见[许可专题](../governance/upstream-and-licensing.md#许可)。五组件发布、生产 CD、完整安装/升级/恢复、更广平台/IdP 与未入选兼容能力按原阶段后置；关键权限及首版保留/撤销保证不得直接后置。

## 当前授权与停止线

- 按[协作与授权](../governance/collaboration.md)核对本次任务；完成、撤销或范围变化后停止沿用旧授权。
- [历次执行记录](../records/2026-12-13-authorization-history.md)仅供追溯，不授予依赖安装、Docker / VM 启动、账号凭据使用、远端写入或资源清理权限；下一步验证计划不授予执行权限。

本地联调前须核对 Docker 环境、可用空间、数据归属与清理范围；结束或中止仅清理本轮测试数据、临时卷和实例，保留共享资源与宿主原件。

## 当前验证入口

**Web 回归已接入常规检查。** `afcf530` 的[本地验证](../records/2026-12-30-web-state-checks.md)覆盖当时的 13 项读取状态测试、断言失败和测试文件缺失。[单元撤权回归](../records/2026-12-30-m2-issue-unit.md)增加两项迟到响应测试，[标签显示](../records/2026-12-30-m2-inherited-labels.md)再加三项，本地共 18 项通过。托管检查仍以相应候选的真实运行记录为准。

```bash
python3 scripts/check-repo.py
python3 -B -m unittest discover -s scripts/tests -v
npm --prefix apps/web test
```

以上验证本地治理、M0 离线契约、OpenAPI 本地引用与操作名以及 Web 读取状态与标签显示，无需启动服务。[PR Checks](../../.github/workflows/pr-checks.yml) 运行 `go test -mod=readonly ./...` 与 `apps/web` 的 `npm run build`，后者通过 `check` 执行同一组状态测试。安装依赖前须核对授权与锁文件，见[验证分层](../development/validation.md)。[PR #3 托管检查](https://github.com/laugh0608/RadishForge/actions/runs/49522850949)只覆盖当时候选。上游协议通过 [M0 契约入口](../../tests/contracts/gitea-upstream/README.md) 在获准隔离环境中另行取证。

[任务状态](../planning/tasks.md) · [按主题追溯证据](../records/README.md) · [12 月 21 日文档与离线检查复核](../records/2026-12-21-documentation-review.md)
