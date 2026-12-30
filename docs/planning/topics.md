---
maintenance: living
---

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
| TOP-BASE 底座与工程基础 | [总体架构](../architecture/overview.md)、[领域模型](../architecture/domain-model.md)、[上游来源](../governance/upstream-and-licensing.md)；独立底座、公开协议、工具链、自有事实和事件基础 | M0-01、M0-03、M1-01、M1-04 | BASE-01、BASE-02、EVENT-01 |
| TOP-IAM 身份与访问 | [身份与访问](../architecture/identity-access.md)；OIDC、会话、显式绑定、Token 生命周期与真实用户权限 | M0-02、M1-02 | IAM-01、IAM-02 |
| TOP-WORKBENCH 项目、工作台与 Issue | [工作台与 Issue](../architecture/workbench-and-issues.md)、领域模型；项目关联、仓库只读、PR 摘要、Issue 主路径和完整交互 | M1-03、M2-01、M2-02 | REPO-01、UI-01、ISSUE-01 |
| TOP-COMPAT Actions 与 GitHub 兼容 | [GitHub 兼容](../architecture/github-compatibility.md)；工作流执行、API / Webhook 和权限语义分别取证 | M0-04、M3-01、M3-03、M3-04 | COMP-01、BUILD-01、IAM-02、COMP-02、COMP-03 |
| TOP-DELIVERY 制品、发布与部署 | [交付链路](../architecture/delivery-flow.md)；OCI 来源、不可变清单、发布恢复、受控部署及回退记录 | M3-02、M4-01、M4-02、M5-01、M5-02 | ART-01、IAM-02、REL-01、REL-02、DEP-01、SEC-01、DEP-02 |
| TOP-OPS 自部署与生命周期 | [部署与恢复](../deployment/strategy.md)、[许可](../governance/upstream-and-licensing.md)；独立安装、迁移、备份、恢复、升级和发行声明 | M6-01、M6-02、M6-03、M6-04、M6-05 | OPS-01、OPS-02、UPG-01、LIC-01、E2E-01 |
| TOP-GOV 开发与仓库治理 | [开发原则](../development/principles.md)、[仓库治理](../governance/repository-governance.md)、[Rulesets](../governance/rulesets.md)、[文档治理](../governance/documentation.md)；协作、Git、真实 CI 与证据管理 | P0-01、P0-02、P0-03、P0-04、P0-05、P0-06、P0-07、G0-01、G0-02、G0-03 | DOC-01、GOV-01、GOV-04、GOV-02、GOV-03 |

跨专题依赖：IAM 使用 BASE 确认的接口；WORKBENCH 使用 IAM 的身份与权限；COMPAT 的真实构建为 DELIVERY 提供来源；DELIVERY 的清单与权限成立后才执行 CD；OPS 以已实现能力开展安装与恢复验收。G0 可独立于 M0 推进。主线 CI 使用 G0-02 已启用的基础保护，行为验收见 [G0-03 记录](../records/2026-11-24-candidate-quality.md)。

## 近期子专题

