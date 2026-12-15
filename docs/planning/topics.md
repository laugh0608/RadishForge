# 专题与子专题索引

本页连接整体规划、能力专题和可交付子专题，不另建任务状态表。产品范围以[产品规划](../product-plan.md)为准，推进顺序以[路线图](roadmap.md)为准，任务状态只维护在[任务清单](tasks.md)，通过标准维护在[验收矩阵](acceptance.md)。

查看模块树、跨专题输入与各节点证据，可直接打开[架构与进度图](../architecture/architecture-map.html)。

## 层级与读取方式

| 层级 | 管理内容 | 正式入口 |
| --- | --- | --- |
| 整体规划 | 产品目标、首版范围、优先级与阶段出口 | 产品规划、路线图 |
| 大专题 | 能力边界、权威数据、跨阶段依赖与子专题清单 | 本页路由到既有架构 / 治理专题 |
| 子专题 | 一个明确功能或工作包的输入、方案、成功 / 失败边界及分期任务与验收 | 近期子专题计划或稳定章节；远期临近实施再展开 |
| 执行与证据 | 任务状态、当前重点、已执行结果与限制 | tasks、current、records |

M0—M6 是时间与依赖维度，专题是能力维度，两者不是同一棵目录。一个专题可以跨阶段，一个跨能力子专题也可以关联多个专题；每项任务只指定一个牵头专题，协同关系通过链接表达。

读取近期工作时，从 [current](../status/current.md) 进入活跃或下一项子专题，再按需读取其设计依据、任务和验收。历史来源和长输出需要追溯时再读 records / references。子专题允许分期，任务和实施切片不另立专题层级；每个子专题保留一个牵头大专题，其他关联列为协同。最小内容、状态语义与完成口径见[文档治理](../governance/documentation.md)。

## 大专题与阶段对应

下列 ID 为稳定路由标识，不代表新增业务模块。各设计正文继续在原文件维护。

| 专题 | 能力边界与设计入口 | 阶段 / 任务 | 验收 |
| --- | --- | --- | --- |
| TOP-BASE 底座与工程基础 | [总体架构](../architecture/overview.md)、[领域模型](../architecture/domain-model.md)、[上游来源](../governance/upstream-and-licensing.md)；独立底座、公开协议、工具链、自有事实和事件基础 | M0-01、M0-03；M1-01、M1-04 | BASE-01、BASE-02、EVENT-01 |
| TOP-IAM 身份与访问 | [身份与访问](../architecture/identity-access.md)；OIDC、会话、显式绑定、Token 生命周期与真实用户权限 | M0-02；M1-02 | IAM-01、IAM-02 |
| TOP-WORKBENCH 项目、工作台与 Issue | [工作台与 Issue](../architecture/workbench-and-issues.md)、领域模型；项目关联、仓库只读、Issue 主路径和完整交互 | M1-03；M2-01、M2-02 | REPO-01、ISSUE-01、UI-01 |
| TOP-COMPAT Actions 与 GitHub 兼容 | [GitHub 兼容](../architecture/github-compatibility.md)；工作流执行、API / Webhook 和权限语义分别取证 | M0-04；M3-01、M3-03、M3-04 | BUILD-01、COMP-01、COMP-02、COMP-03 |
| TOP-DELIVERY 制品、发布与部署 | [交付链路](../architecture/delivery-flow.md)；OCI 来源、不可变清单、发布恢复、受控部署及回退记录 | M3-02；M4-01、M4-02；M5-01、M5-02 | ART-01、REL-01、REL-02、DEP-01、DEP-02、SEC-01 |
| TOP-OPS 自部署与生命周期 | [部署与恢复](../deployment/strategy.md)、[许可](../governance/upstream-and-licensing.md)；独立安装、迁移、备份、恢复、升级和发行声明 | M6-01—M6-05 | OPS-01、OPS-02、UPG-01、LIC-01、E2E-01 |
| TOP-GOV 开发与仓库治理 | [开发原则](../development/principles.md)、[仓库治理](../governance/repository-governance.md)、[Rulesets](../governance/rulesets.md)、[文档治理](../governance/documentation.md)；协作、Git、真实 CI 与证据管理 | P0；G0-01—G0-03，贯穿后续阶段 | DOC-01、GOV-01—GOV-04 |

