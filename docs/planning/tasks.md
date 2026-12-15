# 阶段任务清单

本页是任务状态的单一来源；执行状态为待开始、进行中、待验收、已完成、阻塞；暂停或取消时注明原因与恢复条件 / 去向。方案状态和验证事实按[文档治理](../governance/documentation.md#状态词)另述，不从本地测试推导发布。已完成必须有可定位证据，不能因文档存在而关闭功能任务。牵头专题及协同关系见[专题索引](topics.md)，底座验证的四个子专题见[M0 计划](m0-validation.md)；原任务与验收 ID 保留。

依赖列用于核对具体任务的开工条件。阶段晋级另按[路线图](roadmap.md)和[验收矩阵](acceptance.md#m0-exit)判断。

| ID | 牵头专题 / 近期子专题 | 阶段 / 任务 | 依赖 | 验收 | 状态 |
| --- | --- | --- | --- | --- | --- |
| P0-01 | TOP-GOV | 核对兄弟项目与官方接口、记录日期和边界 | 无 | DOC-01 | 已完成 |
| P0-02 | TOP-GOV | 架构、产品、协作、部署、任务和验收文档 | P0-01 | DOC-01 | 已完成 |
| P0-03 | TOP-GOV | 指定目录落盘与文档检查 | P0-02 | DOC-01 | 已完成 |
| P0-04 | TOP-GOV | 提炼五个兄弟项目治理原则，补齐基础文件、规则、模板与 ADR | P0-03 | DOC-01、GOV-01 | 已完成，见[治理记录](../records/2026-10-29-governance-foundation.md) |
| P0-05 | TOP-GOV | 本地治理检查器、故障回归与文档状态同步 | P0-04 | GOV-01 | 已完成，见[治理记录](../records/2026-10-29-governance-foundation.md) |
| P0-06 | TOP-GOV | 专项复核五个兄弟项目 AGENTS / CLAUDE，细化通用执行约束 | P0-05、用户要求 | DOC-01、GOV-01 | 已完成，见[初始化与协作复核记录](../records/2026-10-29-local-git-bootstrap.md) |
| P0-07 | TOP-GOV | 整合整体规划、大专题与近期子专题，建立阶段 / 任务 / 验收对应 | P0-06、用户要求 | DOC-01、GOV-01 | 已完成，见[整合记录](../records/2026-11-01-planning-integration.md) |
| G0-01 | TOP-GOV | Git 共同基线、master / dev 与首个提交 | 对应操作授权、P0-05 | GOV-04 | 已完成，见[初始化记录](../records/2026-10-29-local-git-bootstrap.md) |
| G0-02 | TOP-GOV | 远端目标与可见性、安全报告渠道、基础保护启用 | G0-01、对应远端授权 | GOV-02 | 进行中：推送、基础保护与设置读回已完成；行为验收与安全渠道待补，见[远端记录](../records/2026-10-29-remote-governance.md) |
| G0-03 | TOP-GOV | 接入真实 CI、验证聚合失败传播、升级同一主线规则 | G0-02、真实检查与对应授权 | GOV-03 | 已完成：strict `Candidate Quality` 已启用并实测通过与失败传播。PR #1 已合入并完成回流。PR #3 新增 Go 与 Web 检查后四项和汇总均通过，合并提交 `848964d` 已回流推送。 [托管运行](https://github.com/laugh0608/RadishForge/actions/runs/49522850949) [验收记录](../records/2026-11-24-candidate-quality.md) |
| M0-01 | TOP-BASE / M0-S01 | 选择 Gitea / Runner / 工具链 / 镜像 Digest 组合，记录许可 | 静态核查可先行；下载 / 环境等需对应授权 | BASE-01 | 进行中。OrbStack 协议环境和专用 UTM arm64 工作流环境均有实测。后者已验证私有检出、工具链与单镜像构建。托管 amd64 已观测受限内层 job 及仓库外三项读取 `404`。内层失败定位到 `setup-node`，发布准备期需补有界的错误日志和成功对照。发行组合与正式支持冻结待验。 [首批组合](m0-s01-baseline.md#首批组合与支持边界) · [托管日志取证](../records/2026-12-07-m0-x64-log-readback-run.md) · [Runner 操作单](../../tests/contracts/m0/compat/runner-runbook.md) · [构建实测](../records/2026-11-24-m0-arm64-image-release.md) |
| M0-02 | TOP-IAM / M0-S02 | 隔离环境验证 OIDC、OAuth scope、绑定与私有权限 | M0-01 的候选 / 隔离准备部分 | IAM-01、IAM-02 | 进行中：本批生命周期切片已交付；两项差异已定位并形成受控配置 / 在线账号拒绝边界，真实刷新到期、并发 / 重放、单用户撤销 / 范围隔离和账号恢复均取得证据，最终源码回归及清理通过。原生撤销[重启持久性](../records/2026-11-17-m0-oauth-restart-validation.md)已取证，公开单用户撤销接口缺口与原始差异纳入 M0-S04 评审，不关闭完整 IAM；产品会话 / 绑定实现验收在 M1，见[本批记录](../records/2026-11-04-m0-lifecycle-validation.md)与[M0-S02](m0-validation.md#m0-s02身份与私有权限可行性) |
| M0-03 | TOP-BASE / M0-S03 | 真实 Issue / Actions / OCI / Release API 最小验证 | M0-01 的候选 / 隔离准备；M0-02 的用户授权部分 | BASE-01 | 进行中：[Issue](../records/2026-11-04-m0-issue-validation.md)保留 12 条 gap，[Release](../records/2026-11-04-m0-release-validation.md)保留 5 条，[OCI 切片](../records/2026-11-04-m0-oci-validation.md)保留 4 条。11 月 17 日确认首版保留和撤销边界并完成 OCI 定向实测。[arm64 私有工作流](../records/2026-11-24-m0-runner-arm64.md)已取得 SHA、run / attempt 和日志证据。分支、Tag、主动失败、取消 / 重跑与失联已有实际记录。单镜像与 Release 已按同一 SHA、run / attempt、Digest 和附件读回。 [arm64 单镜像与 Release 实测](../records/2026-11-24-m0-arm64-image-release.md) · [arm64 生命周期实测](../records/2026-11-24-m0-runner-lifecycle.md) · [收工回顾](../records/2026-11-17-day-review.md) |
| M0-04 | TOP-COMPAT / M0-S04 | 冻结首批 GitHub API / Action 样例及缺口决策 | M0-02、M0-03 | COMP-01 | 进行中：保留 [27 条差异 / 接口缺口](../architecture/github-compatibility.md#m0-现有差异基线)。GitHub 所有者、匿名、只读 PAT 与 Gitea 同源普通角色已有证据，GitHub 普通角色及未执行样例待验。arm64 同组取消已验证，job 权限验收失败，原生环境审批不支持。已核对[权限配置持久性与停用后的手动派发拒绝](../records/2026-11-24-m0-actions-settings.md)，原生运行时只读边界仍阻塞。[固定模板只读入口实测](../records/2026-11-24-m0-arm64-readgate.md)已取得外部拒绝、零新增和写者正向对照。单一列表模板的[调度前准入](../records/2026-11-30-m0-arm64-template-admission.md)已通过 arm64 手动派发实测，11 个负例均为零新增 run / job。所有者确认首版采用受控模板并明确拒绝依赖原生环境审批的工作流，[单字段负例](../records/2026-11-30-m0-arm64-environment-denial.md)已取得受控仓库三项拒绝和零新增 run / job 的证据。 [出口复核](../records/2026-11-30-m0-exit-review.md) · [arm64 权限与并发实测](../records/2026-11-24-m0-arm64-actions-policy.md)。G19 已取证个人协作者及[组织 team](../records/2026-11-17-m0-release-org-role-transitions.md)；G20 已取证[混合 PATCH 部分生效](../records/2026-11-17-m0-release-edit-fields.md)，G27 已定向补证。G26 / G27 的[首版承诺](../adr/0006-oci-authorization-and-digest-retention.md#first-release-oci-decisions)已确认，G24—G26 已完成[发布命名空间权限、实际清理及恢复短测](../records/2026-11-17-m0-oci-retention-validation.md)，真实 arm64 组合已取证，产品时间窗口待验。 [证据与补证入口](m0-validation.md#接续事项) |
| M1-01 | TOP-BASE | 最小 Go / React / OpenAPI / PostgreSQL / 工具链基础 | 上游依赖按 M0 出口；独立切片按[推进顺序](roadmap.md#外部取证等待期间的开发)先行 | BASE-02 | 已完成：本机实测 React 工作台经生成的 OpenAPI 客户端调用 Go 服务并读取隔离 PostgreSQL 就绪状态，独立迁移、配置错误和断连均有证据。 [集成记录](../records/2026-11-30-m1-web-foundation.md) |
| M1-02 | TOP-IAM | OIDC 会话、显式账号绑定、Token 保护与撤销 | M1-01 | IAM-01、IAM-02 | 进行中。OIDC 会话、显式绑定与解绑、独立资源只读授权、凭据加密与本地停用已验。真实工作台连续路径及两合成发行方的同主体同邮箱隔离已复核。Radish 发行方联测后置。缓存和后台失权随相应能力验收。 [阶段复核](../records/2026-12-07-m1-stage-review.md) · [解绑验证](../records/2026-12-07-m1-gitea-unbind.md) · [资源授权验证](../records/2026-12-07-m1-gitea-resource-read.md) · [接续事项](../status/current.md#m1-02-接续事项) |
| M1-03 | TOP-WORKBENCH | 项目 / 组件 / 仓库关联和代码只读页面 | M1-02 的资源只读授权 | REPO-01、UI-01 | 个人项目和代码只读切片已验。固定版 Gitea 上验证关联、重命名、转移、重名替换、失权与删除；桌面和窄屏覆盖主要交互。 [项目验证](../records/2026-12-07-m1-project-repositories.md) |
| M1-04 | TOP-BASE | 事件接收、持久化队列、去重与对账基础 | M1-01 | EVENT-01 | 单仓库分支切片已验。固定版 Gitea 原生推送可验签入队；已验重复和乱序、租约接管、漏投递周期恢复、服务重启和真实失权后有界失败。 [事件验证](../records/2026-12-07-m1-gitea-event-reconciliation.md) |
| M2-01 | TOP-WORKBENCH | Issue 列表、详情、创建、编辑、评论和状态 | M1-02 会话、绑定与资源只读授权，M1-03 组件仓库定位，写入另核 [Issue 写授权](../architecture/identity-access.md#issue-写授权) | ISSUE-01 | 已完成。只读列表和详情、独立写授权、普通用户创建、标题正文编辑及评论读取和发表已验。评论覆盖原文安全显示、实际失权、并发防重和超时回查。关闭与重开已验普通协作者、重复请求、并发、撤权和超时回读。 [状态实测](../records/2026-12-15-m2-issue-state.md) · [只读实测](../records/2026-12-11-m2-issue-read.md) · [创建实测](../records/2026-12-11-m2-issue-create.md) · [编辑实测](../records/2026-12-11-m2-issue-edit.md) · [评论实测](../records/2026-12-11-m2-issue-comments.md) |
| M2-02 | TOP-WORKBENCH | 标签 / 负责人 / 里程碑与并发 / 超时交互 | M2-01 | ISSUE-01、UI-01 | 进行中。已验标签和负责人的仓库目录、单项增删、改名或失权、并发及超时回读。里程碑已验分配、更换、清空、失效及回读。已验组合筛选、跨页、失效及撤权，个人仓库创建预设已验权限、回执升级与部分生效。下一步同版连续验收 ISSUE-01 和 UI-01。 [预设实测](../records/2026-12-15-m2-issue-presets.md) · [标签实测](../records/2026-12-15-m2-issue-labels.md) · [负责人实测](../records/2026-12-15-m2-issue-assignees.md) · [里程碑实测](../records/2026-12-15-m2-issue-milestones.md) · [筛选实测](../records/2026-12-15-m2-issue-filters.md) · [接续事项](../status/current.md#m2-02-接续事项) |
| M3-01 | TOP-COMPAT | 工作流触发、运行 / job、取消 / 重跑、日志下载 | M1 会话、仓库定位、事件对账和本路径失权处理，另核 [Runner 准入](m0-s01-baseline.md#runner-resumption)、目标工作流与普通用户权限 | BUILD-01 | 待开始。Actions 用户授权、撤权处理、工作流关联与隔离 Runner 条件未齐。 [开工评估](../records/2026-12-15-m2-issue-state.md#m3-01-开工评估) |
| M3-02 | TOP-DELIVERY | OCI 镜像来源、Digest、包权限与缺失检测 | M3-01 | ART-01 | 待开始 |
| M3-03 | TOP-COMPAT | 首批 Action 矩阵及不支持字段行为 | M0-04、M3-01 | COMP-01、COMP-02 | 待开始 |
| M3-04 | TOP-COMPAT | GitHub API 子集 / Token 映射 / Webhook 兼容入口 | M0-04、M2-01 | COMP-03 | 待开始 |
| M4-01 | TOP-DELIVERY | 多组件清单、草稿 Release、附件与发布前校验 | M3 | REL-01 | 待开始 |
| M4-02 | TOP-DELIVERY | 发布幂等、未知结果、部分失败及崩溃恢复 | M4-01 | REL-02 | 待开始 |
| M5-01 | TOP-DELIVERY | 环境、授权、锁与固定工作流派发关联 | M4 | DEP-01、SEC-01 | 待开始 |
| M5-02 | TOP-DELIVERY | 测试 / 生产 Compose 部署、健康、回退与迁移边界 | M5-01 | DEP-02 | 待开始 |
| M6-01 | TOP-OPS | 固定镜像发行、运行时配置与干净安装 | M1—M5 | OPS-01 | 待开始 |
| M6-02 | TOP-OPS | 迁移失败注入、同批备份及隔离恢复演练 | M6-01 | OPS-02 | 待开始 |
| M6-03 | TOP-OPS | Gitea / Runner 升级契约及完整链路回归 | M6-01 | UPG-01 | 待开始 |
| M6-04 | TOP-OPS | 随包声明、依赖 / 镜像清单、来源和正式许可 | M6-01 | LIC-01 | 待开始 |
| M6-05 | TOP-OPS | 完整用户场景与交付文档收尾 | 全部首版任务 | E2E-01 | 待开始 |

每项实际执行后在 records 保存证据并在本表添加链接。P0 的记录见[规划建立记录](../records/2026-10-29-planning-bootstrap.md)。当前下一步与授权停止线见[current](../status/current.md)。

2026-11-01 已细化 M0-S01—M0-S04，并从静态准备推进至本机真实上游部分取证；详细状态以上表为准。部分协议证据不等于整项产品验收通过，Runner 暂不启动，M0 不因本批完成而晋级。

## 2026-11-10 收口接续

本次只确认执行顺序，表内 M0-01—M0-04 均保持进行中，无新增运行结果或阶段通过。按[M0 四批](m0-validation.md#closeout-batches)和[出口](acceptance.md#m0-exit)推进，不新增任务 ID。

- M0-01：固定实际工作流平台、job 输入与运行权限，再依据全阶段证据最终冻结；候选表与 arm64 协议验证不代替 amd64 工作流。
- M0-02：沿既有授权与原生撤销证据，按选定承诺补直接影响安全的缺口；产品会话 / 停用仍归 M1。
- M0-03：UTM arm64 专用 VM 已完成第一次私有工作流派发，成功核对真实 SHA、run / attempt、job 与日志，资源已清理。第二批已取得触发与生命周期记录。第三批已用 rootless BuildKit 打通两个私有命名空间和 Release，下一步按 M0 出口评审支持子集。原生 amd64 对照独立待验。 [arm64 单镜像与 Release 实测](../records/2026-11-24-m0-arm64-image-release.md) · [arm64 生命周期实测](../records/2026-11-24-m0-runner-lifecycle.md) · [arm64 首条私有工作流](../records/2026-11-24-m0-runner-arm64.md)
- M0-04：已完成 [G24—G26 隔离取证](../records/2026-11-17-m0-oci-retention-validation.md)，G27 复用已取得的原 PAT 交换拒绝与旧 Bearer 换发证据。COMP-01 已通过 [GitHub 测试仓库只读预检](../records/2026-11-17-m0-rest-evidence-review.md)，普通写者与移除协作者后的访问待验证。G22 已完成 [发布和超时回读隔离实测](../records/2026-11-17-m0-release-publication-readback.md#固定版-gitea-隔离实测)。G23 已完成[正向前检](../records/2026-11-17-m0-release-target-preflight.md#固定版-gitea-隔离复测)和[目标 404 时零 PATCH 的隔离实测](../records/2026-11-24-m0-runner-platform-and-g23.md#g23-目标提交缺失)。其余项目按[差异分组](../architecture/github-compatibility.md#closeout-disposition)推进。

当前按单人、单台 Mac 安排 M0，M0 取证顺序见[接续事项](m0-validation.md#接续事项)。arm64 已取得手动派发、生命周期与单镜像 Release 证据，M0 继续进行。每批保留资源上限、失败去向与实际证据；满足阶段出口后交接原 M1，未满足则登记具名阻塞，不新增采用准备任务。
