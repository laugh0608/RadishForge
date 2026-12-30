---
maintenance: living
status: done
statusNote: M0 已冻结开发用协议及工作流组合，发行平台单独验收。
---

# M0-S01 候选组合与隔离验证方案

本页维护 M0-01 的候选来源、复现组合和隔离条件。初始核查见[来源记录](../records/2026-11-01-m0-s01-review.md)和[元数据](../records/2026-11-01-m0-s01-sources.json)，协议实测见[本机记录](../records/2026-11-01-m0-local-validation.md)和[分项回顾](../records/2026-11-04-day-review.md)。各项补证与评审条件见[M0 子专题计划](m0-validation.md)。

## 首批组合与支持边界

[2026-12-30 阶段复评](../records/2026-12-30-stage-review.md)冻结下表前三行，按实际用途分别复现。精确来源和配置见[来源快照](../records/2026-11-01-m0-s01-sources.json)、[组合核对](../records/2026-11-30-m0-first-support-combination.md)及 [arm64 平台摘要](../../tests/contracts/gitea-upstream/compat/runner-runbook.md)。后两行保留平台失败与发行候选，不归入开发支持结论。

| 用途 | 复现组合与证据范围 |
| --- | --- |
| 上游身份与协议 | OrbStack `linux/arm64`，Engine `29.8.2` / Compose `5.5.0`，Gitea `28.2.0-rootless`、PostgreSQL `18.6-bookworm`。固定镜像 index 与受控 OAuth 配置，覆盖已归档的普通用户、身份、Issue、Release、OCI 切片。 [本机契约入口](../../tests/contracts/gitea-upstream/README.md) |
| 工作流与制品 | UTM `4.7.5`、Debian 13 `20261123-2671`、`linux/arm64`、Engine `26.1.5+dfsg1` / API `1.45`、同版 Gitea 与 PostgreSQL、基础 Runner `5.2.4`、固定 arm64 job 镜像。单镜像组合使用独立 rootless BuildKit `0.35.1`。首版受控手动派发固定模板、只读入口和仓库级 Runner，原生 `environment` 审批依赖按明确拒绝处理。 [Runner 与镜像](../../tests/contracts/gitea-upstream/compat/runner-runbook.md) · [首版兼容边界](../architecture/github-compatibility.md#首版受控模板与环境审批边界) |
| M0 工作流工具链 | [原样例](../../tests/contracts/gitea-upstream/compat/toolchain.yml)在 UTM arm64 job 中验证了 Go `1.27.3`、Node `24.22.2` 和 npm `11.19.1`。 [工具链实测](../records/2026-11-24-m0-runner-arm64.md) |
| 原生 amd64 对照 | 五个镜像的 amd64 子 manifest 与 config 已静态核对，首批四个镜像已在托管 x64 实测。Gitea 原样工具链中检出和 `setup-go` 成功，`setup-node` 失败并跳过最终断言。日志超限，具体原因待发布准备期补证与复测。镜像原件的 Docker daemon 访问边界单独审查。 [输入与顺序](../../tests/contracts/gitea-upstream/compat/runner-runbook.md#固定输入与待回填项) · [托管实测](../records/2026-12-07-m0-x64-log-readback-run.md) |
| 发行目标候选 | 保留 Linux x86_64、Engine `29.9.2` / Compose `5.6.1` 的规划参考。正式支持使用明确选定并实测的版本，安装、升级及恢复按 M6 验收。 [部署策略](../deployment/strategy.md) |

**产品工程工具链单独维护。** [go.mod](../../go.mod) 指定 Go `1.26.0`，[Web 清单](../../apps/web/package.json) 要求 Node `>=24.16.0`，npm 依赖由[锁文件](../../apps/web/package-lock.json)固定。[PR Checks](../../.github/workflows/pr-checks.yml) 使用 Go `1.26.x` 和 Node `24.16.0`。M0 样例版本只用于兼容对照。

GitHub REST `2026-03-10` 与 gh `2.96.0` 是[首批对照输入](../../tests/contracts/gitea-upstream/compat/README.md)。独立普通角色及撤权对照仍待验证，按[对应兼容声明](acceptance.md#github-role-evidence)单列。

## 候选选择

下表保留 2026-11-01 初始核查时的候选与选型依据。实际使用时同时固定制品校验值。变更候选先记录原因与受影响契约，不自动追踪 `latest`。最终支持范围按阶段出口评审。

| 组件 | 候选 / 用途 | 选择依据与来源 | 许可边界 |
| --- | --- | --- | --- |
| Gitea | `28.2.0-rootless`；资源底座及独立测试 IdP 实例 | [28.2.0 发行说明](https://blog.gitea.com/release-of-28.2.0/)、[rootless 镜像说明](https://docs.gitea.com/installation/install-with-docker-rootless/)；延续原静态参考，已重新核对发布与镜像元数据 | 自有源码 MIT；不代表镜像内全部组件为 MIT |
| Gitea Runner | `5.2.4` 基础镜像，不含 DinD；只在后续 Actions 验证时启动 | [官方精确 Release API](https://gitea.com/api/v1/repos/gitea/runner/releases/tags/v5.2.4)、[安装说明](https://docs.gitea.com/runner/installation/docker/)；使用已发布 5.x 修订，不继续使用旧 `act_runner` 名称推断版本 | 源码 MIT；基础镜像及任务镜像另核查 |
| PostgreSQL | `18.6-bookworm`；Gitea / 测试 IdP 独立库和身份 | [支持版本](https://www.postgresql.org/support/versioning/)、[18.6 发行说明](https://www.postgresql.org/docs/18/release-18-6.html)、[镜像构建来源](https://github.com/docker-library/postgres/blob/e00e1bd34ec5c8a8e7ad89b273b3d42efaf6d5bc/18/bookworm/Dockerfile)；选正式受支持版本，不选 19 RC | PostgreSQL License；镜像系统包另计 |
| Go | `1.27.3`；初选的 Go 工具链 | [官方发行元数据](https://go.dev/dl/?mode=json)、[发行历史](https://go.dev/doc/devel/release)；核查时选取的稳定修订 | BSD-3-Clause，依赖另计 |
| Node.js / npm | `24.22.2` / 随附 `11.19.1`；初选的 Web 工具链 | [固定版本发行页](https://nodejs.org/en/blog/release/v24.22.2)、[发行索引](https://nodejs.org/dist/index.json)；选择已有维护历史的 24 LTS，26.13.0 LTS 已核对但不纳入首批 | Node.js MIT 及附带声明；npm Artistic-2.0 |
| Docker Engine | 发行候选 `29.9.2`；本机实际 `29.8.2` | [29.9.2 发行说明](https://docs.docker.com/engine/release-notes/29/#2992)；包含 29.9.1 之后的运行时安全修订 | Engine / CLI 源码 Apache-2.0；不等同 Docker Desktop 许可 |
| Docker Compose plugin | 发行候选 `5.6.1`；本机实际 `5.5.0`，使用 `docker compose` | [精确发行](https://github.com/docker/compose/releases/tag/v5.6.1)及官方 checksum；候选使用插件命令，不要求沿用旧文档中的 v2 主版本号 | Apache-2.0 |

源码定位：Gitea Tag `v28.2.0` 的标注 Tag 对象为 `1dc1ecdddcdc60ab14ec14e30e7bb4d84242f21f`，解引用到提交 `829b49c1ae96015e345f9d2a0eb1ea7acd5f31e1`；Runner Tag `v5.2.4` 指向 `ffd80101a317d6c3ef922dfb4856b629b3d60064`。Tag 对象 SHA 与源码提交 SHA 不混用。

Node 发行页标注 10 月 28 日，`dist/index.json` 标注 10 月 27 日。保留这一来源日期差异，以精确版本和制品 checksum 确认候选。初始核查时尚未创建 Web 清单和锁文件，样例选用该 Node 发行随附的 npm。

### 镜像与平台固定

| 镜像 | OCI index Digest |
| --- | --- |
| `docker.gitea.com/gitea:28.2.0-rootless` | `sha256:94807314454f6525994a3b76286ba12bc7e7f8cd14f61d9e67431767f8103306` |
| `docker.io/gitea/runner:5.2.4` | `sha256:e8b3c7a5ed435fec38d1faf730cb784606cdd1c02e8543b6b96525b53281e60a` |
| `docker.io/library/postgres:18.6-bookworm` | `sha256:5c4783a8cc3f0074912164f94dfa1be4e043438f0f707cf968d7af9a0d31a2c8` |

三个 index 的响应字节 SHA-256 与 Registry `Docker-Content-Digest` 一致，均列出 `linux/amd64`、`linux/arm64` 的子 manifest；平台 Digest 保存在来源元数据。初始来源核查只读取 index；随后本机验证按固定 index 拉取 arm64 镜像，实际产物见本机记录。平台清单、运行版本不等于源码构建来源证明，仍未验签供应链 provenance。

初次本机协议验证使用 macOS / arm64 上的 OrbStack，显式 context 为 `orbstack`，daemon 为 `linux/arm64`、Engine 29.8.2、Compose 5.5.0。复现时不修改本机工具或全局 context。发行目标的 amd64 安装、恢复与兼容另行验证，不以模拟或 arm64 结果外推。

拉取时使用 `镜像仓库@上述 index Digest` 并显式指定目标平台，核对所选子 manifest 与实际镜像。平台不在 index 中、哈希变化、标签漂移或拉取错误即停止，不能自动换架构、版本或关闭 TLS 验证。

### Runner 执行边界

固定 Runner 提交的 [Dockerfile](https://gitea.com/gitea/runner/src/commit/ffd80101a317d6c3ef922dfb4856b629b3d60064/Dockerfile)列出的 DinD 基线为 `docker:29.9.1-dind`，与发行候选 Engine 29.9.2 分开。协议验证 Compose 不包含 Runner，未执行 DinD 镜像。工作流取证单独使用基础 Runner 镜像。

平台 Gitea / IdP 不挂 Docker socket、不使用 privileged 或 host network。独立 Compose 项目、网络、卷用于资源归属与避免串数据，不宣称隔离同一 daemon 的管理权限。M0-S03 / S04 执行工作流时，先明确受控样例与 daemon 权限；不可信工作流、平台数据和生产凭据的信任隔离单独设计，不把专用 VM 作为当前身份 / API 验证的前置。

Runner 5.x 文档要求 Gitea 1.21+、Git 2.34.1+，JavaScript Action 的 Node 运行时取决于 Action 与 job 环境，不能从控制端 Node 版本推导。M0-S03 / S04 启动 Runner 前固定实际 job 镜像、Git / Node 版本和 Action commit；`builtin:checkout` 可作为独立样例，不能替代原 `actions/checkout` 的兼容取证。

<a id="runner-resumption"></a>

### 2026-11-10 Runner 分步恢复条件

2026-11-10 确认先做基础运行、再接续制品。当天暂停的是 Runner 执行，身份 / API 专用 Compose 及脚本始终要求关闭 Actions。工作流须使用独立操作单和当次授权。

2026-11-24 的 BASE-01 功能取证使用专用 UTM arm64 VM。12 月 7 日的原生 amd64 对照使用托管 x64 环境，工具链未通过。两条路径各自固定平台子 manifest 和 daemon。 [arm64 首条私有工作流](../records/2026-11-24-m0-runner-arm64.md) · [arm64 操作单](../../tests/contracts/gitea-upstream/compat/runner-runbook.md#arm64-首条私有工作流) · [托管 x64 失败记录](../records/2026-12-07-m0-x64-log-readback-run.md)

**基础运行的必要前提：**

- 正式工作流对照沿[已固定样例](../../tests/contracts/gitea-upstream/compat/README.md)的 Linux amd64 目标，先确认实际执行位置与资源。本机已有协议证据为 arm64，不外推 amd64；资源不可得时作一次明确的平台决定，不自动启动 VM、模拟或建设双平台矩阵。
- 固定 Runner、job 镜像及对应平台 Digest、Git、Action 所用 Node 和 commit；需要构建时再固定 BuildKit / Buildx 与实际 Engine。控制端 Node 不代替 job 运行时，候选表不代替实际输入回读。
- 明确 Runner 注册范围、daemon / socket 权限、挂载、网络、合成输入与清理归属。平台不挂 Docker socket；同一 daemon 下不同 Compose 项目不证明管理权限隔离。若实际权限会触及其他项目资源，先确定可接受的隔离执行方式，不默许扩大访问。
- 只执行已审阅的合成工作流；基础批不含 Registry 写凭据或生产秘密，不执行不可信代码。权限、environment、concurrency 和 fork 的负例仅使用无实际权限的 canary；隔离尚未证明时不放入真实秘密。
- 准备精确操作、资源 / 时间上限、失败停止、未知结果对账和清理方案，取得具体授权后执行；计划确认不代替本次运行授权。

**基础批交付。** 记录注册、私有检出、工具链、push / Tag / 手动触发与唯一 run / attempt 关联、日志、失败、取消 / 重跑及失联观察。使用不含推送步骤的受控样例时记录与原件的差异，结果仅覆盖已运行的样例。OCI 和 GitHub 普通角色另行取证。 [操作单](../../tests/contracts/gitea-upstream/compat/runner-runbook.md) · [arm64 生命周期实测](../records/2026-11-24-m0-runner-lifecycle.md)

**制品接续：** 基础批通过后，固定获准的测试 Registry 路径、私有命名空间、独立读写测试凭据与清理 / 撤权方式，再接一个微型镜像及 Release。核对 SHA → run / attempt → Digest，以独立读凭据拉取原制品。独立的发布包权限、留存及恢复证据可先按 [OCI 操作单](../../tests/contracts/gitea-upstream/compat/oci-retention-runbook.md)取得。2026-11-24 已在专用 arm64 VM 用 BuildKit v0.35.1 验证上述组合。Registry 或运行候选改变时复验受影响链路。 [arm64 单镜像与 Release 实测](../records/2026-11-24-m0-arm64-image-release.md)

[M0 开发组合](acceptance.md#m0-exit)已按归档实测冻结。再次运行前仍须核对当时输入、可用环境和授权。

## OpenAPI 与身份静态结论

2026-11-01 读取[Gitea 固定提交 OpenAPI](https://raw.githubusercontent.com/go-gitea/gitea/829b49c1ae96015e345f9d2a0eb1ea7acd5f31e1/templates/swagger/v1-openapi3.generated.json)，SHA-256 为 `c797dc2a94e070c19ea823cb4396829f234a745a7a8c90b4a686b91cbc4d278e`，与 2026-10-29 静态记录一致。共 342 个路径，Issue / Actions / Release 相关筛选命中 70 个；筛选不代表覆盖所有首版操作。`info.version` 仍为构建占位值，版本以固定来源确认。OCI 的 `/v2/` 属独立协议，不能从此 OpenAPI 推导其可用。

[OAuth2 官方文档](https://docs.gitea.com/development/oauth2-provider/)列出 Discovery、授权码、PKCE、UserInfo、JWKS 与细粒度 scope，并警示常见 OIDC scope 的默认资源权限较宽、未知 scope 可能回落到全权限。初始静态核查后，精确 28.2.0 的[本机证据](../records/2026-11-01-m0-auth-profile-validation.md)已复现三项原始 scope 差异，并验证受控组合；后续[生命周期切片](../records/2026-11-04-m0-lifecycle-validation.md)取得真实刷新到期、并发与原生单用户撤销证据，保留上游差异。

验证方案选择第二个独立 Gitea 实例作为标准 OIDC 测试发行方，复用同一镜像但使用独立 issuer、库、账号和密钥；资源 Gitea 另注册用户 OAuth 客户端。另用资源 Gitea 的 OIDC 端点构成第二 issuer，同邮箱样例只用于确认身份键不合并。该方案不增加 Radish 运行依赖，也不证明其他 IdP 实现兼容。

已验证的四种 OAuth 完整组合以[授权 JSON](../../tests/contracts/gitea-upstream/gitea-auth-profile.json)为单一来源：原登录 / 资源三种用途及后续独立 Release 用途，决定见[ADR 0003](../adr/0003-gitea-authorization-profiles.md)和[ADR 0005](../adr/0005-release-authorization-and-reconciliation.md)。OCI 的 package PAT / Registry Bearer 沿用[独立契约](../../tests/contracts/gitea-upstream/gitea-registry-profile.json)与[ADR 0006](../adr/0006-oci-authorization-and-digest-retention.md)，不扩充 OAuth scope。不能仅凭单个 scope 名称推定权限；只用隔离账号进行“仅 OIDC / 未知 scope”负例，保留意外扩大权限的原始结果，不能将未知 scope 回退视为成功。协议测试客户端不能代替工作台绑定 / 会话实现，产品验收按 IAM-01 / IAM-02 单独核对。

## 本机隔离配置

正式配置在 [compose.yaml](../../tests/contracts/gitea-upstream/compose.yaml)，操作入口为 [local.py](../../scripts/upstream-contracts/local.py)，真实上游协议探针为 [contracts.py](../../scripts/upstream-contracts/contracts.py)。它们是 M0 验证工具，不是自有业务服务；不引入第三方 Python 依赖、产品工程或密码库。使用说明见[契约验证入口](../../tests/contracts/gitea-upstream/README.md)。

| 项目 | 本批设置 |
| --- | --- |
| Docker | 仅在用户已启动 OrbStack 后显式使用 `orbstack` context；不启动 / 停止 OrbStack，不操作其他 context |
| 平台 | 原生 `linux/arm64`；固定来源快照中的 Gitea / PostgreSQL index Digest |
| 服务 | PostgreSQL + 资源 Gitea + 独立 IdP Gitea；应用分别使用独立 DB / DB 身份 |
| 资源归属 | 每批随机 `rf-m0-local-<8 hex>` Compose 项目，独立网络、六个命名卷及仓库 `.local/m0/owner.json` 标记 |
| 网络 | 数据库仅 internal 网络；两套 Gitea 另接任务 frontend 网络用于本机发布端口 |
| 端口 | 仅 `127.0.0.1:18443` 和 `127.0.0.1:19443`；数据库 / SSH 不发布 |
| 地址 | `https://localhost:18443`、`https://localhost:19443`；取证期间 issuer 保持不变 |
| TLS | 本批生成两天有效的测试 CA / localhost 证书，含 SAN / SKI / AKI；客户端显式加载本批 CA，不改系统 / 浏览器信任、不跳过校验 |
| 私密数据 | 仅 `.local/m0` 的 0700 目录与 0600 文件、任务专用配置 / secret 卷；密码、Token、私钥不写源码、命令参数或报告 |
| 权限 | 两套 Gitea 以 rootless 镜像默认用户运行；一次性 seed 容器仅在专用卷写配置并授予必要 CHOWN，完成即退出 |
| 预算 | 两套 Gitea 各限 1 GiB / 1 CPU，PostgreSQL 限 768 MiB / 1 CPU；本批首次下载 / 解包按实际记录，不升级宿主工具 |
| Runner | Compose 中不存在 Runner，Gitea Actions 明确关闭；无 Docker socket、privileged 或 host network |

PostgreSQL 18 镜像卷挂在 `/var/lib/postgresql`，使用上游空卷初始化机制创建两套应用库和非超级用户；不接触 Gitea 业务表。上游自身 schema 初始化由 Gitea 负责，不建立自有迁移。

本机所有测试对象使用合成账号、邮箱、私有仓库和 Issue。管理员仅用于普通账号准备及禁用账号负例；资源创建、读取、写入、用户 OAuth 授权和仓库撤权使用真实普通用户身份。初始化命令让 Gitea 自行生成随机管理员密码，工具仅在内存接收并写入本批私密目录，不将密码传为 CLI 参数。

### 执行与清理

下列命令只适用于隔离的身份 / API 验证。先只读确认 daemon 归属、实际版本 / 架构、任务名称与端口。下载、启动和真实取证前按[协作约定](../governance/collaboration.md)说明资源影响并取得当次授权。历史运行授权不延续。

```bash
python3 scripts/upstream-contracts/local.py prepare --context orbstack --auth-profile
python3 scripts/upstream-contracts/local.py pull
python3 scripts/upstream-contracts/local.py up
python3 -u -B scripts/upstream-contracts/contracts.py --mode profiles
python3 scripts/upstream-contracts/local.py status
python3 scripts/upstream-contracts/local.py cleanup
```

`prepare` 先拒绝既有运行目录或非 arm64 daemon，探测端口后生成归属、CA 和私密配置，执行 `compose config --quiet`。`pull` 只拉三个平台服务所需的两个固定镜像；`up` 拒绝复用已有任务容器 / 卷，先初始化专用卷，再启动并用受信任 TLS 的 `/api/healthz` 和容器 CLI 精确版本检查就绪。

scope 收敛已使用[单一授权配置](../../tests/contracts/gitea-upstream/gitea-auth-profile.json)与默认 `profiles` 模式，`--auth-profile` 为新实例设置短 Token、refresh rotation 和 `DISABLE_QUERY_AUTH_TOKEN = true`，旧配置对照须另加 `--legacy-query-auth`。原始差异通过显式 `--mode discovery` 保留；具体命令、已验证与未通过范围见[授权组合记录](../records/2026-11-01-m0-auth-profile-validation.md)，不能以受控组合结果替代原始上游兼容结论。

协议探针只访问登记的两个本机 origin，拦截 loopback OAuth 回调，无需额外回调服务器；通过公开 API 和原生登录 / 同意页表单验证协议，不依赖底座数据库或内部 Go 包。授权码、cookie、密码、Token 均不打印；写操作失败 / 未知时保留进度并拒绝直接整批重跑，先对账或确认本批合成数据后建立新批次。

默认结束执行 `cleanup`：按归属标记仅移除本批容器、网络、命名卷及 `.local/m0` 证书 / 凭据，保留脱敏证据。既有容器、卷、其他项目缓存及系统信任均不改；固定镜像留在共享下载缓存，不执行全局 prune。

### 验收范围

本机协议批覆盖两套实例健康 / 版本、TLS 信任边界、OIDC Discovery / JWKS / 签名 / 声明、授权码 PKCE、重放拒绝、普通用户私有资源、Issue 写入 / 回读、只读 scope、跨用户越权、资源撤权和 OAuth 授权删除行为。常见 OIDC scope、未知 scope 的广泛授权属于差异取证，不能把资源可读作为“仅登录”权限正确。

[M1 阶段复核](../records/2026-12-07-m1-stage-review.md)和[解绑实测](../records/2026-12-07-m1-gitea-unbind.md)另有浏览器登录、绑定、资源只读授权与本地解绑证据。[工作台与独立对账失权](../records/2026-12-30-m1-permission-validation.md)已有产品侧证据。新缓存和作业按 IAM-02 另验，Radish 发行方联测后置。Actions / Runner、OCI、Release、多组件交付、amd64 与生产均不由本机协议批验收。M0-01 已合并 M0-S02—S04 的证据与关键缺口决定，范围见[阶段复评](../records/2026-12-30-stage-review.md)。
