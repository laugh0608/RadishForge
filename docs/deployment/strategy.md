---
maintenance: living
status: partial
statusNote: 已有开发环境配置，发行安装、升级与恢复待验。
---

# 部署、升级与恢复

状态：产品部署规划；已有[M0 本机契约验证 Compose](../../tests/contracts/gitea-upstream/README.md)及操作工具，真实上游测试资源按批次清理。尚无产品 Dockerfile、发行镜像、安装 / 部署实例；不能把验证配置当成发行配置。

## 当前工程配置

本节用于已有的自有服务与 Web 开发环境。按需阅读[数据库初始化](#自有数据库初始化)、[会话](#启用-oidc-会话)、[账号绑定](#启用-gitea-账号绑定)、[资源授权](#启用-gitea-资源只读授权)、[仓库浏览](#启用个人项目和仓库浏览)、[Issue 写入](#启用-issue-写入)或[事件与对账](#启用-gitea-事件与对账)。操作前核对隔离环境和本次授权。正式安装按下方[发行规划](#参考与适配)另验。

### 自有数据库初始化

对已创建的 RadishForge 专用数据库，由数据库所有者或专用迁移角色使用 `radishforge migrate apply` 建立 `radishforge` schema 和账本。命令对本库获取事务级 advisory lock，核对已应用记录，再在同一事务提交 SQL 与校验和。已有迁移文件按原字节保留。发现未知版本、顺序不符、校验和不符或已有空账本时停止，保留现场。提交回执异常时，先用 `radishforge migrate verify` 只读对账。

给 API 角色授予专用库的 `CONNECT`。首批应用迁移成功后，迁移角色给 API 角色授予 schema 的 `USAGE` 和迁移账本的 `SELECT`。例如 API 角色名为 `radishforge_api` 时执行以下 SQL。

```sql
GRANT USAGE ON SCHEMA radishforge TO radishforge_api;
GRANT SELECT ON TABLE radishforge.schema_migrations TO radishforge_api;
```

迁移角色凭据只交给迁移进程。API 使用自己的 `RADISHFORGE_DATABASE_URL_FILE`，启动过程不执行 DDL，由就绪探针只读确认连接和账本。数据库地址、角色或权限需调整时先验证实际目标。 [运行命令](../../README.md#接入自有-postgresql) · [迁移入口](../../migrations/migrations.go)

### 启用 OIDC 会话

由迁移角色应用当前迁移并只读核验。为 API 角色补充两张自有会话表的权限，保持应用角色没有 schema 创建权限。以下角色名与上一节一致。

```sql
GRANT SELECT, INSERT, DELETE ON TABLE radishforge.oidc_logins TO radishforge_api;
GRANT SELECT, INSERT, DELETE ON TABLE radishforge.auth_sessions TO radishforge_api;
GRANT UPDATE (idle_expires_at) ON TABLE radishforge.auth_sessions TO radishforge_api;
```

将发行方配置和客户端秘密通过进程的受限文件注入。部署反向代理保留浏览器 Host，并使用确切的 HTTPS 工作台 origin。回调访问日志剔除查询参数。 [OIDC 配置与会话合同](../architecture/identity-access.md#oidc-配置与会话合同)

### 启用 Gitea 账号绑定

迁移角色应用当前迁移后，为 API 角色补充绑定事务与记录的最小权限。升级时，`0007_gitea_unbind.sql` 给已有绑定分配标识。部署提供解绑的 API 前，须为原 API 角色补 `identity_bindings` 的 `DELETE` 权限。Gitea 使用独立数据库和角色。 [绑定迁移](../../migrations/0003_gitea_bindings.sql) · [解绑迁移](../../migrations/0007_gitea_unbind.sql)

```sql
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE radishforge.gitea_binding_flows TO radishforge_api;
GRANT SELECT, INSERT, DELETE ON TABLE radishforge.identity_bindings TO radishforge_api;
```

在登记的 Gitea 28.2.0 实例启用 OAuth 和 RS256，显式设置并回读 `DISABLE_QUERY_AUTH_TOKEN = true`。注册绑定专用 confidential client，要求用户同意，并登记工作台的绑定回调。客户端秘密与可选的私有发行方 CA 通过受限文件提供，绑定回调同样从访问日志剔除查询参数。 [绑定配置](../architecture/identity-access.md#显式-gitea-账号绑定) · [上游授权配置](../../tests/contracts/gitea-upstream/gitea-auth-profile.json)

### 启用 Gitea 资源只读授权

应用 `0004_gitea_resource_grants.sql` 后，为同一 API 角色授予授权记录的最小权限。已有会话和绑定可继续使用，用户分别开启自己的资源只读授权。 [资源授权迁移](../../migrations/0004_gitea_resource_grants.sql)

```sql
GRANT SELECT, INSERT, UPDATE ON TABLE radishforge.gitea_resource_grants TO radishforge_api;
```

在已绑定的 Gitea 实例注册另一 confidential client，要求用户同意，登记 `<工作台 origin>/api/v1/auth/gitea/resource/callback`，并从回调访问日志剔除查询参数。回读 `[security] DISABLE_QUERY_AUTH_TOKEN = true` 和 `[oauth2] INVALIDATE_REFRESH_TOKENS = true`。`RADISHFORGE_GITEA_RESOURCE_CONFIG_FILE` 指向受限 JSON，字段为该客户端的 `client_id`、`client_secret` 和独立密钥文件的 `key_file`。资源授权复用绑定实例的 HTTPS origin、CA 与版本检查。

密钥文件只允许所有者读取，保存 `active_key_id` 与 `keys` 对象，键 ID 使用小写字母、数字及连字符，每个值为随机 32 字节标准 Base64。密钥与数据库分别保管和备份。切换活动密钥时先将新旧密钥分发到各 API 进程，再设定同一活动 ID。重新授权或成功刷新会用活动密钥写入，仍有旧记录时保留其密钥。缺失密钥或密文无法认证时，读取会被拒绝，用户可在工作台停用并重新授权。 [权限与失败边界](../architecture/identity-access.md#资源只读授权与本地停用)

### 启用个人项目和仓库浏览

在资源只读授权已配置的工作台应用 `0005_projects.sql`，为 API 角色授予下列权限。项目关联保存在自有数据库，仓库访问继续使用当前 Gitea 用户授权。组件的 [PR 摘要](../architecture/workbench-and-issues.md#pr-summary)和 [Issue 读取](../architecture/workbench-and-issues.md#组件-issue-只读入口)沿用资源只读授权。若代码可见而某一列表被拒，请分别核对仓库功能开关和当前成员的单元权限。 [工作台行为](../architecture/workbench-and-issues.md#个人项目与代码只读)

```sql
GRANT SELECT, INSERT ON TABLE radishforge.projects, radishforge.project_components TO radishforge_api;
```

<a id="启用-issue-创建"></a>

### 启用 Issue 写入

应用并核验当前迁移。`0008_issue_creation.sql` 将已有资源授权保留为 `resource_read`，其密文继续使用原读取密钥。`0009_issue_comment_requests.sql` 扩展写入请求记录以支持评论，保留已有 Issue 创建回执和已授予的表权限。启动新版服务前应用并核验[第 10 条迁移](../../migrations/0010_issue_creation_presets.sql)。该迁移增加可空的预设核对列，旧回执无需回填，沿用原有表级权限。新安装为受限 API 角色授予下列权限，并沿用已有授权表的权限。 [写授权迁移](../../migrations/0008_issue_creation.sql) · [评论回执迁移](../../migrations/0009_issue_comment_requests.sql)

```sql
GRANT SELECT, INSERT, UPDATE ON TABLE radishforge.issue_write_requests TO radishforge_api;
```

启用资源只读授权后，在同一 Gitea 实例为 Issue 写入注册独立 confidential client，登记 `<工作台 origin>/api/v1/auth/gitea/issue-write/callback`，允许用户显式同意，从回调访问日志剔除查询参数。将 `client_id`、`client_secret` 与受限 `key_file` 按现有资源授权格式放入 `RADISHFORGE_GITEA_ISSUE_WRITE_CONFIG_FILE` 指定的文件。现有读授权客户端和绑定客户端各用自己的回调。 [授权用途与停用](../architecture/identity-access.md#issue-写授权)

### 启用 Gitea 事件与对账

由迁移角色应用 `0006_gitea_events.sql` 后，授权服务角色读写事件表。清理仅针对超过七天的回执和已结束任务，每次周期查询每表最多清理 500 条。 [迁移](../../migrations/0006_gitea_events.sql) · [事件处理合同](../architecture/overview.md#首个事件与对账切片)

```sql
GRANT SELECT, INSERT, UPDATE ON TABLE radishforge.event_sources TO radishforge_api;
GRANT SELECT, INSERT, DELETE ON TABLE radishforge.event_inbox TO radishforge_api;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE radishforge.event_jobs TO radishforge_api;
```

为只读对账创建独立的普通读取身份，仅允许读取登记目标，按固定版 Gitea 的 `read:repository` scope 发放 Token。Webhook secret 使用独立随机值，至少 32 个可打印 ASCII 字符。两个凭据各自放在单行文件中，文件只允许所有者访问。设置 `RADISHFORGE_GITEA_EVENTS_CONFIG_FILE` 指向含以下字段的 JSON。使用私有 CA 时提供 `ca_file`，系统受信 CA 的站点可省略该字段。周期默认 1 分钟，允许 5 秒到 24 小时。

```json
{
  "instance_id": "forge-main",
  "origin": "https://forge.example.test",
  "repository_id": 17,
  "branch": "main",
  "webhook_secret_file": "/run/secrets/forge-webhook",
  "read_token_file": "/run/secrets/forge-read-token",
  "ca_file": "/etc/radishforge/forge-ca.pem",
  "reconcile_interval": "1m"
}
```

在登记仓库配置原生 Gitea Webhook，使用 JSON POST，事件选 Push，使用相同的签名密钥。接收地址是部署提供的 HTTPS 入口下的 `/api/v1/webhooks/gitea/forge-main`。Gitea 28.2.0 的 `[security] ALLOWED_HOST_LIST` 只授权实际接收目标，私有出站地址使用明确的允许 IP。启动 Go 服务后，该实例的队列由同一进程后台领取。

```bash
radishforge events status
radishforge events reconcile
```

`reconcile` 仅请求一次后台只读查询，成功回执表示已入队或并入待处理工作。可使用部署配置的操作员通过 `status` 查看同一数据库快照中的来源和最近 10 项任务，按任务 ID 倒序排列。[查询实现](../../internal/events/store.go) · [任务模型](../architecture/domain-model.md#分支对账任务)

- 先看来源的 `observed_sha`、`observed_at` 和 `last_failure`。查询失败时会保留上次成功值，`last_checked_at` 不能代替成功观测时间。
- 再看任务的 `id`、`phase`、`attempts` 和 `lease_until`。普通租约接管沿用原 ID。若末次失败时已有新请求，旧任务保留 `failed`、`finished_at` 和失败原因，另一个 ID 承担重查。以新任务的结果和来源观测判断恢复，历史中的失败记录可以继续存在。

## 参考与适配

以下为 M6 安装、升级和恢复目标。各平台在发布准备期按实际发行组合分别验收。

参考 Radish 的四类环境、预构建镜像、外部 TLS、固定版本及迁移编排。沿用运维原则，不照搬其 .NET 技术栈、六数据库、Redis 或证书默认值。

| 环境 | 规划形态 |
| --- | --- |
| 开发 | Go 与 Vite 在宿主直接运行，隔离 PostgreSQL / Gitea 测试实例，使用合成数据 |
| 本地容器验证 | 可选 Compose build，核对实际镜像与网络 / 挂载，独立目录与端口 |
| 测试部署 | 拉预构建固定镜像，外部反代 TLS、容器内受限 HTTP，与生产拓扑接近 |
| 生产部署 | 拉正式镜像和 Digest，维护窗口、持久化数据、明确迁移及恢复流程 |

首版建议在 Linux x86_64 上按 Docker Compose plugin 的精确版本实测 `docker compose`，不把早期的 v2 主版本建议设为永久限制。2026-11-01 的[候选](../planning/m0-s01-baseline.md)为 Engine 29.9.2 / Compose 5.6.1。arm64 作为第二目标须实际构建并恢复验证。M0 仅冻结开发组合。发行版 Docker / Compose / PostgreSQL / Go / Node 支持范围按实际选定的版本和 M6 验收结果确定。

M0 身份 / API 协议验证曾使用本机 OrbStack：原生 Linux arm64、Engine 29.8.2 / Compose 5.5.0，独立项目 / 网络 / 卷、仅回环端口、不启动 Runner。[arm64 Runner](../records/2026-11-24-m0-runner-arm64.md) 使用独立 VM，和本机协议环境分开记录；本地任务 CA 只给测试客户端显式使用。该环境不代替发行候选、amd64 或不可信 Runner 的隔离验收。

## 容器与配置

自有服务规划为 Web 静态镜像与 Go 服务镜像；迁移以同一固定 Go 镜像的一次性子命令执行，后续有独立构建需求再拆镜像。Gitea、PostgreSQL、反代和 Runner 保留上游独立版本。API / worker 可先同进程，按实际负载再分进程。

平台与执行环境分网：平台服务不挂载 Docker socket；构建 Runner 与生产 CD Runner 分主机 / VM 或等价信任隔离，不能仅以 label 代替隔离。Registry / Git 对外入口、SSH 端口、回调和 Web origin 分别配置。

同一前端镜像加载运行时公开配置；服务端秘密通过受限文件或秘密系统注入，不进入前端、镜像层或日志。参考配置只用占位值，正式安装生成秘密；更换域名同步 OIDC 回调、Gitea ROOT_URL、Git clone / Registry 地址与前端公开入口。

## 数据

- RadishForge 与 Gitea 使用独立数据库和数据库身份；可共享 PostgreSQL 实例，不跨库直接读写。
- 持久化 Gitea 仓库、LFS、Packages、附件及配置；按所选存储后端包含对象存储。
- 自有库持久化授权绑定、清单、部署、事件和审计；加密主密钥独立备份，丢失不能靠数据库恢复。
- Runner 注册信息、部署凭据、TLS / OIDC 配置另有受控保管；缓存可丢弃，产品事实不可丢弃。
- 日志、备份和运行数据分目录，备份不只留在同一磁盘；定义访问与保留策略后实施。

## 安装与升级顺序

首次空环境：配置预检 → 创建基础设施 → 显式迁移自有库 → 按上游要求初始化 Gitea → 注册 OIDC / OAuth 与 Runner → 启动工作台 → 健康及完整主路径检查。支持通过独立运维入口完成，不要求先运行 RadishForge 的 CD。

既有环境升级：

1. 固定发行清单、自有与上游镜像 Digest、数据库兼容范围；提前拉取并确认磁盘与备份位置。
2. 暂停新部署和发布，排空或明确中止任务；停止全部会改动被备份数据的写入者，记录维护水位。
3. 同批备份自有库、Gitea 库、仓库、制品、附件及必要配置；生成清单、校验和，并记录密钥备份引用。
4. 显式执行自有 migration apply，再独立 verify；应用启动不得自动修补自有 schema。
5. Gitea 的迁移按精确版本官方升级流程在隔离条件下执行，不擅改其机制，也不让自有迁移工具改 Gitea 库。
6. 启动目标应用，验证健康、登录、Git / Issue、镜像与查询，再逐步恢复 Runner 和写入口。
7. 记录实际版本、备份批次、迁移结果、主路径和残留问题，成功后结束维护。

尽量将底座升级与自有业务 / schema 升级分批，减少失败原因。若无法完整停止写入，必须设计并验证一致性快照方案，不能把顺序在线 dump 宣称为跨系统一致备份。

## 失败与恢复

预检失败不影响当前实例。备份失败且迁移尚未开始时，核对现场后恢复旧写入者。迁移开始后失败保持维护状态，保留现场；不能自动启动旧应用连接可能不兼容的库。

优先评估前滚。必须恢复时，在隔离目标校验同批备份、密钥、镜像与 schema，重建后复核 Git 对象、镜像 Digest、Issue、Release 和部署记录，再按授权切换。只验证 dump 非空或能列目录不算恢复通过。

M6 演练并记录实际恢复用时、可接受丢失窗口、存储规模与宿主配置；当前不承诺无测量的 RPO / RTO 数字。镜像回退与数据库恢复分别记录。具体通过条件见[验收](../planning/acceptance.md)。
