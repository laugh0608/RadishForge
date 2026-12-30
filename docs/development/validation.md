---
maintenance: normative
---

# 验证分层

当前已有文档与治理检查器、回归测试、[PR CI](../../.github/workflows/pr-checks.yml) 和 [M0 本机真实上游探针](../../tests/contracts/gitea-upstream/README.md)。PR CI 聚合治理检查、Python 测试、`go test -mod=readonly ./...` 及 Web 构建。未配置测试数据库的集成用例、真实上游探针与浏览器验收须单列证据。

| 层级 | 范围 | 证据 |
| --- | --- | --- |
| 文档 | 链接、任务与验收编号、状态一致、来源日期、AGENTS 正文与 CLAUDE 精确三行指针校验 | 本地文档检查记录 |
| 单元 | 权限决策、状态转换、Digest / 清单解析、去重与重试策略 | 独立输入与预期，覆盖失败边界 |
| 集成 | PostgreSQL 事务 / 租约、迁移、密钥使用、HTTP 超时与恢复 | 隔离实例版本及结果 |
| 上游契约 | 真实 Gitea / Runner 的 OAuth、Issue、Actions、Packages、Release | 固定版本、请求响应脱敏样例 |
| UI | 从登录到 Issue / 发布 / 部署的交互、键盘、窄屏和错误态 | 浏览器操作记录，不只静态截图 |
| 交付 | 干净安装、镜像来源、升级、迁移失败、备份恢复、权限隔离 | 实际镜像 Digest、数据批次和演练结果 |

## 工程、身份与项目

以下为定向验证方法，数据库、浏览器和上游操作需先核对当次授权、隔离资源与清理范围。检查实际运行和跳过项，记录真实上游、受控替身、自动化浏览器与人工操作各自覆盖的路径。

M1-01 的 Go 服务使用 `go test -mod=readonly ./...` 验证监听地址、连接配置、CLI 和 HTTP 路由。BASE-02 已在本机用 Chrome、构建后的 React、真实 Go API 和隔离 PostgreSQL 完成。覆盖 API 启动无 DDL、独立迁移、加载与键盘焦点、数据库未就绪、断连与 API 不可达。 [工作台实测](../records/2026-11-30-m1-web-foundation.md) · [数据库实测](../records/2026-11-30-m1-postgres-migrations.md)

工作台的[检查命令](../../apps/web/package.json)在 `apps/web` 执行。

- `npm test` 使用 Node.js 内置测试器运行[读取状态测试入口](../../apps/web/tests/readState.mjs)。仓库、PR、Issue 读取及[标签显示](../../apps/web/tests/issueLabelDisplay.test.mjs)四组测试可离线运行，无需生成客户端或启动服务。新增同类测试文件时在入口显式导入，核对每组的测试名和跳过数。
- `npm run check` 依次生成 OpenAPI 客户端、执行 TypeScript 类型检查和 `npm test`。`npm run build` 先运行 `check`，通过后才执行 Vite。任一断言失败或已登记的文件缺失，应返回非零并停止构建。[本地正反例](../records/2026-12-30-web-state-checks.md)

OIDC 定向集成使用已迁移的隔离 `rf_oidc_test` 数据库，分别通过 `RADISHFORGE_OIDC_TEST_DATABASE_URL_FILE` 和 `RADISHFORGE_OIDC_TEST_MIGRATOR_URL_FILE` 提供测试 API 与夹具所有者的 URL 文件，运行 `go test -count=1 -run TestOIDCPostgresFlow ./internal/identity`。集成测试中的期限注入仅使用夹具所有者。浏览器还须核对授权跳转、HttpOnly Cookie、签入页面和工作台退出。 [OIDC 验证记录](../records/2026-11-30-m1-oidc-session.md)

