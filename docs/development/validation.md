# 验证分层

当前已有文档与治理检查器、回归测试、[PR CI](../../.github/workflows/pr-checks.yml) 和 [M0 本机真实上游探针](../../tests/contracts/m0/README.md)。PR CI 聚合治理检查、Python 测试、`go test -mod=readonly ./...` 及 Web 构建。未配置测试数据库的集成用例、真实上游探针与浏览器验收须单列证据。

M1-01 的 Go 服务使用 `go test ./...` 验证监听地址、连接配置、CLI 和 HTTP 路由。工作台在 `apps/web` 通过 `npm run check` 从 OpenAPI 重新生成客户端并校验 TypeScript，通过 `npm run build` 构建。BASE-02 已在本机用 Chrome、构建后的 React、真实 Go API 和隔离 PostgreSQL 完成。覆盖 API 启动无 DDL、独立迁移、加载与键盘焦点、数据库未就绪、断连与 API 不可达。 [工作台实测](../records/2026-11-30-m1-web-foundation.md) · [数据库实测](../records/2026-11-30-m1-postgres-migrations.md)

OIDC 定向集成使用已迁移的隔离 `rf_oidc_test` 数据库，分别通过 `RADISHFORGE_OIDC_TEST_DATABASE_URL_FILE` 和 `RADISHFORGE_OIDC_TEST_MIGRATOR_URL_FILE` 提供测试 API 与夹具所有者的 URL 文件，运行 `go test -count=1 -run TestOIDCPostgresFlow ./internal/identity`。集成测试中的期限注入仅使用夹具所有者。浏览器还须核对授权跳转、HttpOnly Cookie、签入页面和工作台退出。 [OIDC 验证记录](../records/2026-11-30-m1-oidc-session.md)

