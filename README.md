# RadishForge · 萝卜锻坊

**从代码到可交付版本的自托管研发工作台。**

RadishForge 计划以 Gitea 为首选底座，使用 Go 业务服务与 TypeScript / React 工作台，连接 Git、Issue、PR、Actions、镜像、Release 和环境部署。优先通过公开协议与接口扩展，首版目标为不修改 Gitea 核心；Forgejo 保留为后续独立验证的适配目标。

当前已有仓库治理检查、本机隔离配置与 Gitea 真实协议探针。M0 已取得身份、普通用户权限、Issue、Release、OCI 和 arm64 工作流证据。托管 amd64 的原样工具链在 Node 安装步骤失败，仍待补证。M1 已接入 Go API、PostgreSQL、标准 OIDC、Gitea 显式绑定与解绑、个人项目、仓库浏览和单仓库分支对账。M2 已验证 Issue 列表与详情、独立写授权、创建、标题正文编辑、评论及[关闭与重开](docs/architecture/workbench-and-issues.md#关闭与重开-issue)。M2-02 已验证[仓库标签读取与单项增删](docs/architecture/workbench-and-issues.md#仓库标签)、[负责人分配与移除](docs/architecture/workbench-and-issues.md#负责人分配与移除)及[里程碑分配、更换与清空](docs/architecture/workbench-and-issues.md#里程碑分配更换与清空)。已支持[Issue 关键词与分类筛选](docs/architecture/workbench-and-issues.md#issue-列表筛选)和[创建时预设分类](docs/architecture/workbench-and-issues.md#创建时预设分类)。下一步在同一版本连续验收 Issue 和页面交互。M0 出口和 M1 阶段晋级仍按验收矩阵评审。日常分支为 dev，远端默认分支 master 要求通过 PR 与 `Candidate Quality`。 [当前状态](docs/status/current.md)

## 已确认方向

- Go + TypeScript + React；Web-first，桌面和窄屏都纳入验收。
- 支持 OIDC 登录，包括 Radish 等标准发行方；登录身份与 Gitea API 操作授权分开处理。
- Issue 是首版功能：列表、详情、创建、编辑、评论、开关状态、标签、负责人和里程碑；权威数据留在 Gitea。
- 尽可能直接兼容 GitHub 工作流、Actions 与常用 API。以精确版本、真实样例和行为证据定义兼容，不宣传未经验证的全面兼容。
- 复用 Gitea 的 Git、PR、Actions、Packages 和 Release；自有服务保存项目关联、发布清单和部署记录。
- 参考 Radish 的开发 / 本地容器 / 测试 / 生产分层，以及固定镜像、迁移、备份和恢复流程。
- 不要求运行 Radish、RadishNexus 或其他兄弟项目才能自部署。
- 原创软件、配置、工具与文档采用 [RadishForge Source-Available License 1.0](LICENSE)，允许内部使用与自托管。Gitea、Forgejo 和第三方部分遵循各自许可。

## 文档入口

| 要解决的问题 | 阅读入口 |
| --- | --- |
| 产品范围、家族分工 | [产品规划](docs/product-plan.md) |
| 整个项目有哪些模块、依赖什么、做到哪一步 | [交互式架构与进度图（单文件 HTML）](docs/architecture/architecture-map.html) |
| 技术结构与数据归属 | [总体架构](docs/architecture/overview.md)、[领域模型](docs/architecture/domain-model.md) |
| 登录、权限、账号绑定 | [身份与访问](docs/architecture/identity-access.md) |
| Issue 与 React 页面 | [工作台与 Issue](docs/architecture/workbench-and-issues.md) |
| GitHub 工作流及 API 兼容 | [兼容策略](docs/architecture/github-compatibility.md) |
| 构建、镜像、版本与环境 | [交付链路](docs/architecture/delivery-flow.md) |
| 安装、升级与恢复 | [部署方案](docs/deployment/strategy.md) |
| 整体规划如何拆分到近期工作 | [专题与子专题](docs/planning/topics.md)、[M0 子专题计划](docs/planning/m0-validation.md) |
| 先做什么、怎样算完成 | [路线图](docs/planning/roadmap.md)、[任务清单](docs/planning/tasks.md)、[验收矩阵](docs/planning/acceptance.md) |
| 开发与协作 | [AGENTS.md](AGENTS.md)、[开发原则](docs/development/principles.md)、[仓库治理](docs/governance/repository-governance.md) |
| 本机上游隔离验证 | [M0 契约配置与命令](tests/contracts/m0/README.md)、[首轮结果](docs/records/2026-11-01-m0-local-validation.md)、[授权组合结果](docs/records/2026-11-01-m0-auth-profile-validation.md)、[生命周期差异](docs/records/2026-11-04-m0-lifecycle-validation.md)、[Issue 契约](docs/records/2026-11-04-m0-issue-validation.md)、[Release](docs/records/2026-11-04-m0-release-validation.md)、[OCI 隔离取证](docs/records/2026-11-04-m0-oci-validation.md) |
| PR、分支保护与本地检查 | [Rulesets 策略](docs/governance/rulesets.md)、[检查入口](scripts/README.md)、[治理决定](docs/adr/0002-repository-governance.md) |
| 来源与决策 | [参考核查](docs/references/source-review.md)、[架构决策](docs/adr/0001-foundation.md) |

[全部文档](docs/README.md) · [贡献入口](CONTRIBUTING.md) · [安全策略](SECURITY.md) · [协作行为](CODE_OF_CONDUCT.md)

## 本地运行 Go 服务

从仓库根目录用 Go 1.26 或更高版本启动。默认监听 `127.0.0.1:8080`，在另一终端查询进程存活状态，结束时按 `Ctrl+C`。

```bash
go run ./cmd/radishforge serve
```

```bash
curl --fail --silent --show-error http://127.0.0.1:8080/api/v1/health
go test ./...
```

`RADISHFORGE_HTTP_ADDR` 接受 `IP:端口`，IPv6 用方括号，端口为 1 至 65535。`GET /api/v1/health` 返回 `{"status":"ok"}` 时表示 HTTP 进程正在响应。 [自有 API 契约](api/openapi.json)

## 接入自有 PostgreSQL

为 RadishForge 创建独立数据库。`RADISHFORGE_DATABASE_URL_FILE` 指向仅本进程可读的一行 PostgreSQL URL 文件，填写明确的主机、用户名、数据库和 `sslmode`。对正常部署使用 `verify-full` 和可信 CA，`disable` 用于本地隔离验证。API 和迁移命令各使用自己的角色文件。 [数据库与角色](docs/deployment/strategy.md#自有数据库初始化)

```bash
RADISHFORGE_DATABASE_URL_FILE="$migration_url_file" go run ./cmd/radishforge migrate apply
RADISHFORGE_DATABASE_URL_FILE="$migration_url_file" go run ./cmd/radishforge migrate verify
RADISHFORGE_DATABASE_URL_FILE="$api_url_file" go run ./cmd/radishforge serve
```

`GET /api/v1/ready` 在自有库可读且迁移账本与内嵌版本一致时返回 200。数据库未配置、未迁移、不可访问或账本不符时返回 503。

## 本地运行 React 工作台

启动 Go 服务后，从仓库根目录执行以下命令。前端使用 Node.js 24.16.0 或更高版本，默认在 `http://127.0.0.1:5173` 显示 API 与数据库状态。

```bash
cd apps/web
npm ci
npm run dev
```

浏览器访问同源 `/api/v1`，Vite 开发和预览代理默认转发到 `http://127.0.0.1:8080`。Go 服务使用其他地址时，为 Vite 进程设置 `RADISHFORGE_API_ORIGIN`。`npm run check` 从 `api/openapi.json` 生成客户端并执行类型检查，`npm run build` 产出 `apps/web/dist/`。部署静态文件时，由部署入口把同源 `/api/v1` 转发给 Go 服务。 [工作台说明](docs/architecture/workbench-and-issues.md)

## 启用工作台登录

完成自有数据库迁移后，为 API 角色授予两张会话表的对应权限。注册 OIDC confidential client，并将浏览器可访问的精确回调地址登记为 `<工作台 origin>/api/v1/auth/oidc/callback`。用受限文件保存 `issuer`、`client_id`、`client_secret` 和 `redirect_uri`，将文件路径设在 Go 进程的 `RADISHFORGE_OIDC_CONFIG_FILE`。私有发行方 CA 可通过 `issuer_ca_file` 配置。工作台会按配置显示登录和退出入口。 [OIDC 配置与会话合同](docs/architecture/identity-access.md#oidc-配置与会话合同) · [数据库角色](docs/deployment/strategy.md#启用-oidc-会话)

Gitea 账号绑定使用专用 OAuth 客户端和 `RADISHFORGE_GITEA_BINDING_CONFIG_FILE`。用户核对目标账号并确认后建立绑定，也可在工作台显式解绑。解绑清除本地资源授权和凭据，保留工作台会话与项目关联，Gitea 上游授权状态仍为未知。已启用绑定的环境升级时，迁移角色应用 `0007_gitea_unbind.sql`，再为 API 角色补充 `identity_bindings` 的 `DELETE` 权限。 [绑定配置](docs/architecture/identity-access.md#显式-gitea-账号绑定) · [数据库授权](docs/deployment/strategy.md#启用-gitea-账号绑定)

绑定完成后，可用独立 OAuth 客户端、数据库迁移和服务端密钥启用资源只读授权。用户在工作台授权后可读取指定仓库的基础信息，也可以停用工作台访问。 [配置与密钥](docs/deployment/strategy.md#启用-gitea-资源只读授权)

个人项目可以包含多个关联 Gitea 仓库的组件。配置数据库权限后，从工作台创建项目、添加组件并浏览目录、文本文件、分支、Tag 和提交。组件的 Issue 视图支持按状态、关键词、标签、负责人和里程碑组合筛选，分页后可查看详情。 [启用项目与仓库浏览](docs/deployment/strategy.md#启用个人项目和仓库浏览) · [Issue 只读入口](docs/architecture/workbench-and-issues.md#组件-issue-只读入口)

组件的 Issue 详情可读取评论。配置独立 Gitea Issue 写客户端和数据库权限后，用户可以创建 Issue、编辑标题和正文、发表评论，以及在详情页关闭或重新打开 Issue。可核实写入角色的个人仓库支持预设标签、负责人和里程碑。创建成功后逐类显示回读结果，分类缺失时请在已有 Issue 详情中调整。状态变更超时后可只读核对当前状态。 [启用 Issue 写授权](docs/deployment/strategy.md#启用-issue-写入) · [评论行为](docs/architecture/workbench-and-issues.md#issue-评论与提交回查) · [关闭与重开](docs/architecture/workbench-and-issues.md#关闭与重开-issue)

服务可接收已登记仓库的 Gitea 推送事件，并通过 PostgreSQL 队列按当前上游分支状态进行对账。部署人员可以查看最近观测与失败记录，或请求一次只读对账。 [启用事件与对账](docs/deployment/strategy.md#启用-gitea-事件与对账)

规划子域名可采用 `forge.radishx.com`，域名尚未配置，产品未上线或发布。