先看[当前顺位](../status/current.md#下一步)，再按下表定位设计与实测。任务依赖见[任务表](tasks.md)，范围与通过标准见[验收矩阵](acceptance.md)。M0 和 [M1–M2](#workbench-slices) 复用原编号。

## 近期状态与验收读取链

| M0 任务 | 子专题与设计 | 牵头 / 协同 | 验收 | 证据与交付边界 |
| --- | --- | --- | --- | --- |
| M0-01 | [M0-S01 组合与隔离准备](m0-validation.md#m0-s01底座组合与隔离验证准备) | TOP-BASE / OPS、GOV | BASE-01 来源与环境 | [来源](../records/2026-11-01-m0-s01-review.md)、[本机结果](../records/2026-11-01-m0-local-validation.md)与[已冻结的 arm64 开发组合](m0-s01-baseline.md#首批组合与支持边界)分列，发行环境另验 |
| M0-02 | [M0-S02 身份与私有权限](m0-validation.md#m0-s02身份与私有权限可行性) | TOP-IAM / BASE | IAM-01、IAM-02 上游部分 | [受控 scope](../records/2026-11-01-m0-auth-profile-validation.md)、[生命周期与负例](../records/2026-11-04-m0-lifecycle-validation.md)和[授权决定](../adr/0003-gitea-authorization-profiles.md)。产品会话与停用归 M1 |
| M0-03 | [M0-S03 Issue 与交付接口](m0-validation.md#m0-s03issue-与交付接口最小验证) | TOP-BASE / WORKBENCH、COMPAT、DELIVERY | BASE-01 最小操作 | [Issue](../records/2026-11-04-m0-issue-validation.md)、[Release](../records/2026-11-04-m0-release-validation.md)、[OCI](../records/2026-11-04-m0-oci-validation.md)、[生命周期](../records/2026-11-24-m0-runner-lifecycle.md)、[单镜像组合](../records/2026-11-24-m0-arm64-image-release.md)。五组件和 CD 另验 |
| M0-04 | [M0-S04 兼容与缺口](m0-validation.md#m0-s04首批兼容范围与缺口决策) | TOP-COMPAT / IAM、DELIVERY | COMP-01 样例与差异 | [差异基线](../architecture/github-compatibility.md#m0-现有差异基线)与[阶段复评](../records/2026-12-30-stage-review.md)记录首批边界。GitHub 普通角色对照按[声明条件](acceptance.md#github-role-evidence)补验 |

M0 沿用[四批顺序](m0-validation.md#closeout-batches)、[阻塞清单](m0-validation.md#closeout-blockers)、[Runner 准入](m0-s01-baseline.md#runner-resumption)和[六项出口](acceptance.md#m0-exit)。治理收尾按[Rulesets 验收方案](../governance/rulesets.md)分别核对 G0-02 的安全报告渠道与独立账号行为、G0-03 的主线必需检查和失败传播。

<a id="workbench-slices"></a>

## M1–M2 工作台子专题

| M1–M2 任务 | 设计与交付 | 牵头 / 协同 | 验收 | 证据与分期 |
| --- | --- | --- | --- | --- |
| M1-01 | [工程基础与接口](../architecture/overview.md#接口) | TOP-BASE / WORKBENCH | BASE-02 | [工程集成](../records/2026-11-30-m1-web-foundation.md)覆盖 Go、生成客户端、React、独立迁移与就绪检查。安装归 M6 |
| M1-02 | [会话与绑定](../architecture/identity-access.md#登录流程)、[授权停用](../architecture/identity-access.md#资源只读授权与本地停用) | TOP-IAM / BASE | IAM-01、IAM-02 | [授权](../records/2026-12-07-m1-gitea-resource-read.md)与[解绑](../records/2026-12-07-m1-gitea-unbind.md)分列产品与上游状态。[已接入路径复核](../records/2026-12-30-m1-access-review.md)覆盖读取与写后回查。[真实权限](../records/2026-12-30-m1-permission-validation.md)分验工作台停用、私库撤权和后台排队后失权 |
| M1-03 | [项目与代码](../architecture/workbench-and-issues.md#个人项目与代码只读)、[PR 摘要](../architecture/workbench-and-issues.md#pr-summary) | TOP-WORKBENCH / IAM | REPO-01、UI-01 | [项目验证](../records/2026-12-07-m1-project-repositories.md)覆盖稳定 ID、改名、转移、删除、失权与原生链接。[只读 PR 摘要](../records/2026-12-30-m1-pull-summary.md)覆盖目标仓库、状态、分页、团队权限与键盘跳转 |
| M1-04 | [事件与对账](../architecture/overview.md#首个事件与对账切片) | TOP-BASE / IAM | EVENT-01 | [单仓库分支](../records/2026-12-07-m1-gitea-event-reconciliation.md)覆盖去重、漏投与失权。[故障恢复复核](../records/2026-12-21-m1-event-review.md)与[隔离库补验](../records/2026-12-30-m1-event-recovery.md)覆盖提交顺序、租约接管与末次失败重查。构建等消费者独立核对终态 |
| M2-01 | [读取](../architecture/workbench-and-issues.md#组件-issue-只读入口)、[创建](../architecture/workbench-and-issues.md#创建-issue-与核对结果)、[编辑](../architecture/workbench-and-issues.md#编辑-issue-标题与正文)、[评论](../architecture/workbench-and-issues.md#issue-评论与提交回查)、[关闭与重开](../architecture/workbench-and-issues.md#关闭与重开-issue) | TOP-WORKBENCH / IAM、BASE | ISSUE-01 主路径 | [读写与评论](../records/2026-12-11-day-review.md)、[状态](../records/2026-12-15-m2-issue-state.md)。区分正文版本与稳定 Issue ID，合验归 M2-02 |
| M2-02 | [标签](../architecture/workbench-and-issues.md#仓库标签)、[负责人](../architecture/workbench-and-issues.md#负责人分配与移除)、[里程碑](../architecture/workbench-and-issues.md#里程碑分配更换与清空)、[筛选](../architecture/workbench-and-issues.md#issue-列表筛选)、[预设](../architecture/workbench-and-issues.md#创建时预设分类) | TOP-WORKBENCH / IAM、BASE | ISSUE-01、UI-01 | [分项与限制](../records/2026-12-15-day-review.md)、[同版连续验收](../records/2026-12-21-m2-issue-continuity.md)。个人私库 ISSUE-01 已验，UI-01 按[模拟键鼠场景](../records/2026-12-21-m2-issue-keyboard.md)完成 |

## 后续子专题清单

TOP-WORKBENCH 与 TOP-IAM 按 IAM-02、ISSUE-01 和 UI-01 补验了[组织私库 Issue 单元撤权](../records/2026-12-30-m2-issue-unit.md)。[继承标签](../records/2026-12-30-m2-inherited-labels.md)按现有授权只读展示，仓库标签单项增删须保护已有集合。个人私库[互斥标签多选预设](../records/2026-12-30-m2-exclusive-presets.md)已验写前拒绝、草稿修正、降权和写后回查。

M3 暂不启动。恢复评审时按 [M3-01 开工条件](../status/current.md#m3-01-entry)核对目标工作流、普通用户 Actions 权限和撤权、源码 SHA 到 run / attempt / job 的关联及隔离 Runner。分支对账凭据和 Issue 写授权均不可替代。M3-02 再核对同源制品与 [G26 / G27](../adr/0006-oci-authorization-and-digest-retention.md#first-release-oci-decisions)。M3-03 复验入选样例，M3-04 的 Issue 兼容入口另依赖 M2-01。

M4 核对[发布与恢复](../architecture/delivery-flow.md#完整链路)，M5 在清单和授权成立后验证部署与回退，M6 核对安装、升级、许可和[恢复](../deployment/strategy.md#失败与恢复)。临近实施再细分场景，授权、审计和失败结果随各阶段验收。
