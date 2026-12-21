---
maintenance: living
---

# 领域模型与权威数据

自有库保存迁移账本、OIDC 登录事务、工作台会话、Gitea 绑定、按用途区分的授权、个人项目与组件、事件回执、对账工作及 Issue 写入回执。登录事务、会话与 OAuth 回调通过随机标识摘要定位，会话身份键为 `issuer + sub`。 [初始迁移](../../migrations/0001_schema.sql) · [会话迁移](../../migrations/0002_identity_sessions.sql) · [绑定迁移](../../migrations/0003_gitea_bindings.sql) · [资源授权迁移](../../migrations/0004_gitea_resource_grants.sql) · [项目迁移](../../migrations/0005_projects.sql) · [事件迁移](../../migrations/0006_gitea_events.sql)

## 权威来源

| 事实 | 权威来源 | 自有存储 |
| --- | --- | --- |
| Gitea 用户、组织、仓库、提交、Issue、评论、PR | Gitea | 稳定 ID、必要缓存与关联 |
| 工作流文件、运行、任务、日志 | Gitea / Runner | 运行引用、关联、查询水位 |
| 镜像内容、包版本、Digest、Release 正文与附件 | Gitea / Registry | 内容引用和发布快照 |
| OIDC 外部身份 | 发行方 | issuer + sub 绑定；不以邮箱为主键 |
| 工作台会话、显式 Gitea 账号绑定 | RadishForge | 会话、实例与账号稳定 ID、登录名快照、验证时的 Gitea issuer、绑定时间、每次确认生成的 `binding_id` |
| 工作台资源授权 | RadishForge | 每个绑定按 `resource_read`、`issue_write` 独立保存客户端、授权状态和版本。可用状态保存加密凭据、密钥 ID 和 access Token 到期时间。 |
| 上游同意与仓库对象权限 | Gitea | 当前用户发起操作时由 Gitea 核对，工作台保留授权关联和本地停用事实。 |
| 个人项目及其组件关联 | RadishForge | 以工作台 issuer 与 subject 归属，保存本地名称、底座实例及上游仓库稳定 ID |
| 分支当前指向 | Gitea | 按登记仓库和分支读到的最近成功 SHA 与观测时间，查询失败时保留原值 |
| 事件接收与对账进度 | RadishForge | 回执摘要、待重查标志、任务租约、领取版本、尝试次数与失败记录 |
| Issue 创建与评论写入回执 | RadishForge | 目标标识、操作者、请求 UUID、输入摘要、已知上游编号与处理状态，创建时另记所请求分类的核对结果 |
| 版本清单、部署目标与执行记录 | RadishForge | 自有权威事实 |

自有表不外键引用 Gitea 数据库。上游重命名或转移后，只要原稳定 ID 对当前用户仍可读，工作台就使用新名称。删除或失权时标为不可读，同名的新仓库需要显式关联。

## 核心对象

