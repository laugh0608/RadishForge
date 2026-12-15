# 总体架构

全项目的模块归属、上下游、阶段和验证依据见[交互式架构与进度图](architecture-map.html)。

采用模块化单体，首版只验收 Gitea，Forgejo 是后续独立适配目标。M1-01 已交付 Go HTTP 入口、自有数据库连接、独立迁移与最小 React 工作台。M1-02 已接入标准 OIDC、显式绑定与解绑和资源只读授权。M1-03 已接入个人项目和代码只读入口，M1-04 已接入签名推送事件与持久化分支对账。M2-01 已验证 Issue 列表与详情、独立写授权、创建、标题正文编辑、评论及[关闭与重开](workbench-and-issues.md#关闭与重开-issue)。M2-02 已接入[创建时预设分类](workbench-and-issues.md#创建时预设分类)、[Issue 列表筛选](workbench-and-issues.md#issue-列表筛选)、[仓库标签](workbench-and-issues.md#仓库标签)、[负责人](workbench-and-issues.md#负责人分配与移除)和[里程碑分配、更换与清空](workbench-and-issues.md#里程碑分配更换与清空)。 [身份与访问](identity-access.md) · [项目工作台与 Issue](workbench-and-issues.md) · [首个事件与对账切片](#首个事件与对账切片)

```mermaid
flowchart TB
  U[用户] --> W[React 工作台]
  W --> B[Go API 与后台任务]
  B --> D[(RadishForge PostgreSQL)]
  B --> A[Gitea 公开接口适配]
  A --> G[Gitea Git / Issue / PR / Actions / Packages / Release]
  G -->|Webhook| B
  G --> R[独立 CI Runner]
  R -->|OCI 镜像与构建清单| G
  G --> C[独立受控 CD Runner]
  C --> E[测试与生产环境]
  B --> I[OIDC 发行方]
  U -.-> N[Gitea 原生高级功能]
  N --> G
```

## 组件与边界

| 组件 | 职责 | 不承担 |
| --- | --- | --- |
| React / TypeScript | 路由、交付视图、表单、可访问交互 | 保存上游 Token、直接读数据库 |
| Go 服务 | 会话、授权、聚合、发布与部署编排、审计 | Git 协议、通用流水线执行器 |
| PostgreSQL | 自有事实、队列、幂等键、缓存及迁移 ledger | 复制 Gitea 业务库 |
| Gitea 适配层 | DTO 转换、能力检查、超时与错误映射 | 通用多底座插件框架、私有 API |
| Gitea | Git / Issue / PR / Actions / Packages / Release | RadishForge 跨组件发布意图 |
| Runner | 执行固定工作流、构建与部署任务 | 替工作台决定业务授权 |

前端使用 React、TypeScript 与 Vite，路由和缓存依赖随真实用例引入。后端使用 Go 标准 HTTP 库和 `pgx` 访问自有库，版本由 `go.mod` 定义。后台任务先使用 PostgreSQL 持久化和租约；不预置 Redis、Kafka 或微服务。

## 接口

工作台仅访问自有 `/api/v1`。[OpenAPI 主文件](../../api/openapi.json)保留完整路由、共享组件、健康检查和事件入口。身份、项目与 Issue 的 Path Item 分别位于 [identity.json](../../api/paths/identity.json)、[projects.json](../../api/paths/projects.json)、[issues.json](../../api/paths/issues.json)。相对引用从所在文件解析，复制契约时保留整个 `api/` 目录。生成 TypeScript 客户端仍只传入主文件。当前生成器会把外部 Path Item 放进 schemas。[生成配置](../../apps/web/openapi-ts.config.ts)在解析时将这些路由引用还原到 paths，避免导出无关类型。升级生成器时复查[引用测试](../../scripts/tests/test_openapi.py)和[生成结果](../records/2026-12-15-m2-issue-state.md#契约与本地检查)。

外部兼容 API 使用独立入口 / 契约，不把自有业务 API 伪装成 GitHub；具体策略见[GitHub 兼容](github-compatibility.md)。

`GET /api/v1/health` 检查 HTTP 进程存活。`GET /api/v1/ready` 在两秒窗口内只读核对自有 PostgreSQL 迁移账本。工作台通过由同一份 OpenAPI 生成的客户端访问两项检查。浏览器始终请求同源 `/api/v1`，上游地址由开发代理或部署入口选择。 [自有 OpenAPI](../../api/openapi.json) · [生成配置](../../apps/web/openapi-ts.config.ts)

Git HTTP / SSH、OCI `/v2/` 及原生 Gitea 页面保持直接协议入口。建议工作台与 Gitea 独立 origin，避免路径重写破坏 Git、Registry、回调和附件 URL；最终域名由安装配置提供。前端运行时公开配置不能包含秘密。

## 状态同步

1. Webhook 在解析前按约定验证签名与体积，接收来源仅允许已登记底座。
2. 在确认持久化后返回成功，事件以底座标识、投递标识及有效载荷摘要去重。
3. 异步处理采用租约、有限重试、退避与失败队列；重复或乱序事件不能把终态改回运行中。
4. 关键状态以 API 重新查询，周期对账弥补丢失事件；记录同步水位和过期状态。
5. SSE 只传自有视图更新；断线重连后取快照，不宣称提供底座原生实时日志流。

Issue 创建和评论在发送前持久化请求 UUID、输入摘要与目标，收到可验证的上游编号后按原对象回读。[创建预设](workbench-and-issues.md#创建时预设分类)随创建请求一次提交，按类别独立核对。回执只保留核对所需的摘要和结果，当前分类以 Gitea 为准。

标题和正文编辑在发送前比较已读修订，连接同一自有数据库的工作台编辑按实例、仓库和 Issue 编号取事务锁，发送后按实际结果回读。关闭与重开、标签、负责人和里程碑变更共用这把锁，分别核对目标状态、选中集合或当前关联。上游写入结果不明时保留待确认状态，由用户核对后决定后续操作。发布与部署的跨系统步骤记录各自的已知结果，超时时先对账再决定后续操作。 [工作台写入合同](workbench-and-issues.md#创建-issue-与核对结果) · [持久化边界](domain-model.md#issue-写入回执) · [交付链路](delivery-flow.md)

### 首个事件与对账切片

M1-04 接收一个已登记 Gitea 实例的一个仓库分支的原生 JSON `push`。先在 1 MiB 上限内读取原始请求体并验证 `X-Gitea-Signature`，再解析 `X-Gitea-Delivery`、事件和稳定仓库 ID。HTTP 202 表示回执与工作已在同一 PostgreSQL 事务提交。相同实例、投递 ID 与正文摘要返回 `duplicate`，相同投递 ID 的不同正文返回冲突。收件箱保存投递 ID、摘要和接收时间，原始正文只在请求处理期间使用。 [原生头与签名](https://docs.gitea.com/usage/repository/webhooks/) · [自有契约](../../api/openapi.json)

每个来源至多一个活动对账任务。已排队的通知合并，处理期间收到新通知会在本轮之后再读一次，丢弃该轮可能过时的成功结果。后台工作以 30 秒数据库租约和递增的领取版本持有任务。租约到期可接管，旧工作者无法提交结果。单轮最多四次尝试，重试间隔为 2、4、8 秒。失败原因和租约可由部署人员查询。源登记绑定实例、站点 origin、仓库稳定 ID 与分支，变更这些坐标需使用新的实例标识。 [队列迁移](../../migrations/0006_gitea_events.sql)

Webhook 只触发查询。后台通过独立的只读凭据，在登记的 Gitea origin 上按稳定 ID 解析仓库，读取目标分支的完整提交 SHA，再复核仓库位置。周期查询恢复遗漏通知。查无结果、超时或失权时记录近期失败，并保留上一次成功观测及其时间。旧通知中的 SHA 不参与更新。对外兼容 Webhook、构建状态、发布、部署与业务事件消费者仍按对应阶段实现。 [部署入口](../deployment/strategy.md#启用-gitea-事件与对账) · [Gitea 分支接口](https://docs.gitea.com/api/operations/repo-get-branch/)

## 安全和运行边界

缓存按底座 / 资源划分，返回前重新核验用户权限；上游故障时保留明确的只读陈旧提示，无法确定权限时拒绝读取私有缓存。用户操作使用用户授权，后台机器人仅执行明确获授权范围。

平台进程不挂载 Docker socket；CI 和持生产凭据的 CD 不共用信任域。仓库内容、Issue Markdown、工作流输出和日志均为外部输入，显示前处理 XSS、链接与敏感信息；下载、回调、底座地址和外链代理限制 SSRF。

## 当前与规划源码布局

`apps/web/` 包含 React 工作台，`cmd/radishforge/` 包含 HTTP、迁移与事件操作命令，`api/` 维护自有契约，`internal/database/` 负责连接配置。`internal/identity/` 负责 OIDC、会话、Gitea 绑定、用途授权和受控仓库 / Issue 公开接口调用。`internal/projects/` 负责工作台项目归属、组件关联、仓库和 Issue 路由及写入回执。`internal/events/` 负责 Gitea 事件接收、队列与只读对账，`migrations/` 保存自有迁移，`tests/contracts/` 保存上游验证夹具。

下列示意同时列出当前目录和后续可能拆出的模块。Issue 现有实现以项目路由和受控 Gitea 调用为入口。

```text
apps/web/                  React 工作台
cmd/radishforge/            Go 入口（API、worker、迁移命令）
internal/identity/          会话、OIDC、绑定、授权及受控 Gitea 调用
internal/projects/         项目、组件、仓库关联、Issue 路由与回执
internal/builds/            构建查询与操作
internal/releases/         清单与发布编排
internal/deployments/      环境和部署意图
internal/events/           队列、事件与对账
internal/integrations/gitea/  上游公开协议适配的后续拆分位置
api/                       自有与兼容契约分开保存
migrations/                自有数据库迁移
integrations/gitea/custom/  品牌与导航扩展
deploy/                    容器、配置、发行锁定清单
tests/contracts/           真实上游契约样例
```

只在功能需要时建立模块。参见[数据模型](domain-model.md)、[身份](identity-access.md)与[交付链路](delivery-flow.md)。