Gitea 账号绑定定向测试使用已迁移的隔离 `rf_bind_test` 数据库。通过 `RADISHFORGE_GITEA_TEST_DATABASE_URL_FILE` 和 `RADISHFORGE_GITEA_TEST_MIGRATOR_URL_FILE` 提供受限 API 与夹具所有者的连接文件，运行 `go test -count=1 -run TestGiteaBinding ./internal/identity`。测试覆盖旧 state、并发认领、确认重放、过期、解绑跨身份拒绝、关联授权清除和晚到结果拒绝。浏览器另与固定版 Gitea 验证原生同意、账号核对、确认绑定与解绑。 [绑定验证记录](../records/2026-11-30-m1-gitea-binding.md) · [解绑验证](../records/2026-12-07-m1-gitea-unbind.md) · [API 角色授权](../deployment/strategy.md#启用-gitea-账号绑定)

Gitea 资源只读授权使用已迁移的隔离 `rf_resource_test` 数据库及对应最小授权。通过 `RADISHFORGE_RESOURCE_TEST_DATABASE_URL_FILE` 和 `RADISHFORGE_RESOURCE_TEST_MIGRATOR_URL_FILE` 提供受限 API 与夹具所有者的连接文件，运行 `go test -count=1 -run TestGiteaResource -v ./internal/identity`。PostgreSQL 测试用受控 TLS 替身固定超时、错误授权和竞态。真实 Gitea 另以普通协作者及无仓库权限的独立账号，核对私有仓库读取、自然到期后的轮换、实际撤权和本地停用。 [资源授权验证](../records/2026-12-07-m1-gitea-resource-read.md) · [API 角色授权](../deployment/strategy.md#启用-gitea-资源只读授权)

项目定向测试使用已迁移的隔离 `rf_projects_test`，通过 `RADISHFORGE_PROJECTS_TEST_DATABASE_URL_FILE` 和 `RADISHFORGE_PROJECTS_TEST_MIGRATOR_URL_FILE` 提供受限 API 与夹具所有者的连接文件，执行 `go test -count=1 -run TestProjectsPostgres -v ./internal/projects`。定向测试验证跨身份拒绝、名称唯一、数值 ID 分页及稳定仓库 ID。真实 Gitea 的普通协作者另验重命名、转移、删除、失权、代码及主要工作台交互。 [项目验证](../records/2026-12-07-m1-project-repositories.md)

### 私有代码读取与停用

使用上文的 `rf_resource_test` 和两份角色文件，运行 `go test -mod=readonly -race -count=1 -v -run '^TestGiteaResourcePostgres$' ./internal/identity`。确认 `stop_during_file_read`、`stop_during_repository_confirmation` 实际执行。分别在第 2、3 次上游请求进行时停用，检查无额外 GET、无旧结果、新读取被拒，重新授权后可读。另用 `TestIssueListFilters`、`TestIssueStatePatchReadback` 验证列表最终复核与写后回查期间失权。

运行 `node --test apps/web/tests/repositoryReadState.test.mjs` 验证重试、迟到回调及导航状态。浏览器选择修订并打开文件，撤权后重新检查，核对旧正文、路径、修订和原生链接消失。断网重试不再携带旧路径与修订，恢复后重新核权。单独模拟 503，显式重试应能回到原位置。[合成响应与隔离库记录](../records/2026-12-30-m1-access-review.md)和[真实 Gitea 撤权](../records/2026-12-30-m1-permission-validation.md#工作台用户)分列。真实响应延迟注入时，在另一标签页完成本地停用后才放行原响应，核对原请求与新读均返回 409。

### 只读 PR 摘要

运行 `go test -mod=readonly -count=1 -run Pull ./internal/identity ./internal/projects` 核对[上游与授权边界](../../internal/identity/repository_pulls_test.go)及[页码和只读路由](../../internal/projects/pulls_test.go)。另跑 `node --test apps/web/tests/pullReadState.test.mjs` 验证失权、断网与迟到回调。客户端生成、类型检查与构建沿用 Web 入口。

按[同版实测](../records/2026-12-30-m1-pull-summary.md)用普通用户验证两仓同号、三种状态、满页和空态，核对键盘跳转的实际目标、长标题、焦点、断网和恢复。改名、转移、同名替换和删除后按原组件重查。分别撤掉私库协作权限、关闭 PR、只移除团队的 `repo.pulls`。最后一项保留代码读取，并在首个 PR 响应返回途中再做一次，检查原请求拒绝且页面隐藏旧内容。仅核对仓库开关会漏掉这条路径。

### 事件与对账

事件定向测试使用已迁移的隔离 `rf_events_test`。通过 `RADISHFORGE_EVENTS_TEST_DATABASE_URL_FILE` 和 `RADISHFORGE_EVENTS_TEST_MIGRATOR_URL_FILE` 提供受限服务角色和夹具所有者连接文件，再执行 `go test -mod=readonly -race -count=1 -v ./internal/events`。未指定服务角色文件时，两组数据库测试均标记为 `SKIP`。已指定服务角色却缺少夹具所有者文件时，测试会失败。仅凭包级 `PASS` 无法判断数据库用例是否执行。[测试代码](../../internal/events/store_test.go)

- `TestEventQueuePostgres` 核对投递冲突、并发去重、租约到期接管、旧版本提交、有限重试和失败记录。
- `TestRescanAtAttemptLimitPostgres` 的 `upstream_http_404` 和 `lease_expired` 均须实际运行。核对末次尝试期间的新投递只触发一次重查，恢复时可同时查到旧失败和新租约，恢复后原失败记录不变。
- 夹具库可注入租约和重试计时。真实对账另按 Gitea 普通账号权限和实际周期验证。[EVENT-01 复核](../records/2026-12-21-m1-event-review.md) · [恢复状态补验](../records/2026-12-30-m1-event-recovery.md) · [部署入口](../deployment/strategy.md#启用-gitea-事件与对账)

验证[独立账号排队后失权](../records/2026-12-30-m1-permission-validation.md#独立后台身份)时，先记录成功观测，停掉唯一对账进程。手动排队，确认尝试为零且无租约。所有者推进分支并移除对账账号权限，再启动进程。按同一任务 ID 核对四次失败、请求身份及旧观测。恢复后用新任务核对新 SHA、历史失败和工作台解绑后的读取拒绝。

## Issue 验证

分项检查后，按[同版连续路径](../status/current.md#m2-02-接续事项)固定候选、迁移、Web 构建、上游和合成身份。在同一 Issue 上复核写入、筛选与恢复，分别评审 ISSUE-01 和 UI-01。[12 月 21 日实测](../records/2026-12-21-m2-issue-continuity.md)分列真实上游、故障注入和浏览器自动化。[同日键鼠复核](../records/2026-12-21-m2-issue-keyboard.md)另列代理按画面模拟用户操作的范围。下列分项实测用于设计复验。

### 组织私库 Issue 单元权限

1. 固定[实测组合](../records/2026-12-30-m2-issue-unit.md)、同一普通团队成员和私库，保留 `repo.code`，只撤销 `repo.issues`。分别保留和移除 `repo.pulls`。对照仓库元数据、文件、Issue 与三类目录的真实响应。
2. 暂缓转交上游成功响应，在列表、详情、评论、目录或单项面板读取途中撤权，再放行原响应。核对空页、有效和无效分类 ID，失权时不交付旧结果，不区分候选是否存在。恢复后无效条件仍须返回 422。
3. 另延迟工作台主请求，令编辑区重查先被拒绝。检查旧标题、正文、链接、选项和操作入口不再出现，重试断网也保持隐藏。普通断网另验草稿保留。写入发出前失权须无上游变更，已发出后失权按原请求回查，独立核对上游次数。

### 组织私库标签

1. 按[实测组合](../records/2026-12-30-m2-inherited-labels.md)固定普通成员与组织所有者，分别核对用户 OAuth 的仓库目录、组织目录与已选集合。组织与仓库各建同名不同 ID 的标签，另设继承项独占、两项同时存在和同组互斥的样例。
2. 验证目录外 ID 不参与筛选、预设或增删。按仓库标签 ID 选中目标后核对实际名称查询与每行 ID，覆盖两类改名、删除后同名重建和目录读取中的并发修改。核对窄屏下名称、ID 与只读提示。
3. 对照互斥和非互斥、同组和跨组添加。会替换其他标签的请求应为零次上游写入。另验写前降权、写后失权、恢复、并发更名。以所有者回读和上游请求计数核实整个集合。离线回归见[分组与来源](../../internal/identity/issue_label_scope_test.go)和[增删协议](../../internal/identity/issue_labels_test.go)。

### 个人私库互斥标签预设

1. 固定 Gitea 版本、普通写者与独立所有者。先用公开创建接口对照同组正反序、嵌套分组、跨组、同前缀普通项，再从工作台带负责人和里程碑提交。分别核对上游请求次数和所有者读回的完整集合。
2. 同组多个互斥项在创建前拒绝，草稿及其余预设保留。同 UUID 换序应读原回执，换集合应为 409。移除冲突后用新请求创建一次。另验首次读取目录后改名、变更互斥标志、删除重建、无关标签变化及降权恢复。
3. 分别在最后检查后降权、创建响应放行前改变分组。核对已创建与各类预设的独立结果。丢弃浏览器、详情或创建响应时，按原 UUID 回查或人工核对，禁止为修复分类重复创建。[离线回归](../../internal/identity/issue_preset_labels_test.go) · [真实权限验收](../records/2026-12-30-m2-exclusive-presets.md)

### Issue 交互与写入

在仓库根目录可用 `node --test apps/web/tests/issueReadState.test.mjs` 单独运行 [Issue 状态回归](../../apps/web/tests/issueReadState.test.mjs)。它检查读取被拒、成功重读、422 时凭有效目录修正筛选、断网、迟到回调、会话失效和目标变化。真实撤权与恢复权限另用普通协作者验证。浏览器还要核对单个面板读取被拒后隐藏详情、普通断网后草稿仍在、保存期间暂停重读，以及跨详情保留同一创建请求。

创建预设的键盘回归要先填有效标题与多行正文，在标签、负责人、里程碑三个选择框分别选值并按 Enter。核对草稿、已选项和焦点，工作台及上游的创建请求均应为零。另用独立样例验证标题 Enter、提交按钮 Enter、Space 和鼠标单击各创建一次。正文 Enter 只换行。已发送或结果未知时，操作禁用按钮不能触发新请求。

项目定向测试包含 Issue 写入记录的请求冲突、过期在途请求、晚到结果和评论目标隔离，API 角色须有当前迁移的请求记录权限。真实 Gitea 另验升级前的读取凭据、独立写授权、普通协作者创建、并发重放、撤权以及响应丢失和超时后的回查。 [Issue 创建实测](../records/2026-12-11-m2-issue-create.md) · [角色授权](../deployment/strategy.md#启用-issue-写入)

Issue 编辑定向检查包括正文版本零、单字段请求以及保存结果分类。固定版 Gitea 另验普通作者权限、外部版本冲突、同一 Issue 的工作台并发编辑和正文清空。受控故障批覆盖部分生效、实际客户端超时和首次回读失败，浏览器验证草稿保留及人工回查。 [Issue 编辑实测](../records/2026-12-11-m2-issue-edit.md)

评论定向检查校验父 Issue、原文和请求目标。固定版 Gitea 另验只读与写授权分工、普通协作者发表、锁定与撤权、当前回执迁移和超过读取上限的讨论。受控故障批验证真实创建后的超时、已知评论 ID 回查及重复提交。浏览器检验窄屏、键盘、原文显示和草稿保留。 [Issue 评论实测](../records/2026-12-11-m2-issue-comments.md)

关闭与重开测试校验稳定 Issue ID、显式状态转换、单字段请求、重复操作和回读结果。隔离验证用固定版 Gitea、普通协作者和独立所有者回读，覆盖 PR 编号、撤权、重叠编辑、外部状态变化及写入超时后首次回读失败。浏览器核对确认、取消、焦点、待确认期间禁止重发和原列表筛选。OpenAPI 变更须通过本地引用与操作名检查，并从主文件重新生成客户端和构建。 [状态契约](../architecture/workbench-and-issues.md#关闭与重开-issue) · [本批记录](../records/2026-12-15-m2-issue-state.md)

[标签协议测试](../../internal/identity/issue_labels_test.go)覆盖目录分页、重复 ID、单项写入、目标替换和失权。隔离联调用普通协作者与独立所有者验证空目录、跨页、非法关联、降权、并发和写后回查，故障注入单列。浏览器核对只读、长名称、键盘、焦点与待确认期间不重复提交。 [标签实测](../records/2026-12-15-m2-issue-labels.md)

[负责人测试](../../internal/identity/issue_assignees_test.go)核对用户 ID、登录名复用、单人请求体及其他负责人保留。隔离联调按实际角色验证改名、候选失效、撤权和并发回读。浏览器核对长登录名、独立选择、键盘和仅回查恢复。 [负责人实测](../records/2026-12-15-m2-issue-assignees.md)

[里程碑协议测试](../../internal/identity/issue_milestones_test.go)和[输入测试](../../internal/projects/issue_milestones_test.go)核对分页、归属、明确清空、并发与回执。固定版 Gitea 使用普通协作者分配、更换和清空，所有者独立核对，另验删除、降权、撤权及真实 PR 拒绝。500、静默忽略与超时使用代理注入。浏览器核对键盘、窄屏长标题、断网恢复、回查焦点及草稿保留。 [里程碑实测](../records/2026-12-15-m2-issue-milestones.md)

[筛选协议测试](../../internal/identity/issue_filters_test.go)和[查询测试](../../internal/projects/issues_test.go)核对关键词、分类映射、ID、分页预读和权限。固定版 Gitea 用普通读者验证组合命中集合、零匹配、真实 PR 排除、失效候选和撤权。注入上游忽略条件与跨页重叠，浏览器核对详情返回、键盘、焦点、长标签、断网与草稿恢复。 [筛选实测](../records/2026-12-15-m2-issue-filters.md)

[创建预设测试](../../internal/identity/issue_presets_test.go)核对旧摘要、集合顺序、角色、仓库身份与逐类回读。[请求解析](../../internal/projects/issue_creation_test.go)与[项目库用例](../../internal/projects/store_test.go)检查大整数 ID、结果可见性、失败后的回执恢复和评论隔离。升级验证先在第 9 条迁移的旧服务产生已确认和待核对回执，再用新版迁移到第 10 条并按原 UUID 查询。固定版 Gitea 区分原生读者忽略分类、工作台前检拒绝与提交前降权。分别在浏览器和上游丢失响应，按真实创建次数检查防重。 [预设实测](../records/2026-12-15-m2-issue-presets.md)

## 推进粒度

日常开发只运行受影响检查；通过后除非有新改动或未解决风险，不重复扩大。阶段晋级覆盖已完成能力的真实主路径及关键失败。发行增加安装、备份、恢复、升级与权限边界，不能仅以单元测试替代。

Mock 用于确定性失败注入，但不证明真实底座协议；构建通过不证明服务可用。契约测试需包含 401 / 403、过期 Token、资源删除、分页、限流、超时和部分写入。权限用两个隔离用户及组织验证，不能只测管理员。

## 证据模板

记录日期、任务 / 验收 ID、源码提交、组件版本 / Digest、宿主平台、数据范围、执行命令或步骤、预期、实际、附件引用、未验证项、资源清理与失败后状态。尚无 Git 时直接说明，没有证据不能填写通过。

发布 / 部署结果未知必须记录并先对账，不能把进程返回成功当作远端完成。CI 门禁只能聚合实际存在并成功的检查，缺失、跳过或取消不是成功。

治理检查详见[scripts](../../scripts/README.md)。无 Git 时明确标注 Git 检查未运行。Python 离线测试包括治理故障样本、M0 契约及 OpenAPI 本地引用与操作名，Go 产品测试和真实上游验收单列。

## M0 探针与回查

[本机契约探针](../../tests/contracts/gitea-upstream/README.md)退出 0 表示当次用例未发现差异，1 表示执行中断，2 表示流程完成但存在差异。其他探针按各自说明解释。受控配置通过后仍保留原始差异。证据去除查询参数、请求体、Cookie 和 Token，私密运行数据与记录分开，清理后读回确认。

| 范围 | 必须分辨的结果与复验入口 |
| --- | --- |
| 身份 | [原始 scope 与 profiles](../records/2026-11-01-m0-auth-profile-validation.md)分列。[生命周期](../records/2026-11-04-m0-lifecycle-validation.md)对照原配置与受控配置，区分客户端、参数冲突与账号拒绝。页面标记只协调时点，撤销后在 25 秒内核验刚刷新 Token，排除自然到期 |
| Issue | [普通用户验证](../records/2026-11-04-m0-issue-validation.md)区分非法输入的原始响应与本地前检。即使 500 也查副作用。区分未转发与已写入后丢响应，零条或多条匹配保留未知 |
| Release | [独立授权和附件](../records/2026-11-04-m0-release-validation.md)按实收字节数与 SHA-256 核实，两路下载与元数据分别验权。创建、发布、附件上传分别注入响应丢失，保留半包和同名多匹配 |
| OCI | [协议及真实客户端](../records/2026-11-04-m0-oci-validation.md)分列，按原始 Manifest、config 与层核对 Digest。权限负例直达 Registry。无 Location、仅 Range 前缀或半包后零完整对象保持未知，仅 GET / HEAD 回查 |
| 对照与撤权 | [同源 REST](../records/2026-11-09-m0-gitea-rest-comparison.md)、[所有者 PAT](../records/2026-11-09-m0-github-owner-pat.md)和普通协作者分别取证。[G27 单次换发](../records/2026-11-09-m0-registry-bearer-reissue.md)未覆盖真实到期 |

故障注入按精确操作限制，超时和未知写入只读回查，禁止自动重放。中断、清理与原始输出按[历史索引](../records/README.md)追溯，通过条件见[验收矩阵](../planning/acceptance.md)。