下列为目标领域模型，持久化范围以[迁移](../../migrations/)为准。0001—0006 覆盖工程、身份、项目和事件基础，[0007](../../migrations/0007_gitea_unbind.sql) 补充解绑，0008—0010 见[写入回执](#issue-写入回执)。构建、清单、发布、部署及其审计属于后续阶段。M4、M5 核对 AuditEvent 能否从用户与授权追到请求和实际副作用，M6 恢复后再核对同一链路。

| 对象 | 关键字段 / 约束 |
| --- | --- |
| ForgeConnection | 实例 ID、类型、公开地址、精确版本、能力与凭据引用 |
| IdentityBinding | 工作台 `issuer + sub` 在一个底座实例仅绑定一个账号；同实例的 Gitea 用户 ID 仅能由一个工作台身份绑定 |
| Project / Component | 个人项目具有自有 ID、身份归属和名称；组件具有自有 ID、项目内名称及 `(instance_id, repository_id)`。镜像坐标和必需 / 可选定义随交付能力接入。 |
| IssueWriteRequest | 工作台身份、底座实例、仓库稳定 ID、目标 Issue 稳定 ID、请求 UUID 和上游操作者。记录创建或评论的可观测结果。 |
| BuildReference | 底座、仓库、run ID、attempt、workflow ref、source SHA、状态 |
| ArtifactReference | Registry、owner、image、Digest、平台、构建引用、校验结果 |
| ReleaseManifest | schema version、项目、版本、各仓库 SHA、组件 Digest、构建引用、附件校验和 |
| ReleaseOperation | 请求 ID、目标仓库及版本唯一键、步骤、上游 Release ID、结果 |
| Environment | 项目、环境名、目标引用、受控 workflow ref、部署权限、当前已验证清单 |
| Deployment | 清单 ID、环境、发起人、执行身份、workflow run / attempt、锁租约、健康结果 |
| EventSource / EventInbox / Job | 来源登记绑定 Gitea origin、仓库稳定 ID 与分支，保存最近成功观测和检查时间。收件箱按实例与投递 ID 唯一，保存正文摘要。任务保存阶段、尝试次数、租约版本及失败原因。 |
| AuditEvent | 谁以何种授权对何资源执行何操作、关联 ID、结果；不保存 Token |

发布清单冻结后只追加修订，不能原地修改已经部署的清单。版本是托管项目的业务字符串，不强制 SemVer。多仓库项目逐仓库固定 SHA，不用一个模糊的项目 SHA 代表全部源码。

### 分支对账任务

同一来源可有多份投递回执，最多只有一个排队或运行中的任务。回执按实例和投递 ID 去重，不能用回执数推算任务数。运行时收到新请求，以 `rescan` 标记需要再读。常规接管沿用任务 ID 并递增 `claim_version`。若第四次尝试失败或租约耗尽，旧任务保留失败终态，尚未处理的新请求合并为另一个任务 ID。新任务成功只清除来源的当前错误，旧任务按历史保留规则清理。[队列实现](../../internal/events/store.go) · [接收与重查](overview.md#首个事件与对账切片) · [状态查询](../deployment/strategy.md#启用-gitea-事件与对账)

### Issue 写入回执

`issue_write_requests` 在发送创建或评论请求前认领 UUID。同一工作台身份在同一实例和仓库的一个目标内至多有一条处理中或待确认请求。仓库级创建的 `target_issue_id` 为 0，评论使用稳定 Issue ID。已知 `result_id` 分别为仓库内 Issue 编号或 Gitea 评论 ID。写入输入只保存摘要，正文继续由 Gitea 管理。

创建和评论先持久化可靠的上游编号，再按该编号回读。处理中请求超过 60 秒后，查询将其视为待确认，晚到的原写入不能覆盖过期回执。若有编号且当前 Gitea 操作者与记录一致，查询会尝试核对原对象。结果仍未知时保留回执，人工核对可以结束该次等待。 [回执存取](../../internal/projects/issue_write_store.go) · [状态处理](../../internal/projects/issue_write.go)

解绑清除该绑定的加密凭据，写入回执按原工作台身份保留。 [Issue 写授权与创建回执迁移](../../migrations/0008_issue_creation.sql) · [评论回执迁移](../../migrations/0009_issue_comment_requests.sql) · [旧回执验证](../records/2026-12-11-m2-issue-comments.md)

[预设迁移](../../migrations/0010_issue_creation_presets.sql)为创建回执增加可空的 `preset_checks`。纯文本创建与评论沿用原有摘要和空列。带预设时，`payload_sha256` 覆盖规范化的标题、正文及按稳定 ID 排序的分类输入。同 UUID 调整集合顺序仍读原回执，改变集合返回 409。新列只保存内容摘要、各请求类别的 ID 摘要、前检拒绝原因或确认时的逐类比较结果。已知编号时，服务重启后仍可按该编号独立核对内容和分类。分类结果只向同一操作者提供。 [升级与重放实测](../records/2026-12-15-m2-issue-presets.md)

[标题正文编辑](workbench-and-issues.md#编辑-issue-标题与正文)按已读修订核对，[关闭与重开](workbench-and-issues.md#关闭与重开-issue)按稳定 Issue ID 和目标状态回读。[标签增删](workbench-and-issues.md#仓库标签)与[负责人增删](workbench-and-issues.md#负责人分配与移除)分别基于各自目录与选中集合的修订回读。[里程碑](workbench-and-issues.md#里程碑分配更换与清空)的修订包含当前关联和本仓库开放、已关闭条目的 ID、标题与状态。这些操作共用事务锁，不占用创建或评论的 UUID 回执。自有库不保存 Issue 状态、标签、负责人或里程碑副本。

## 状态与一致性

- ReleaseOperation：draft → validating → preparing → publishing → published；任一步可进入 failed 或 outcome_unknown，恢复先查询实际副作用。
- Deployment：requested → authorized → queued → running → verifying → succeeded；可进入 rejected、failed、cancelled 或 outcome_unknown。
- succeeded 表示预先约定的健康检查通过，不能代表业务永远健康；后续漂移另记录。
- 上游附件被删、Tag 被移动、镜像缺失或 Release 被编辑时标记 drifted / unavailable，不伪装成不可变存储。
- 每个环境仅一个有效部署操作；租约过期不能立即启动第二个部署，先确认旧执行器已停止或被可靠隔离。
- 跨底座请求必须携带实例 ID；上游 ID、Issue number、run ID 不假定全局唯一。

缓存可重建；身份密钥、冻结清单、部署与审计记录不可通过删库重建。备份必须覆盖它们及关联的上游数据，见[部署策略](../deployment/strategy.md)。