Gitea 账号绑定定向测试使用已迁移的隔离 `rf_bind_test` 数据库。通过 `RADISHFORGE_GITEA_TEST_DATABASE_URL_FILE` 和 `RADISHFORGE_GITEA_TEST_MIGRATOR_URL_FILE` 提供受限 API 与夹具所有者的连接文件，运行 `go test -count=1 -run TestGiteaBinding ./internal/identity`。测试覆盖旧 state、并发认领、确认重放、过期、解绑跨身份拒绝、关联授权清除和晚到结果拒绝。浏览器另与固定版 Gitea 验证原生同意、账号核对、确认绑定与解绑。 [绑定验证记录](../records/2026-11-30-m1-gitea-binding.md) · [解绑验证](../records/2026-12-07-m1-gitea-unbind.md) · [API 角色授权](../deployment/strategy.md#启用-gitea-账号绑定)

Gitea 资源只读授权使用已迁移的隔离 `rf_resource_test` 数据库及对应最小授权。通过 `RADISHFORGE_RESOURCE_TEST_DATABASE_URL_FILE` 和 `RADISHFORGE_RESOURCE_TEST_MIGRATOR_URL_FILE` 提供受限 API 与夹具所有者的连接文件，运行 `go test -count=1 -run TestGiteaResource -v ./internal/identity`。PostgreSQL 测试用受控 TLS 替身固定超时、错误授权和竞态。真实 Gitea 另以普通协作者及无仓库权限的独立账号，核对私有仓库读取、自然到期后的轮换、实际撤权和本地停用。 [资源授权验证](../records/2026-12-07-m1-gitea-resource-read.md) · [API 角色授权](../deployment/strategy.md#启用-gitea-资源只读授权)

项目定向测试使用已迁移的隔离 `rf_projects_test`，通过 `RADISHFORGE_PROJECTS_TEST_DATABASE_URL_FILE` 和 `RADISHFORGE_PROJECTS_TEST_MIGRATOR_URL_FILE` 提供受限 API 与夹具所有者的连接文件，执行 `go test -count=1 -run TestProjectsPostgres -v ./internal/projects`。定向测试验证跨身份拒绝、名称唯一、数值 ID 分页及稳定仓库 ID。真实 Gitea 的普通协作者另验重命名、转移、删除、失权、代码及主要工作台交互。 [项目验证](../records/2026-12-07-m1-project-repositories.md)

项目定向测试包含 Issue 写入记录的请求冲突、过期在途请求、晚到结果和评论目标隔离，API 角色须有当前迁移的请求记录权限。真实 Gitea 另验升级前的读取凭据、独立写授权、普通协作者创建、并发重放、撤权以及响应丢失和超时后的回查。 [Issue 创建实测](../records/2026-12-11-m2-issue-create.md) · [角色授权](../deployment/strategy.md#启用-issue-写入)

Issue 编辑定向检查包括正文版本零、单字段请求以及保存结果分类。固定版 Gitea 另验普通作者权限、外部版本冲突、同一 Issue 的工作台并发编辑和正文清空。受控故障批覆盖部分生效、实际客户端超时和首次回读失败，浏览器验证草稿保留及人工回查。 [Issue 编辑实测](../records/2026-12-11-m2-issue-edit.md)

评论定向检查校验父 Issue、原文和请求目标。固定版 Gitea 另验只读与写授权分工、普通协作者发表、锁定与撤权、当前回执迁移和超过读取上限的讨论。受控故障批验证真实创建后的超时、已知评论 ID 回查及重复提交。浏览器检验窄屏、键盘、原文显示和草稿保留。 [Issue 评论实测](../records/2026-12-11-m2-issue-comments.md)

关闭与重开测试校验稳定 Issue ID、显式状态转换、单字段请求、重复操作和回读结果。隔离验证用固定版 Gitea、普通协作者和独立所有者回读，覆盖 PR 编号、撤权、重叠编辑、外部状态变化及写入超时后首次回读失败。浏览器核对确认、取消、焦点、待确认期间禁止重发和原列表筛选。OpenAPI 变更须通过本地引用与操作名检查，并从主文件重新生成客户端和构建。 [状态契约](../architecture/workbench-and-issues.md#关闭与重开-issue) · [本批记录](../records/2026-12-15-m2-issue-state.md)

[标签协议测试](../../internal/identity/issue_labels_test.go)覆盖目录分页、重复 ID、单项写入、目标替换和失权。隔离联调用普通协作者与独立所有者验证空目录、跨页、非法关联、降权、并发和写后回查，故障注入单列。浏览器核对只读、长名称、键盘、焦点与待确认期间不重复提交。 [标签实测](../records/2026-12-15-m2-issue-labels.md)

[负责人测试](../../internal/identity/issue_assignees_test.go)核对用户 ID、登录名复用、单人请求体及其他负责人保留。隔离联调按实际角色验证改名、候选失效、撤权和并发回读。浏览器核对长登录名、独立选择、键盘和仅回查恢复。 [负责人实测](../records/2026-12-15-m2-issue-assignees.md)

[里程碑协议测试](../../internal/identity/issue_milestones_test.go)和[输入测试](../../internal/projects/issue_milestones_test.go)核对分页、归属、明确清空、并发与回执。固定版 Gitea 使用普通协作者分配、更换和清空，所有者独立核对，另验删除、降权、撤权及真实 PR 拒绝。500、静默忽略与超时使用代理注入。浏览器核对键盘、窄屏长标题、断网恢复、回查焦点及草稿保留。 [里程碑实测](../records/2026-12-15-m2-issue-milestones.md)

[筛选协议测试](../../internal/identity/issue_filters_test.go)和[查询测试](../../internal/projects/issues_test.go)核对关键词、分类映射、ID、分页预读和权限。固定版 Gitea 用普通读者验证组合命中集合、零匹配、真实 PR 排除、失效候选和撤权。注入上游忽略条件与跨页重叠，浏览器核对详情返回、键盘、焦点、长标签、断网与草稿恢复。 [筛选实测](../records/2026-12-15-m2-issue-filters.md)

[创建预设测试](../../internal/identity/issue_presets_test.go)核对旧摘要、集合顺序、角色、仓库身份与逐类回读。[请求解析](../../internal/projects/issue_creation_test.go)与[项目库用例](../../internal/projects/store_test.go)检查大整数 ID、结果可见性、失败后的回执恢复和评论隔离。升级验证先在第 9 条迁移的旧服务产生已确认和待核对回执，再用新版迁移到第 10 条并按原 UUID 查询。固定版 Gitea 区分原生读者忽略分类、工作台前检拒绝与提交前降权。分别在浏览器和上游丢失响应，按真实创建次数检查防重。 [预设实测](../records/2026-12-15-m2-issue-presets.md)

事件定向测试使用已迁移的隔离 `rf_events_test`。通过 `RADISHFORGE_EVENTS_TEST_DATABASE_URL_FILE` 和 `RADISHFORGE_EVENTS_TEST_MIGRATOR_URL_FILE` 提供受限服务角色和夹具所有者连接文件，再执行 `go test -race -count=1 -v ./internal/events`。使用故障夹具验证错误签名、投递冲突、并发去重、租约到期接管、旧版本提交、有限重试和失败记录。租约和重试计时可在夹具库注入，真实对账另按 Gitea 普通账号权限和实际周期验证。 [EVENT-01](../planning/acceptance.md) · [部署入口](../deployment/strategy.md#启用-gitea-事件与对账)

| 层级 | 范围 | 证据 |
| --- | --- | --- |
| 文档 | 链接、任务与验收编号、状态一致、来源日期、根入口同步 | 本地文档检查记录 |
| 单元 | 权限决策、状态转换、Digest / 清单解析、去重与重试策略 | 独立输入与预期，覆盖失败边界 |
| 集成 | PostgreSQL 事务 / 租约、迁移、密钥使用、HTTP 超时与恢复 | 隔离实例版本及结果 |
| 上游契约 | 真实 Gitea / Runner 的 OAuth、Issue、Actions、Packages、Release | 固定版本、请求响应脱敏样例 |
| UI | 从登录到 Issue / 发布 / 部署的交互、键盘、窄屏和错误态 | 浏览器操作记录，不只静态截图 |
| 交付 | 干净安装、镜像来源、升级、迁移失败、备份恢复、权限隔离 | 实际镜像 Digest、数据批次和演练结果 |

## 推进粒度

日常开发只运行受影响检查；通过后除非有新改动或未解决风险，不重复扩大。阶段晋级覆盖已完成能力的真实主路径及关键失败。发行增加安装、备份、恢复、升级与权限边界，不能仅以单元测试替代。

Mock 用于确定性失败注入，但不证明真实底座协议；构建通过不证明服务可用。契约测试需包含 401 / 403、过期 Token、资源删除、分页、限流、超时和部分写入。权限用两个隔离用户及组织验证，不能只测管理员。

## 证据模板

记录日期、任务 / 验收 ID、源码提交、组件版本 / Digest、宿主平台、数据范围、执行命令或步骤、预期、实际、附件引用、未验证项、资源清理与失败后状态。尚无 Git 时直接说明，没有证据不能填写通过。

发布 / 部署结果未知必须记录并先对账，不能把进程返回成功当作远端完成。CI 门禁只能聚合实际存在并成功的检查，缺失、跳过或取消不是成功。

治理检查入口见[scripts](../../scripts/README.md)，覆盖真实文件与模板契约，并用故障变体验证拒绝行为。无 Git 时明确 Git 检查未运行；无远端时不声称 Rulesets 生效。同一 unittest 入口还包含 M0 完整 scope 组合的本地负例；治理和 M0 策略测试均不是 Go 产品单元测试，也不替代真实授权证据。

本机上游探针退出 0 / 1 / 2 分别表示所执行用例未发现差异 / 执行中断 / 流程完成但存在差异；发现 scope 扩权等缺口仍以非零退出，不因其他用例通过关闭验收。记录请求轨迹时去掉查询参数、请求体、cookie 和 Token，运行私密数据与正式证据分开，清理后读回确认任务资源已移除。2026-11-01 的[本机记录](../records/2026-11-01-m0-local-validation.md)只覆盖上游身份、权限与 Issue 部分，不证明工作台真实浏览器交互、账号绑定或部署。

后续[授权组合记录](../records/2026-11-01-m0-auth-profile-validation.md)分别保存 `profiles` 的两项生命周期差异和 `discovery` 回归的三项原始 scope 差异，两者均退出 2。受控客户端约束通过不等于原始上游差异已修复；API 的无 cookie 传输与独立登录会话亦不能替代真实浏览器验收。

[2026-11-04 生命周期切片](../records/2026-11-04-m0-lifecycle-validation.md)对照旧配置 `lifecycle-baseline` 与受控 `lifecycle`，区分 introspection 参数被通用鉴权提前处理、客户端错误和账号拒绝。新批次包含实际配置回读、真实长时到期、一次并发 / 后继权限及原生单用户撤销，逐项按实际结果登记。原生页面只用于真实撤销取证，文件标记只协调时点，不作私有接口适配或模拟成功；25 秒内核对刚刷新 Token，避免把自然过期当成撤销。共享协议代码提取后回归原 `profiles`；本地 metadata / 网络未知拒绝负例与真实上游证据分别报告。

[同日 Issue 切片](../records/2026-11-04-m0-issue-validation.md)使用 `--mode issues`，按固定普通用户 / 角色 / 仓库验证列表与分类、正文版本、撤权和删除；非法输入原始结果与本地前检分开。请求出错也回读副作用，不能将 500 当作未写入。超时用本任务短时 TLS 监听真实扣留响应，分别记录上游已写入 / 未转发、客户端 TimeoutError、只读回查与零自动重试；零条或多条匹配都保持 unknown。35 项本地测试只证明本地决策 / 失败边界，三批真实结果仍保留差异并退出 2，不混同为产品或完整 M0 通过。

[接续 Release 切片](../records/2026-11-04-m0-release-validation.md)新增独立用途与显式原始 bytes，用真实附件长度 / SHA-256 核对内容，分别验证元数据和两种下载路径的权限。共用注入按精确操作限制创建 POST / 发布 PATCH / 附件 POST：三类已提交响应丢失和未转发均真实超时，另有半包断开与同名多匹配；只读回查、零自动重试。48 项本地测试与最终三个真实流程分开，后三者分别保留 5 / 12 / 1 条差异退出 2；前三个中断批次也保留退出 1、只读诊断和已执行源码，不删标记重放或把 URL / 状态码修正冒充上游原始结果改变。

[OCI 切片](../records/2026-11-04-m0-oci-validation.md)区分标准库有界协议、Docker build / save / load 和真实 regctl 推拉；按原始 Manifest / config / layer bytes 核对 Digest，权限负例直接访问 Registry。上传开始没有 Location、只观察到 Range 前缀及半包后零完整对象均保持 unknown，回查仅 GET / HEAD，零自动重试；不以不存在对象替代撤权证明。63 项本地测试只证明本地边界；四项 OCI 差异和旧共享差异继续非零退出。Registry metadata 的 24 小时声明不代替真实到期，固定 Digest 不代替保留验收，健康 CLI 传输不代替其故障重试验收。

M0-S04 同源 REST 对照复用固定 Git 引用和附件。Gitea 探针的两个差异退出 2，GitHub 参考包含所有者及匿名。独立的 GitHub PAT 探针分别验证所有者凭据的只读范围和删除后拒绝，其退出 0 表示相应模式完成，退出 1 保留中断原因。GitHub 普通协作者的角色变化和撤权另行验证。G27 的短测仅观察单次换发与后继的读取和开启上传，真实到期保留为独立用例。 [同源 REST](../records/2026-11-09-m0-gitea-rest-comparison.md) · [所有者 PAT](../records/2026-11-09-m0-github-owner-pat.md) · [G27 换发](../records/2026-11-09-m0-registry-bearer-reissue.md)

证据见[规划建立记录](../records/2026-10-29-planning-bootstrap.md)和[治理基础记录](../records/2026-10-29-governance-foundation.md)；功能验收见[矩阵](../planning/acceptance.md)。