跨专题依赖：IAM 使用 BASE 确认的接口；WORKBENCH 使用 IAM 的身份与权限；COMPAT 的真实构建为 DELIVERY 提供来源；DELIVERY 的清单与权限成立后才执行 CD；OPS 以已实现能力开展安装与恢复验收。G0 可独立于 M0 推进。主线 CI 使用 G0-02 已启用的基础保护，行为验收见 [G0-03 记录](../records/2026-11-24-candidate-quality.md)。

## 近期子专题

底座验证的四项工作见[M0 子专题计划](m0-validation.md)，工作台开发见[M1–M2 子专题](#workbench-slices)。子专题 ID 用于范围和证据关联；原任务 / 验收 ID 保持不变。

| 子专题 | 牵头 / 协同专题 | 任务 / 验收 | 交付边界 |
| --- | --- | --- | --- |
| [M0-S01 底座组合与隔离验证准备](m0-s01-baseline.md) | TOP-BASE；TOP-OPS、TOP-GOV | M0-01 / BASE-01 的版本、来源与环境部分 | 候选版本、Digest、来源许可、最小工具链和隔离执行方案；全阶段取证后才能最终冻结支持组合 |
| M0-S02 身份与私有权限可行性 | TOP-IAM；TOP-BASE | M0-02 / IAM-01、IAM-02 的上游部分 | OIDC / OAuth、账号标识与绑定前提、scope、普通用户权限及撤权证据；不冒充工作台会话验收 |
| M0-S03 Issue 与交付接口最小验证 | TOP-BASE；TOP-WORKBENCH、TOP-COMPAT、TOP-DELIVERY | M0-03 / BASE-01 | 真实 Issue、Actions、OCI、Release 最小操作及失败结果；不冒充完整产品或 CD |
| M0-S04 首批兼容范围与缺口决策 | TOP-COMPAT；TOP-IAM、TOP-DELIVERY | M0-04 / COMP-01 的样例和差异基线 | 固定样例、版本、预期和差异处理；未运行项保持待验证，M3 完成兼容验收 |

M0 收口顺序由[M0 四批计划](m0-validation.md#closeout-batches)承载，必要阻塞见[范围边界](m0-validation.md#closeout-blockers)，Runner 准入见[分步恢复](m0-s01-baseline.md#runner-resumption)，阶段通过条件见[验收出口](acceptance.md#m0-exit)。OCI 首版承诺及后续验收见[ADR 0006](../adr/0006-oci-authorization-and-digest-retention.md#first-release-oci-decisions)。

治理收尾复用[Rulesets 启用与验收方案](../governance/rulesets.md)：G0-02 补安全报告渠道与独立权限 / PR 行为证据；G0-03 已在同一主线规则上验收必需检查与聚合失败传播。两项的状态以 tasks 为准。

## 近期状态与验收读取链

本表只登记来源，不维护第二份任务状态。各 TOP-* 的本期完成条件由上表关联的阶段任务、验收及跨专题依赖共同确定；M0 部分上游证据不能关闭 M1—M6 的产品验收。

| 子专题 | 阶段 / 设计范围 | 唯一任务状态 | 验收标准 | 实际证据入口 |
| --- | --- | --- | --- | --- |
| M0-S01 | M0；[准备与冻结范围](m0-validation.md#m0-s01底座组合与隔离验证准备)、[候选方案](m0-s01-baseline.md) | [tasks](tasks.md)：M0-01 | [矩阵](acceptance.md)：BASE-01 的来源 / 环境部分 | [来源](../records/2026-11-01-m0-s01-review.md)、[本机结果](../records/2026-11-01-m0-local-validation.md) |
| M0-S02 | M0；[身份 / 权限范围](m0-validation.md#m0-s02身份与私有权限可行性) | [tasks](tasks.md)：M0-02 | [矩阵](acceptance.md)：IAM-01 / IAM-02 的上游部分 | [首轮 scope 差异](../records/2026-11-01-m0-local-validation.md)、[受控组合与生命周期](../records/2026-11-01-m0-auth-profile-validation.md)、[生命周期差异定位与负例](../records/2026-11-04-m0-lifecycle-validation.md)、[ADR 0003](../adr/0003-gitea-authorization-profiles.md) |
| M0-S03 | M0；[Issue 与交付接口](m0-validation.md#m0-s03issue-与交付接口最小验证) | [tasks](tasks.md)：M0-03 | [矩阵](acceptance.md)：BASE-01 | [Issue](../records/2026-11-04-m0-issue-validation.md)、[Release](../records/2026-11-04-m0-release-validation.md)、[OCI 取证](../records/2026-11-04-m0-oci-validation.md)、[arm64 Runner 生命周期](../records/2026-11-24-m0-runner-lifecycle.md)、[单镜像与 Release](../records/2026-11-24-m0-arm64-image-release.md)及 ADR 0004—0006，原始缺口见 M0-S04 |
| M0-S04 | M0；[兼容范围与缺口](m0-validation.md#m0-s04首批兼容范围与缺口决策) | [tasks](tasks.md)：M0-04 | [矩阵](acceptance.md)：COMP-01 的样例 / 差异部分 | [差异基线](../architecture/github-compatibility.md#m0-现有差异基线)与[各切片证据和补证入口](m0-validation.md#接续事项)，完整样例冻结 / 缺口决定尚未完成 |

任务已实现、待验收或已完成的语义分别见[状态词](../governance/documentation.md#状态词)。S01 准备、S02 身份 / 权限、S03 Issue / Actions / OCI / Release 可分批取证，整项完成必须覆盖本计划要求的全部范围；S04 的样例冻结不代替 M3 完整兼容验收。

<a id="workbench-slices"></a>

## M1–M2 工作台子专题

下表连接现有设计、[任务与开工依赖](tasks.md)和[验收标准](acceptance.md)，即时顺位见[当前状态](../status/current.md#m2-01-接续事项)。

| 牵头专题 | 设计与交付边界 | 任务与验收 |
| --- | --- | --- |
| TOP-BASE | [服务与接口](../architecture/overview.md#接口)、[事件与对账](../architecture/overview.md#首个事件与对账切片) | M1-01 / BASE-02、M1-04 / EVENT-01 |
| TOP-IAM | [会话、绑定与解绑](../architecture/identity-access.md#登录流程)、[资源授权和停用](../architecture/identity-access.md#资源只读授权与本地停用) | M1-02 / IAM-01、IAM-02 |
| TOP-WORKBENCH | [个人项目与仓库浏览](../architecture/workbench-and-issues.md#个人项目与代码只读)、[Issue 读取](../architecture/workbench-and-issues.md#组件-issue-只读入口)、[创建与回查](../architecture/workbench-and-issues.md#创建-issue-与核对结果)、[编辑](../architecture/workbench-and-issues.md#编辑-issue-标题与正文)、[评论](../architecture/workbench-and-issues.md#issue-评论与提交回查)、[关闭与重开](../architecture/workbench-and-issues.md#关闭与重开-issue)、[仓库标签](../architecture/workbench-and-issues.md#仓库标签)、[负责人](../architecture/workbench-and-issues.md#负责人分配与移除)、[里程碑分配、更换与清空](../architecture/workbench-and-issues.md#里程碑分配更换与清空)、[Issue 列表筛选](../architecture/workbench-and-issues.md#issue-列表筛选)、[创建预设](../architecture/workbench-and-issues.md#创建时预设分类)、[连续验收](../status/current.md#m2-02-接续事项) | M1-03 / REPO-01、M2-01 和 M2-02 / ISSUE-01，交互另核 UI-01 |

## 后续子专题清单

M3–M6 按实际进入条件细化。涉及构建与制品时，先核对从源码 SHA 到具体运行和制品的关联，沿用既有[交付设计](../architecture/delivery-flow.md#完整链路)。

| 牵头专题 | 待展开范围 | 对应任务 |
| --- | --- | --- |
| TOP-COMPAT | 构建运行与日志；Action / 权限样例；兼容 REST / Webhook 子集 | M3-01、M3-03、M3-04 |
| TOP-DELIVERY | OCI 来源与包权限；多组件清单；发布幂等与恢复；部署授权与环境锁；健康、晋级与回退 | M3-02、M4-01、M4-02、M5-01、M5-02 |
| TOP-OPS | 干净安装；备份迁移与恢复；底座升级；随包声明；完整用户场景 | M6-01—M6-05 |

跨阶段通过标准仍按验收矩阵执行。M0 的协议证据可作为 M1—M6 的输入，不能代替自有实现、浏览器交互、完整恢复或生产验证。
