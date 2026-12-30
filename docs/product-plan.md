---
maintenance: living
status: partial
statusNote: 首版分期实施，任务和验收证据见规划索引。
---

# 产品规划

本规划于 2026-10-29 建立，2026-11-01 完成层级整合。本文定义首版目标与范围，实际交付和待验事项见[当前状态](status/current.md)与[任务清单](planning/tasks.md)。

## 定位

RadishForge（萝卜锻坊）是从代码到可交付版本的自托管研发工作台。以 Gitea 管理 Git 与研发事实，以独立 Go 服务组织发布与部署，以 TypeScript / React 提供统一入口。适用于个人开发者和小型工程团队，也考虑客户私有化安装。

首个完整场景：开发者推送一个 Tag，构建五个服务镜像，将精确 Digest 和提交关联为一个 Release，在工作台明确发起测试部署，验证后将同一组制品晋级生产。镜像数量是验收样例，不是产品硬编码限制。

## 首版范围

下表列出直接承接首版能力的任务。跨领域的工程基础、上游组合与仓库治理由 [TOP-BASE 和 TOP-GOV](planning/topics.md#大专题与阶段对应)统一承接。每项实际覆盖范围见[验收矩阵](planning/acceptance.md)。

| 领域 | 首版目标 | 保留的原生入口 / 后续范围 | 牵头专题 · 任务 · 验收 |
| --- | --- | --- | --- |
| 登录与身份 | 标准 OIDC；Gitea OAuth 授权；显式绑定账号与撤销 | SCIM、复杂企业目录同步后续评估 | TOP-IAM · M0-02、M1-02 · IAM-01、IAM-02 |
| 项目与代码 | 关联一个或多个仓库，文件阅读、分支、Tag、提交、[只读 PR 摘要](architecture/workbench-and-issues.md#pr-summary) | 复杂 Diff、行内评审、冲突处理、保护规则使用 Gitea | TOP-WORKBENCH · M1-03 · REPO-01、UI-01 |
| Issue | 列表、筛选、详情、创建、编辑、评论、开关状态、标签、负责人、里程碑与创建预设 | 跨仓库看板、复杂工作项层级后续评估 | TOP-WORKBENCH · M2-01、M2-02 · ISSUE-01、UI-01 |
| CI / Actions | 事件构建、手动触发、状态、任务、取消、重跑、日志下载 | 原生实时日志与复杂排查入口；精确兼容范围另验收 | TOP-COMPAT · M3-01 · BUILD-01、IAM-02 |
| 镜像与制品 | OCI 推拉、版本与 Digest、来源提交与构建关联、受控保留和授权停用 | 独立企业 Registry、高级保留策略后续评估 | TOP-DELIVERY · M3-02 · ART-01、IAM-02 |
| Release | 草稿、说明、附件、多组件清单、发布前检查、失败恢复 | 不以 Tag 存在或单个镜像完成判定全部发布成功 | TOP-DELIVERY · M4-01、M4-02 · REL-01、REL-02 |
| CD | 测试 / 生产环境、手动生产部署、Compose、健康检查、历史与回退记录 | 多级审批、Kubernetes、渐进发布、高可用后续评估 | TOP-DELIVERY · M5-01、M5-02 · DEP-01、DEP-02、SEC-01 |
| 安装与运维 | 固定镜像、运行时配置、备份、迁移、恢复、底座升级演练 | 不要求在线依赖兄弟产品 | TOP-OPS · M6-01、M6-02、M6-03、M6-04、M6-05 · OPS-01、OPS-02、UPG-01、LIC-01、E2E-01 |
| GitHub 兼容 | 工作流 / Action、API / Webhook、权限语义分层验证 | 全面 GitHub API、GraphQL、Apps、官方 Runner 协议不列首版承诺 | TOP-COMPAT · M0-04、M3-03、M3-04 · COMP-01、COMP-02、COMP-03 |

## 家族分工

- RadishForge：代码、构建、制品、版本、部署结果。
- RadishNexus：讨论、决策、协作文档及团队协作。双方通过链接和事件关联，不复制一套 Issue 权威数据。
- Radish：可以作为 OIDC 身份提供方；工作台按标准 OIDC 合同接入，Radish 发行方联测后置。
- RadishInk：参考其上游来源治理和运行时配置模式，不继承编辑器功能与部署限制。
- RadishX：提供家族名称与品牌参考；`forge.radishx.com` 仅为候选地址，本轮不修改其项目矩阵或 DNS。

## 规划与执行关系

本文管理产品目标与范围，[路线图](planning/roadmap.md)管理阶段、优先级和依赖；[专题索引](planning/topics.md)按能力连接既有设计和子专题，子专题定义可交付范围、失败边界、任务与验收。专题可跨多个阶段，不把 M0—M6 当作能力目录。

[M0 底座可行性验证](planning/m0-validation.md)决定支持组合和适配边界。工程与工作台功能按实际依赖逐项推进，完整阶段另按[验收矩阵](planning/acceptance.md)评审。近期执行顺序见[当前状态](status/current.md#下一步)，已实现的范围与证据见[任务清单](planning/tasks.md)。

## 成功标准

新用户能通过 OIDC 登录、绑定 Gitea 账号、处理 Issue，并将一次提交追踪至构建、镜像、Release 和环境部署。失权、失败、取消、部分完成与状态未知均有清楚表现；从备份恢复后仍能解释“当前环境运行哪个版本”。具体通过条件见[验收矩阵](planning/acceptance.md)。

## 非目标与待决定项

首版不重写 Git 存储、流水线执行器和完整代码评审 UI，不直接耦合 Gitea 数据库，不做公有云多租户计费或超大规模调度。

M0 已冻结[开发用 arm64 组合](planning/m0-s01-baseline.md#首批组合与支持边界)和[首批兼容样例及差异](architecture/github-compatibility.md)。GitHub 普通角色对照是[对应兼容能力的声明前置条件](planning/acceptance.md#github-role-evidence)，未取证的行为保持待验证。部署宿主与额外平台在发布准备期逐一验证。原创代码适用[项目许可证](../LICENSE)，分发前核对实际交付物。首个客户交付渠道及真实域名由所有者决定。
