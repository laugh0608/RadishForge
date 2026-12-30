---
maintenance: living
---

# 阶段任务清单

本页是任务状态的单一来源；执行状态为待开始、进行中、待验收、已完成、阻塞、暂停、取消。后三种须注明原因和恢复条件或去向。方案状态和验证事实按[文档治理](../governance/documentation.md#状态词)另述，不从本地测试推导发布。已完成、待验收和进行中均链接本期记录，不能因文档存在而关闭功能任务。牵头专题及协同关系见[专题索引](topics.md)，底座验证的四个子专题见[M0 计划](m0-validation.md)；原任务与验收 ID 保留。

依赖列用于核对具体任务的开工条件。阶段晋级另按[路线图](roadmap.md)和[验收矩阵](acceptance.md#m0-exit)判断。

| ID | 牵头专题 / 近期子专题 | 阶段 / 任务 | 依赖 | 验收 | 状态 | 证据与剩余边界 |
| --- | --- | --- | --- | --- | --- | --- |
| P0-01 | TOP-GOV | 核对兄弟项目与官方接口、记录日期和边界 | 无 | DOC-01 | 已完成 | [规划建立](../records/2026-10-29-planning-bootstrap.md) |
| P0-02 | TOP-GOV | 架构、产品、协作、部署、任务和验收文档 | P0-01 | DOC-01 | 已完成 | [规划建立](../records/2026-10-29-planning-bootstrap.md) |
| P0-03 | TOP-GOV | 指定目录落盘与文档检查 | P0-02 | DOC-01 | 已完成 | [规划建立](../records/2026-10-29-planning-bootstrap.md) |
| P0-04 | TOP-GOV | 提炼五个兄弟项目治理原则，补齐基础文件、规则、模板与 ADR | P0-03 | DOC-01、GOV-01 | 已完成 | [治理记录](../records/2026-10-29-governance-foundation.md) |
| P0-05 | TOP-GOV | 本地治理检查器、故障回归与文档状态同步 | P0-04 | GOV-01 | 已完成 | [治理记录](../records/2026-10-29-governance-foundation.md) |
| P0-06 | TOP-GOV | 专项复核五个兄弟项目 AGENTS / CLAUDE，细化通用执行约束 | P0-05、用户要求 | DOC-01、GOV-01 | 已完成 | [初始化与协作复核记录](../records/2026-10-29-local-git-bootstrap.md) |
| P0-07 | TOP-GOV | 整合整体规划、大专题与近期子专题，建立阶段 / 任务 / 验收对应 | P0-06、用户要求 | DOC-01、GOV-01 | 已完成 | [整合记录](../records/2026-11-01-planning-integration.md) |
| G0-01 | TOP-GOV | Git 共同基线、master / dev 与首个提交 | 对应操作授权、P0-05 | GOV-04 | 已完成 | [初始化记录](../records/2026-10-29-local-git-bootstrap.md) |
| G0-02 | TOP-GOV | 远端目标与可见性、安全报告渠道、基础保护启用 | G0-01、对应远端授权 | GOV-02 | 进行中 | [设置读回](../records/2026-10-29-remote-governance.md)与基础保护已有证据。独立账号行为、安全报告渠道待验。 |
| G0-03 | TOP-GOV | 接入真实 CI、验证聚合失败传播、升级同一主线规则 | G0-02 已生效的基础保护、真实检查与对应授权 | GOV-03 | 已完成 | [必需检查与失败传播](../records/2026-11-24-candidate-quality.md)已验。[PR #3](../records/2026-12-15-day-review.md)四项及汇总通过，合入 `848964d` 并回流。该次托管检查只覆盖该 PR 候选，后续变更另验。 |
| M0-01 | TOP-BASE / M0-S01 | 选择 Gitea / Runner / 工具链 / 镜像 Digest 组合，记录许可 | 静态核查可先行，下载 / 环境等需对应授权 | BASE-01 | 已完成 | [阶段复评](../records/2026-12-30-stage-review.md)冻结[两套 arm64 开发组合](m0-s01-baseline.md#首批组合与支持边界)。[托管 amd64](../records/2026-12-07-m0-x64-log-readback-run.md)停在 `setup-node`，发行前另验。 |
| M0-02 | TOP-IAM / M0-S02 | 隔离环境验证 OIDC、OAuth scope、绑定与私有权限 | M0-01 的候选 / 隔离准备部分 | IAM-01、IAM-02 | 已完成 | [受控授权与失权](../records/2026-11-04-m0-lifecycle-validation.md)及[原生撤销重启](../records/2026-11-17-m0-oauth-restart-validation.md)已有证据。G06 公开自动撤销接口缺口保留，产品停用与上游撤销分列。 |
| M0-03 | TOP-BASE / M0-S03 | 真实 Issue / Actions / OCI / Release API 最小验证 | M0-01 的候选 / 隔离准备，M0-02 的用户授权部分 | BASE-01 | 已完成 | [Issue](../records/2026-11-04-m0-issue-validation.md)、[Runner 生命周期](../records/2026-11-24-m0-runner-lifecycle.md)、[arm64 单镜像至 Release](../records/2026-11-24-m0-arm64-image-release.md)最小链路成立。五组件及产品恢复另验。 |
| M0-04 | TOP-COMPAT / M0-S04 | 冻结首批 GitHub API / Action 样例及缺口决策 | M0-02、M0-03 对应接口与 Gitea 角色证据 | COMP-01 | 已完成 | [阶段复评](../records/2026-12-30-stage-review.md)固定样例、[27 条差异](../architecture/github-compatibility.md#closeout-disposition)与限制。GitHub 普通角色对照仍为[对应声明前置](acceptance.md#github-role-evidence)。M3 产品兼容另验。 |
| M1-01 | TOP-BASE | 最小 Go / React / OpenAPI / PostgreSQL / 工具链基础 | 上游依赖按 M0 出口；独立切片按[推进顺序](roadmap.md#外部取证等待期间的开发)先行 | BASE-02 | 已完成 | [本机集成](../records/2026-11-30-m1-web-foundation.md)覆盖生成客户端、服务、独立迁移、隔离库就绪及断连。 |
| M1-02 | TOP-IAM | OIDC、显式绑定与解绑、凭据保护、停用及已接入消费者失权 | M1-01 | IAM-01、IAM-02 | 已完成 | [会话与身份隔离](../records/2026-12-07-m1-stage-review.md)、[授权](../records/2026-12-07-m1-gitea-resource-read.md)与[解绑](../records/2026-12-07-m1-gitea-unbind.md)已验。[在途停用与页面清除](../records/2026-12-30-m1-access-review.md)通过隔离回归。[私库撤权与排队作业](../records/2026-12-30-m1-permission-validation.md)已验。新接入路径单独验权。 |
| M1-03 | TOP-WORKBENCH | 项目关联与代码浏览、[只读 PR 摘要](../architecture/workbench-and-issues.md#pr-summary)分项交付 | M1-02 资源只读授权，摘要另核 PR 读取权限 | REPO-01、UI-01 | 已完成 | [个人项目与代码浏览](../records/2026-12-07-m1-project-repositories.md)已验到原生 PR 链接。[代码页撤权与恢复](../records/2026-12-30-m1-permission-validation.md#工作台用户)已用普通协作者实测。[PR 摘要与逐条跳转](../records/2026-12-30-m1-pull-summary.md)已验，含团队单独撤销 PR 权限。 |
| M1-04 | TOP-BASE | 事件接收、持久化队列、去重与对账基础 | M1-01 | EVENT-01 | 已完成 | [单分支上游复核](../records/2026-12-21-m1-event-review.md)与[隔离库恢复验收](../records/2026-12-30-m1-event-recovery.md)分项通过，含旧失败与新租约并存、恢复后历史保留。构建、发布和部署另验。 |
| M2-01 | TOP-WORKBENCH | Issue 列表、详情、创建、编辑、评论和状态 | M1-02 会话、绑定与资源只读授权，M1-03 组件仓库定位，写入另核 [Issue 写授权](../architecture/identity-access.md#issue-写授权) | ISSUE-01 | 已完成 | [读取与写入](../records/2026-12-11-day-review.md)、[状态](../records/2026-12-15-m2-issue-state.md)已覆盖普通用户、稳定目标、失权、并发和超时回查。 |
| M2-02 | TOP-WORKBENCH | 标签、负责人、里程碑、组合筛选与创建预设，含并发和超时交互 | M2-01 | ISSUE-01、UI-01 | 已完成 | 个人私库[同版连续路径](../records/2026-12-21-m2-issue-continuity.md)通过。修复预设误提交后，按指定的[代理键鼠方式](../records/2026-12-21-m2-issue-keyboard.md)复验 UI-01。[互斥标签多选预设](../records/2026-12-30-m2-exclusive-presets.md)补验通过。未做自然人试用。 |
| M3-01 | TOP-COMPAT | 工作流触发、SHA / run / attempt / job 关联、取消、重跑、日志及失权 | M1 会话、仓库定位、事件对账与失权处理，目标工作流、普通用户 Actions 权限及[隔离 Runner](m0-s01-baseline.md#runner-resumption) | BUILD-01、IAM-02 | 待开始 | [12 月 30 日复评](../records/2026-12-30-m2-handoff.md#m3-readiness)仍有[四项开工条件](../status/current.md#m3-01-entry)待落实，暂不启动。 |
| M3-02 | TOP-DELIVERY | OCI 来源与包权限、Digest 保留与恢复、授权停用（G26 / G27） | M3-01、独立包权限和本路径停用机制 | ART-01、IAM-02 | 待开始 | — |
| M3-03 | TOP-COMPAT | 首批 Action 矩阵、权限与环境的明确拒绝及零派发 | M0-04、M3-01 | COMP-01、COMP-02 | 待开始 | — |
| M3-04 | TOP-COMPAT | GitHub API 子集 / Token 映射 / Webhook 兼容入口 | M0-04、M2-01 | COMP-03 | 待开始 | — |
| M4-01 | TOP-DELIVERY | 清单全量校验、草稿各入口权限和附件（G19） | M3 | REL-01 | 待开始 | — |
| M4-02 | TOP-DELIVERY | 编辑限制、部分生效、发布幂等、未知结果、重启恢复与审计（G20） | M4-01 | REL-02 | 待开始 | — |
| M5-01 | TOP-DELIVERY | 环境、授权、锁、固定工作流派发关联与操作审计 | M4 | DEP-01、SEC-01 | 待开始 | — |
| M5-02 | TOP-DELIVERY | 测试 / 生产 Compose 部署、健康、回退、迁移及保留窗口（G26） | M5-01 | DEP-02 | 待开始 | — |
| M6-01 | TOP-OPS | 声明支持的平台、固定镜像发行、运行时配置与干净安装 | M1—M5 | OPS-01 | 待开始 | — |
| M6-02 | TOP-OPS | 迁移失败注入、同批备份、隔离恢复及审计核对 | M6-01 | OPS-02 | 待开始 | — |
| M6-03 | TOP-OPS | Gitea / Runner 升级契约及完整链路回归 | M6-01 | UPG-01 | 待开始 | — |
| M6-04 | TOP-OPS | 随包声明、依赖 / 镜像清单、来源和分发许可复核 | M6-01，来源与许可随选型收集 | LIC-01 | 待开始 | — |
| M6-05 | TOP-OPS | 完整用户场景与交付文档收尾 | 其余纳入首版的任务及对应阶段出口（不含本项） | E2E-01 | 待开始 | — |

<a id="2026-11-10-收口接续"></a>

[12 月 30 日阶段复评](../records/2026-12-30-stage-review.md)按[调整后的出口](acceptance.md#m0-exit)依次核对 M0、M1 和 M2。M2 主路径以个人私库为界。[组织私库 Issue 单元补验](../records/2026-12-30-m2-issue-unit.md)已通过普通团队成员撤权与恢复。[继承标签](../records/2026-12-30-m2-inherited-labels.md)按目录外只读验收，单项增删不得连带替换。个人仓库创建时同组多个互斥项须在上游写入前拒绝。[M2 已按上述范围交接](../records/2026-12-30-m2-handoff.md)。下一步[同版回归](../status/current.md#m2-regression)核对三批修改合并后的读写与恢复。M3 暂不启动。
