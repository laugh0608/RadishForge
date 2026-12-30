---
maintenance: living
---

# 当前状态

**[12 月 30 日复核](../records/2026-12-30-m0-exit-m1-handoff.md)后，M0 暂不通过。** [六项出口](../planning/acceptance.md#m0-exit)中，第 4 项缺 GitHub 普通角色对照与首批兼容结论，第 1 项仍待冻结支持组合。M1 四项与 M2 两项已按[任务表](../planning/tasks.md)各自范围完成，正式晋级仍依次等待 M0、M1。**暂不启动 M3。**

- **交接基线**　12 月 30 日完成[事件恢复](../records/2026-12-30-m1-event-recovery.md)与[权限复验](../records/2026-12-30-m1-permission-validation.md)。`49f7db0` 的 [M1-03 源码](../records/2026-12-30-m1-pull-summary.md)已在 Gitea 28.2.0 通过个人及组织私库验收。以上均为本地证据，超出 [PR #3](https://github.com/laugh0608/RadishForge/pull/3) 托管检查范围。[架构与进度图](../architecture/architecture-map.html)
- **M1 已验范围**　工程基础、[登录与授权](#m1-02-接续事项)、个人项目、仓库浏览、[只读 PR 摘要与原生跳转](#m1-03-接续事项)、[单分支对账](#m1-04-接续事项)分别有证据。[首轮复核](../records/2026-12-07-m1-stage-review.md) · [12 月 21 日回顾](../records/2026-12-21-day-review.md)
- **规划阅读链**　[整体范围](../product-plan.md) / [阶段路线图](../planning/roadmap.md) → [大专题与子专题](../planning/topics.md) → [任务状态](../planning/tasks.md) / [验收标准](../planning/acceptance.md)。

## 下一步

1. **先补 M0-04 普通角色。** 需要一个与所有者不同的 GitHub 普通账号。沿用[已选个人测试私库](../../tests/contracts/gitea-upstream/compat/rest-runbook.md#普通角色取证的目标选择)可先验写者及移除协作者，补齐 Read / Write 对照则选组织私库。确认本次仓库、授权变更、写入和清理范围后，按[取证顺序](../planning/m0-validation.md#下批建议)分别核实身份、读写、越权拒绝与撤权后无副作用。
2. **再冻结 M0-01。** 逐项记录首批必需路径的双端结果和差异处置，范围调整须明确确认。按[四批计划](../planning/m0-validation.md#closeout-batches)合并 arm64 协议和工作流证据，复评六项出口。额外 Linux / Windows 宿主和 amd64 工具链仍在发布准备期复测。
3. **依次评 M1、M2。** M0 通过后按[交接表](../records/2026-12-30-m0-exit-m1-handoff.md#m1-交接与复验条件)核对冻结输入，仅重验受影响的路径。M1 正式通过后再评个人私库 Issue 与交互。保留 [M3-01 停止线](#m3-01-entry)。

**Web 回归已接入常规检查。** `92e5570` 后的[本地验证](../records/2026-12-30-web-state-checks.md)覆盖 13 项读取状态测试、断言失败和测试文件缺失。托管检查仍以相应候选的真实运行记录为准。M0-04 继续等待独立身份及当次授权。

本地联调前须核对 Docker 环境、可用空间、数据归属与清理范围；结束或中止仅清理本轮测试数据、临时卷和实例，保留共享资源与宿主原件。

### M1-03 接续事项

**项目、代码和只读 PR 摘要已完成。** [工作台](../architecture/workbench-and-issues.md#pr-summary)按组件的稳定仓库 ID 与用户授权读取，已验两仓同号、三种状态、分页、空态、改名、转移、同名替换、删除与逐条跳转。[真实权限验收](../records/2026-12-30-m1-pull-summary.md)发现组织团队只失去 PR 权限时仓库元数据不变，现已增加 PR 单元复核。上游版本、权限模型或列表读取变化时按[验证步骤](../development/validation.md#只读-pr-摘要)复验在途失权与界面清除。评审和合并仍由 Gitea 处理。

### M1-04 接续事项

**单分支 EVENT-01 已完成。** [真实上游](../records/2026-12-07-m1-gitea-event-reconciliation.md)与[故障注入](../records/2026-12-21-m1-event-review.md)覆盖投递、去重、漏投、乱序、失权和中断接管。[12 月 30 日补验](../records/2026-12-30-m1-event-recovery.md)确认末次读取失败或租约耗尽时，旧失败记录与新租约并存，恢复后历史不变。两种末次故障仅在隔离库注入。队列或迁移变化时按[事件验证入口](../development/validation.md#事件与对账)复验，构建、发布和部署另验。

### M2-02 接续事项

**个人私库范围已完成。** `fd19239` 对应的 [ISSUE-01 同版路径](../records/2026-12-21-m2-issue-continuity.md)由所有者逐次核对 #34 的 12 次工作台写入。`5174974` 修正预设选择框 Enter 误创建，[UI-01 代理键鼠复验](../records/2026-12-21-m2-issue-keyboard.md)另计 10 次写入，其中 4 次创建。两批分别记录，未进行自然人试用或读屏器验收。

回归时保持同一候选、普通协作者、同一个人私库与同一条 Issue，按[验证分层](../development/validation.md)记录实际写入次数。遇到越权、非预期提交、筛选扩大或结果无法解释，保留证据并停止判定通过。组织继承标签、自定义单元权限与分类目录管理仍未覆盖。此前隔离资源已清理。

### M2-01 接续事项

M2-01 已在 `163d2a5` 完成。OpenAPI 按职责拆分，客户端仍从[同一入口](../../api/openapi.json)生成；关闭与重开复用独立写授权与编辑锁，重复操作跳过写入，结果未知仅回查。[状态契约](../architecture/workbench-and-issues.md#关闭与重开-issue) · [状态实测](../records/2026-12-15-m2-issue-state.md)

<a id="m3-01-entry"></a>

### M3-01 开工条件

**M3-01 暂不启动。** 等目标工作流接口、普通用户 Actions 权限与本路径缓存/后台作业失权处理可核验，并取得[隔离 Runner 准入](../planning/m0-s01-baseline.md#runner-resumption)后复评。先从固定提交或 Tag 找到对应 run、attempt、job，区分失败、取消、失联与结果未知；M3-02 再按同一来源核对镜像 Digest 与独立读回。[12 月 21 日复评](../records/2026-12-21-m2-issue-continuity.md#第三批-评审与交接) · [任务依赖](../planning/tasks.md) · [阶段路线图](../planning/roadmap.md)

### M1-02 接续事项

**已按现有接入范围完成。** [已接入路径复核](../records/2026-12-30-m1-access-review.md)覆盖代码读取、Issue 写后回查等路径。[同版真实权限验收](../records/2026-12-30-m1-permission-validation.md)补齐工作台与独立对账身份的证据。

- **工作台用户**　私库撤权后重新检查返回 403，旧内容、路径、SHA 与链接清除，断网重试不带旧位置。本地停用后新读和延迟放行的在途读取均返回 409。静止页面无实时撤权通知。[验证方法](../development/validation.md#私有代码读取与停用)
- **独立后台身份**　任务排队后移除对账账号只读权限，四次尝试均被拒，成功观测不变。恢复权限后新任务取得新 SHA，已解绑用户仍不能读取。新增缓存或作业时按实际执行身份重验 [IAM-02](../planning/acceptance.md)。

1. 2026-12-07 所有者确认保留标准 OIDC 会话合同，Radish 发行方联测后置；已实测两套合成发行方与同主体同邮箱身份隔离。[M1 阶段复核](../records/2026-12-07-m1-stage-review.md)
2. 工作台停用与解绑清除对应本地凭据。G06 公开单用户撤销接口缺口保留，上游撤销状态仍须单独核对。[解绑验证](../records/2026-12-07-m1-gitea-unbind.md) · [撤销时序](../records/2026-11-17-m0-oauth-revocation-timing-review.md)

## 当前事实与治理基线

- **产品方向（[ADR 0001](../adr/0001-foundation.md)）**：独立 Gitea + Go 模块化单体 + TypeScript / React；首版纳入 OIDC、Issue、Actions / API 兼容子集、镜像与 Release、Compose CD，不修改 Gitea 核心。自有 Go / React / PostgreSQL 入口见 [BASE-02 记录](../records/2026-11-30-m1-web-foundation.md)。
- **M0 状态**　保持进行中。arm64 单镜像到 Release 的最小链路成立，27 条[上游差异](../architecture/github-compatibility.md#closeout-disposition)沿既有处置。开发组合冻结与发行平台验收分开记录。[剩余阻塞](../planning/m0-validation.md#closeout-blockers)
- **仓库与远端治理（[ADR 0002](../adr/0002-repository-governance.md)）**：`origin` 为 `https://github.com/laugh0608/RadishForge.git`（public），默认分支 `master`，日常开发 `dev`。按上次读回，远端 Ruleset `26129324` 已启用 strict `Candidate Quality`（Actions App `15368`）、零额外审批、无 bypass、允许 merge / rebase、禁用 squash；本地两份 Ruleset JSON 保持 disabled 模板。G0-01 / G0-03 已完成，G0-02 安全报告渠道与独立账号拒绝行为待验。[CI 取证](../records/2026-11-24-candidate-quality.md)
- **许可与后置范围**：原创内容许可见[项目许可证](../../LICENSE)，上游与发行产物见[许可专题](../governance/upstream-and-licensing.md#许可)。五组件发布、生产 CD、完整安装/升级/恢复、更广平台/IdP 与未入选兼容能力按原阶段后置；关键权限及首版保留/撤销保证不得直接后置。

## 当前授权与停止线

- 按[协作与授权](../governance/collaboration.md)核对本次任务；完成、撤销或范围变化后停止沿用旧授权。
- [历次执行记录](../records/2026-12-13-authorization-history.md)仅供追溯，不授予依赖安装、Docker / VM 启动、账号凭据使用、远端写入或资源清理权限；下一步验证计划不授予执行权限。

## 当前验证入口

```bash
python3 scripts/check-repo.py
python3 -B -m unittest discover -s scripts/tests -v
npm --prefix apps/web test
```

以上验证本地治理、M0 离线契约、OpenAPI 本地引用与操作名以及 Web 读取状态，无需启动服务。[PR Checks](../../.github/workflows/pr-checks.yml) 运行 `go test -mod=readonly ./...` 与 `apps/web` 的 `npm run build`，后者通过 `check` 执行同一组状态测试。安装依赖前须核对授权与锁文件，见[验证分层](../development/validation.md)。[PR #3 托管检查](https://github.com/laugh0608/RadishForge/actions/runs/49522850949)只覆盖当时候选。上游协议通过 [M0 契约入口](../../tests/contracts/gitea-upstream/README.md) 在获准隔离环境中另行取证。

[任务状态](../planning/tasks.md) · [按主题追溯证据](../records/README.md) · [12 月 21 日文档与离线检查复核](../records/2026-12-21-documentation-review.md)
