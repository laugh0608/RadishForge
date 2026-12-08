# 阶段路线图

P0 规划与治理基础及 G0-01 本地 Git 初始化已完成。M0-S01 已有候选静态核查和本机隔离配置，M0-S02 / S03 已取得身份生命周期、Issue、Release 与 OCI 的受控切片证据。 [本机隔离配置](m0-s01-baseline.md) · [11 月 4 日回顾](../records/2026-11-04-day-review.md)

M0-S04 已固定首批 REST、CLI 与工作流输入。REST 已取得 GitHub 所有者与匿名参考、所有者只读 PAT 对照、固定版 Gitea 同源普通角色结果。OCI 首版承诺已定，发布包权限、清理与原 Digest 恢复已[短测取证](../records/2026-11-17-m0-oci-retention-validation.md)。GitHub 普通角色与正式 amd64 工作流对照仍待取证。 [M0-S04 接续事项](m0-validation.md#接续事项) · [27 条差异基线](../architecture/github-compatibility.md#m0-现有差异基线)

M0 已取得 Gitea Runner 在专用 arm64 VM 上的首条私有工作流证据。分支和 Tag 触发、主动失败、取消 / 重跑及 Runner 失联均有独立运行记录。单镜像 Digest 与 Release 已由普通读者独立核对，四份兼容样例已按原件梳理。同组取消已验证，job 权限和环境审批仍约束 M0 出口。M1—M6 待阶段评审。 [arm64 策略实测](../records/2026-11-24-m0-arm64-actions-policy.md) · [arm64 单镜像与 Release 实测](../records/2026-11-24-m0-arm64-image-release.md) · [arm64 生命周期实测](../records/2026-11-24-m0-runner-lifecycle.md) · [arm64 首条私有工作流](../records/2026-11-24-m0-runner-arm64.md)

固定模板的单一私有 Issue 列表在 arm64 上通过手动派发准入验证，已确认作为首版「需适配」路径。依赖原生环境审批的单字段变体已取得受控仓库拒绝及零新增 run / job 证据，最终支持组合仍按 M0 出口收口。 [受控模板准入实测](../records/2026-11-30-m0-arm64-template-admission.md) · [环境字段拒绝实测](../records/2026-11-30-m0-arm64-environment-denial.md)

首批复现组合已区分 arm64 协议、arm64 工作流和发行候选。托管原生 amd64 已核对固定输入和受限 job，原样工具链在 `setup-node` 失败。工具链完整成功及 GitHub 普通角色仍待补证。 [首批组合与边界](m0-s01-baseline.md#首批组合与支持边界) · [托管实测](../records/2026-12-07-m0-x64-log-readback-run.md)

G0 已启用 GitHub 主线必需检查，并完成合入、回流及手动 CI 验收。 [验收记录](../records/2026-11-24-candidate-quality.md)

| 阶段 | 目标与可展示结果 | 依赖 / 出口 |
| --- | --- | --- |
| P0 | 建立规划、治理文件、模板与本地检查 | 已完成本地验收，不代表产品或远端可用 |
| G0 | Git、远端保护与真实 CI 分阶段启用 | GOV-04、GOV-03 已完成。GOV-02 已取得配置读回证据，行为验证待补 |
| M0 | 冻结底座与 Runner 组合，验证 OIDC / OAuth、Issue、Actions、镜像、Release 的最小样例 | 得到可行性证据与 GitHub 兼容差异；关键缺口先决策 |
| M1 | Go / React 工程基础、会话、身份绑定、私有权限、项目关联、仓库只读 | M0 接口与授权可行；能登录并正确隔离资源 |
| M2 | Issue 主路径与工作台基础交互 | M1；用户可完成首版 Issue 操作并处理失败 |
| M3 | 构建、制品和首批 GitHub 兼容 API / Action | M1；追踪一次构建与精确镜像，完成兼容矩阵 |
| M4 | 多组件清单、Release 草稿 / 附件 / 发布及中断恢复 | M3；五组件样例重复请求不重复发布 |
| M5 | 环境、受控 CD、测试至生产晋级、失败与回退记录 | M4；同一组 Digest 部署，隔离 CI 与生产权限 |
| M6 | 私有化安装、升级、备份恢复、底座升级、随包声明 | M1—M5；干净环境安装与隔离恢复通过 |
| 后续 | Forgejo 适配、更多 API / Actions、高级 PR UI、Kubernetes 与审批 | 独立范围与验收，不继承 Gitea 通过结果 |

阶段内按纵向用例逐个完成，不先堆满所有页面或空模块。M2 和 M3 可在接口稳定后调整顺序，但不省略 Issue；部署预研可提前，真实部署必须等待清单与权限成立。

## 近期推进与专题关系

能力专题及其阶段、任务、验收对应统一见[专题索引](topics.md)。M0 近期拆为四项[子专题](m0-validation.md)：组合与环境准备 → 身份与私有权限 → Issue / 交付接口最小验证 → 首批兼容范围与缺口决策。原 M0-01—M0-04 编号和阶段出口保留。

首个执行批次收敛到候选组合和一条普通用户私有权限链路，不要求一天完成 M0。静态核查、环境准备、真实通过和最终冻结分别记录；M0-S01 的准备完成不等于 BASE-01 通过。关键权限和接口缺口先决策，再进入 M1。

G0-02 / G0-03 治理收尾与 M0 是不同推进线，前者不替代产品可行性证据，也不要求为开始 M0 静态核查而先关闭所有治理任务；各线仍遵守自己的依赖、授权和验收。

## 2026-11-10 M0 收口顺序

保留 M0-S01—S04 与首版范围，按[四批收口](m0-validation.md#closeout-batches)推进：关键取舍 → 最小 Runner 链路 → 定向补证与组合 → 阶段评审。基础 Runner 的准备可独立于 G26 / G27 和 GitHub 普通角色补证；实际运行仍按[分步恢复条件](m0-s01-baseline.md#runner-resumption)核对每批范围。

2026-11-17 已确认 G26 / G27 的[首版承诺](../adr/0006-oci-authorization-and-digest-retention.md#first-release-oci-decisions)。独立 OCI 短测和 arm64 单镜像组合取证已完成。原生 amd64 对照待独立执行目标。达到[阶段出口](acceptance.md#m0-exit)后接原定 M1。已完成切片只在输入变化或相关失败时复验。

## 外部取证等待期间的开发

2026-11-30，所有者要求缺少原生 amd64 目标或 GitHub 测试身份时继续推进开发。先交付 M1-01 中独立于这些证据的 Go 服务、OpenAPI、React 接入和自有 PostgreSQL 迁移基础，按 BASE-02 记录各段实测。2026-12-08 调整排期。原生 amd64 对照在产品功能完善、准备正式发布并转长期维护时集中补测。GitHub 普通角色按权限验证需求和独立身份条件补证。首批支持冻结和正式阶段评审继续按 M0 出口执行。 [任务清单](tasks.md) · [验收出口](acceptance.md#m0-exit)

M1-01 已在本机跑通 React、生成的 OpenAPI 客户端、Go 服务和隔离 PostgreSQL。M1-02 依次交付工作台 OIDC 会话、Gitea 显式绑定，以及资源只读授权、指定仓库读取、凭据加密与本地停用。所有者确认 Radish 发行方联测后置，沿用标准 OIDC 接口。M1-03 可使用既有只读授权推进，完整 IAM-02 随缓存和后台能力继续验收。 [BASE-02 集成记录](../records/2026-11-30-m1-web-foundation.md) · [资源授权验证](../records/2026-12-07-m1-gitea-resource-read.md) · [M1-02 接续事项](../status/current.md#m1-02-接续事项)

M1-03 已交付个人项目、组件与既有仓库关联，使用稳定 ID 浏览代码并核对当前权限。M1-04 已取得单仓库分支的原生事件接收、持久化、去重和对账证据。M0 出口和 M1 阶段评审仍按验收矩阵执行，后续产品功能沿原定依赖推进。 [项目验证](../records/2026-12-07-m1-project-repositories.md) · [事件验证](../records/2026-12-07-m1-gitea-event-reconciliation.md) · [任务清单](tasks.md)

2026-12-07 已完成 M1 首轮阶段复核。从 OIDC 登录到私有代码的连续路径及双发行方隔离通过。接续的 M1-02 显式解绑也已通过实测。M1 阶段晋级继续等待 IAM-02 相关验收与 M0 正式出口。 [复核记录](../records/2026-12-07-m1-stage-review.md) · [解绑验证](../records/2026-12-07-m1-gitea-unbind.md) · [M0 出口](acceptance.md#m0-exit)

## 工作量预算

以下为熟悉 Go / React / Docker 的开发者人日估算，尚未经原型校准，不是交期承诺，也不是当前剩余工期。剩余批次须按选中输入另定有限投入；失败先定位并作修正 / 改选 / 等待决定，不以原估算自动追加矩阵或环境工程：

| 阶段 | 人日 |
| --- | ---: |
| M0 可行性与版本冻结 | 6—10 |
| M1 基础与身份 | 8—12 |
| M2 Issue | 6—10 |
| M3 构建 / 制品 / 首批兼容 | 12—20 |
| M4 Release | 8—12 |
| M5 CD | 8—12 |
| M6 交付与恢复 | 6—10 |
| 合计 | 54—86 |
| 加约 20% 预留，取整 | 65—104 |

比前一轮 45—70 人日的架构方案增加了首版 OIDC 联测、完整 Issue 主路径及明确的兼容 API / Actions 验证。全量 GitHub API、官方 Runner 协议、HA、复杂企业目录、Forgejo 和大规模数据迁移不在此预算内。M0 后依据实际差异重新估算，不为守住估算而缩减权限与恢复验收。

任务状态见[任务清单](tasks.md)，逐条通过标准见[验收矩阵](acceptance.md)。
