# 文档索引

接续开发先读[当前状态与停止线](status/current.md)，再查[专题](planning/topics.md)、[任务](planning/tasks.md)和[验收标准](planning/acceptance.md)。首次了解项目可从[产品范围](product-plan.md)与[架构图](architecture/architecture-map.html)开始。

## 产品与架构

- [产品规划](product-plan.md)
- [架构与进度图（离线 HTML）](architecture/architecture-map.html) · 模块树、上下游与验证依据
- [总体架构](architecture/overview.md)
- [领域模型与权威数据](architecture/domain-model.md)
- [OIDC、账号绑定与访问控制](architecture/identity-access.md)
- [React 工作台与 Issue](architecture/workbench-and-issues.md)
- [GitHub 兼容策略](architecture/github-compatibility.md)
- [构建、镜像、Release 与部署](architecture/delivery-flow.md)
- [自部署与恢复](deployment/strategy.md)

## 开发与治理

- [开发原则](development/principles.md)
- [验证分层](development/validation.md)
- [协作与授权](governance/collaboration.md)
- [仓库、分支与 CI](governance/repository-governance.md)
- [Rulesets 与远端设置](governance/rulesets.md)
- [本地治理检查](../scripts/README.md)
- [安全报告](../SECURITY.md)与[协作行为](../CODE_OF_CONDUCT.md)
- [文档治理](governance/documentation.md)：三级规划职责、专题最小内容、单一状态来源与分期验收口径。
- [文档编写标准与规范](STANDARDS.md)
- [上游与许可](governance/upstream-and-licensing.md)
- [产品版本与发行标识](governance/versioning.md)

## 推进与证据

- [当前状态与下一步](status/current.md#下一步)
- [路线图](planning/roadmap.md)
- [专题与子专题索引](planning/topics.md)
- [M0 底座可行性子专题计划](planning/m0-validation.md)
- [M0-S01 候选组合与隔离验证方案](planning/m0-s01-baseline.md)
- [M0 本机上游配置与操作](../tests/contracts/gitea-upstream/README.md)
- [阶段任务](planning/tasks.md)
- [验收矩阵](planning/acceptance.md)

## 决策与历史证据

- [按主题和日期查阅记录、失败批次与配套数据](records/README.md)
- [ADR 0001：底座与扩展边界](adr/0001-foundation.md)
- [ADR 0002：分支、PR 与分阶段保护](adr/0002-repository-governance.md)
- [ADR 0003：Gitea 授权组合与在线复核](adr/0003-gitea-authorization-profiles.md)
- [ADR 0004：Issue 输入校验与写入结果对账](adr/0004-issue-validation-and-reconciliation.md)
- [ADR 0005：Release 授权、固定引用与附件对账](adr/0005-release-authorization-and-reconciliation.md)
- [ADR 0006：OCI 授权、Digest 保留与未知上传](adr/0006-oci-authorization-and-digest-retention.md)
- [来源核查](references/source-review.md)与下列参考资料均以各自核查日期为限
- [五个兄弟项目治理提炼](references/governance-review.md)
