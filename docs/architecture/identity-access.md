---
maintenance: normative
---

# OIDC、账号绑定与访问控制

OIDC 是首版要求。M1-02 已接入工作台 OIDC 登录、服务端会话、显式 Gitea 账号绑定与解绑，以及独立资源只读授权、指定仓库读取和本地停用。 [会话实测](../records/2026-11-30-m1-oidc-session.md) · [绑定实测](../records/2026-11-30-m1-gitea-binding.md) · [资源授权](#资源只读授权与本地停用)

## 登录流程

工作台 → Go 创建登录事务 → 标准 OIDC 发行方授权码流程 → Go 校验并换取 Token → 创建服务端会话 → 浏览器获得 HttpOnly 会话 Cookie。

使用 Authorization Code + PKCE S256，校验 state、nonce、签名、issuer、audience、过期时间和必要 azp，回调严格匹配登记地址。Discovery 和 JWKS 只面向管理员登记的 HTTPS issuer，处理密钥轮换并限制外部取址，开发环回地址单独约定。

Radish 可通过标准 OIDC 接口作为发行方，实际联测已排到后续。没有外部 IdP 的独立安装可评估以 Gitea 的 OIDC 能力提供登录；M0 验证精确版本，不把普通 OAuth 身份响应当作已完成标准 OIDC 验收。默认不再建立一套工作台密码库。

### OIDC 配置与会话合同

通过 `RADISHFORGE_OIDC_CONFIG_FILE` 为当前实例登记一个标准 OIDC 发行方。JSON 文件填写 `issuer`、`client_id`、`client_secret` 和 `redirect_uri`。首次支持 `openid`、`RS256` 和 `client_secret_basic`。授权地址、Token 地址和 JWKS 都必须与登记 issuer 同属一个 HTTPS origin。服务端请求拒绝跳转，支持在 `issuer_ca_file` 指定私有发行方 CA。回调路径固定为 `/api/v1/auth/oidc/callback`，HTTPS 由部署入口提供，开发允许回环 HTTP。代理应保留浏览器的原始 Host。 [配置源码](../../internal/identity/oidc.go) · [OpenID Connect Core](https://openid.net/specs/openid-connect-core-1_0.html#IDTokenValidation)

登录与退出使用同源 POST。OIDC 事务绑定发起浏览器，保存随机 state 的摘要、nonce 和 PKCE verifier，五分钟过期。回调按 state 和浏览器标识原子消费事务后才交换授权码。签名、issuer、audience、必要 `azp`、过期、nonce 或提供的 `at_hash` 校验失败时拒绝建立会话。 [回调与会话入口](../../internal/identity/http.go) · [PKCE RFC 7636](https://www.rfc-editor.org/rfc/rfc7636)

会话按 `issuer + sub` 保存，数据库只保存随机会话标识的摘要。每次登录轮换标识，浏览器仅取得 Secure、HttpOnly、SameSite=Lax 的独立 Cookie。空闲上限为 30 分钟，绝对上限为 12 小时。API 会话查询只公开登录可用性与认证状态。退出撤销当前工作台会话，发行方浏览器会话由发行方管理。OIDC 访问、刷新和 ID Token 不写入会话或发给前端。 [会话持久化](../../migrations/0002_identity_sessions.sql) · [自有 OpenAPI](../../api/openapi.json)

## 显式 Gitea 账号绑定

绑定切片依赖已启用的工作台 OIDC。通过 `RADISHFORGE_GITEA_BINDING_CONFIG_FILE` 登记一个已核实的 Gitea 实例。受限 JSON 包含稳定的 `instance_id`、与 Gitea 签名声明一致的 HTTPS `issuer`、独立的 `client_id` / `client_secret` 和可选的私有 `issuer_ca_file`。`issuer` 使用站点根地址。回调登记为工作台公开 origin 下的 `/api/v1/auth/gitea/callback`。底座替换须使用新的实例 ID。 [部署配置](../deployment/strategy.md#启用-gitea-账号绑定) · [Gitea OAuth 入口](https://docs.gitea.com/development/oauth2-provider/)

工作台登录用户通过同源 POST 发起授权。Go 按当前会话、实例和随机 state 记录五分钟事务，使用 PKCE S256 与 nonce。回调按原会话原子消费事务，验证 RS256 签名、issuer、audience、nonce 和 Token 声明。通过认证的 introspection 还须返回 active、相同主体及完整的身份 scope。Go 再通过同源 Bearer 请求核对精确版 `28.2.0` 与 `GET /api/v1/user` 的稳定正整数 ID，两个来源的主体一致才进入待确认。 [RFC 7662](https://www.rfc-editor.org/rfc/rfc7662.html)

回到工作台后，用户核对 Gitea 登录名和稳定 ID，再提交确认。确认句柄仅在原会话有效，重选账号会替换上一事务。确认在同一 PostgreSQL 事务中消费候选与写入绑定，按 `工作台 issuer + sub + 实例 ID` 和 `实例 ID + Gitea 用户 ID` 约束唯一性。账号名只作显示快照。授权码交换所得的访问、刷新和 ID Token 在本请求结束后丢弃，前端只获得账号快照和待确认句柄。 [自有数据模型](domain-model.md)

### 显式解绑

用户在工作台确认解绑影响，再以同源 POST 提交当时看到的 `binding_id`。工作台按当前 OIDC 身份、配置实例和绑定标识核对。原绑定消失或已经替换时返回 409，旧页面上的确认无法解除新绑定。 [自有 OpenAPI](../../api/openapi.json)

同一事务删除绑定，级联清除本地资源授权及密文，并结束同一身份其他会话在该实例上未完成的绑定流程。旧候选、晚到回调及刷新结果无法恢复旧绑定或授权。保留工作台会话和项目、组件关联。重新绑定需要用户再次确认，仓库读取需要新的资源只读授权。Gitea 端授权状态仍为未知。 [解绑验证](../records/2026-12-07-m1-gitea-unbind.md)

## 上游资源授权

OIDC 登录成功只建立工作台身份。访问私有仓库之前，用户还须完成 Gitea OAuth 授权；首次绑定要求当前工作台会话和目标 Gitea 账号共同确认。键使用底座实例 + 上游用户 ID，禁止按用户名或同邮箱静默合并。

默认使用用户 Token 调用 Issue、仓库与 Release API。具体 Scope 必须根据精确版本验证；不能假定 `openid email profile` 天然只有身份权限。若部署版本只能提供较宽授权，必须明确展示范围并记录取舍，不能使用管理员 Token 隐藏缺口。

2026-11-01 在 Gitea 28.2.0 本机验证中，`openid email profile` 及带未知 scope 的样例均可读私有仓库。`openid public-only email profile` 的签名 ID Token 有效但 UserInfo 为 403，增加显式 `read:user` 后 UserInfo 200 且私有仓库仍为 403。此结论仅适用于该配置。M0-S02 已形成下述受控组合与白名单。[M0-S04](github-compatibility.md#closeout-disposition)保留原始差异和处理决定，不能把宽授权回落宣传为兼容通过。

### Gitea 受控授权组合

[ADR 0003](../adr/0003-gitea-authorization-profiles.md)记录受控组合与生命周期决定，[JSON](../../tests/contracts/gitea-upstream/gitea-auth-profile.json)承载 M0 OAuth 单一配置。11 月 1 日的[授权组合验证](../records/2026-11-01-m0-auth-profile-validation.md)覆盖最初三种用途；11 月 4 日的[Release 切片](../records/2026-11-04-m0-release-validation.md)增加第四种独立用途，原三种组合保持不变。四种用途分别注册 confidential client，以授权码 + PKCE S256、精确 callback 和首次用户同意执行；不同用途不共用凭据。

| 用途 | 本批能力与限制 |
| --- | --- |
| `identity` | 显式 public-only / read:user 组合，取得 UserInfo，私有仓库 / Issue 拒绝；不作为 Gitea 资源授权 |
| `resource_read` | 当前用户仓库与 Issue 读取，Issue 写入拒绝 |
| `issue_write` | 当前用户仓库读取与 Issue 路由组写入，不能创建仓库；仍需对象权限 |
| `release_write` | `openid read:user write:repository`，用于已验证的 Release / 附件操作；仓库写 scope 宽于 Release 按钮，仍需 Release 单元与对象权限，不授权 package / OCI |

**G19 原生行为**取决于凭据范围和当前用户权限。Gitea 28.2.0 要求仓库写 scope 才能在列表中看到草稿、按 ID 查看草稿详情或读取 REST 附件元数据。有 Release 单元写权限的普通写者持 `resource_read` 时，按 ID 查草稿和查询单个附件元数据均返回 404，按 Tag 查草稿及两路下载均返回 200。降为读者后，原凭据仍有效，按 Tag 查询与两路下载均改为 404。 [角色切换实测](../records/2026-11-09-m0-release-draft-role-transitions.md)

**产品对所有草稿入口统一授权**。列表、按 ID / Tag 详情、附件元数据和下载均须先验证独立 `release_write` 授权、当前用户的 Release 单元写权限及仓库、Release、附件的归属。只读用途一律拒绝。M4-01 / REL-01 还须验证各入口行为，对象存储直链按启用配置补验。 [ADR 0005 核查补充](../adr/0005-release-authorization-and-reconciliation.md#2026-11-09-草稿权限与字段清除核查)

校验完整组合而非仅校验单个名称：缺少 public-only 的合法名称组合也必须拒绝；创建应用、授权和刷新前均拒绝未知 / 缺失 / 额外 / 重复 scope 或错误 issuer。授权后核对实际 grant scope、签名身份和在线账号；刷新成功或 introspection HTTP 200 不代表凭据可用，缺失 / 非对象 / inactive 元数据、账号不符、拒绝或无法核实均停止。资源访问继续按实际上游对象权限判断，刷新不得恢复已撤销权限。

工作台已接入 `identity`、`resource_read` 与 `issue_write`，各自按独立白名单校验完整 scope。`release_write` 仅有 M0 上游证据。30 秒 TTL 仅用于隔离生命周期验证，正式资源 Token 生命周期另定。 [OAuth 验证源码](../../internal/identity/gitea.go) · [资源授权源码](../../internal/identity/resource_grant.go)

2026-11-04 的[生命周期切片](../records/2026-11-04-m0-lifecycle-validation.md)进一步界定 introspection 的表单参数与通用鉴权冲突。受控配置显式关闭表单 / 查询串资源 Token 鉴权，回读实际设置；正确客户端查询过期目标 Token 与错误客户端凭据分别处理。禁用账号仍可能刷新并得到 active metadata，在线账号复核继续作为必要拒绝边界；401 原因不明、网络未知和响应结构错误不进入可用状态。具体决定、并发刷新和历史差异保留见[ADR 0003 生命周期补充](../adr/0003-gitea-authorization-profiles.md#2026-11-04-生命周期补充决定)。

资源 Token 仅在服务端加密保存，密钥须独立于数据库、可轮换和备份，缺失时拒绝。**M1** 已在 Gitea 28.2.0 上实测[资源只读授权的自然到期、刷新、仓库失权和本地停用](../records/2026-12-07-m1-gitea-resource-read.md)。[显式解绑](../records/2026-12-07-m1-gitea-unbind.md)同批清除关联授权。真实 PostgreSQL 与[受控 TLS 替身](../records/2026-12-07-m1-gitea-resource-read.md#定向故障与范围)另验了刷新竞争、结果未知时不自动重放，以及停用或重授权后拒绝晚到结果。

同一授权记录串行刷新，超时或结果未知时停止使用相关凭据并保留结果对账。工作台分别报告产品侧停用与上游授权状态。停用后拦截依赖该授权的新操作、刷新和待执行作业，丢弃晚到结果。独立身份登录和其他授权保持原有范围，账号恢复也不得自动恢复已停用授权。新增缓存或待执行作业时，按 [IAM-02](../planning/acceptance.md) 验证缓存清理及执行前的失权复核。

Gitea 28.2.0 的单用户远端撤销由用户在原生授权应用设置页确认。工作台可引导用户前往经核实的入口。固定版公开 API 缺少该操作，PAT 删除、应用删除和 introspection 分别有独立语义。未核实的上游结果保留为未知，单个凭据拒绝只说明该凭据当前不可用。见 [ADR 0003 单用户撤销边界](../adr/0003-gitea-authorization-profiles.md#2026-11-09-单用户-grant-撤销边界)。

### 资源只读授权与本地停用

工作台在已确认绑定下发起独立 `resource_read` 同意。授权码回调原子消费原会话上的一次性请求，校验 PKCE、签名身份及 nonce，再通过受认证的 introspection 和 `/api/v1/user` 核对固定组合、在线账号、底座实例及已绑定的稳定 ID。刷新通过同一专用客户端在线复核 scope 与账号，并要求 refresh Token 轮换。 [配置与密钥](../deployment/strategy.md#启用-gitea-资源只读授权)

凭据以 AES-256-GCM 加密。认证数据绑定工作台身份、底座实例、Gitea 账号、客户端、授权版本和密钥 ID。服务端在 access Token 临近到期时，于数据库原子认领一次刷新，然后调用 Gitea。并发读取收到状态冲突，可在刷新完成后重新发起。刷新结果未知时停止使用该授权，旧 refresh Token 禁止自动重试。回调和刷新按授权版本提交，过期、停用和新授权均能拒绝晚到结果。 [数据模型](domain-model.md) · [时序验收](../records/2026-11-17-m0-oauth-revocation-timing-review.md#m1-防护验收)

账号区通过 Gitea 的公开 `GET /api/v1/repos/{owner}/{repo}` 核对对象访问，只返回稳定 ID、全名和可见性。工作台 API 不缓存仓库或凭据响应。停用清除本地密文并持久拒绝后续操作，保留 OIDC 会话和绑定，Gitea 授权撤销状态显示未知。[工作台 API](../../api/openapi.json)

仓库、代码、PR 和 Issue 通过[仓库读取入口](../../internal/identity/repository.go)发起的每次上游 GET 都先复核会话、绑定、授权用途与版本，包括分页、写后回读和按稳定仓库 ID 再次确认。已发出的请求可能完成。复核发现授权不再有效时，停止后续读取，丢弃未通过最终核对的结果。写入可能已生效时保留待核对状态，不重发。单分支对账使用[独立只读身份](overview.md#首个事件与对账切片)，不借给工作台用户读取。[分项复核](../records/2026-12-30-m1-access-review.md) · [真实私库与独立对账验收](../records/2026-12-30-m1-permission-validation.md)

[只读 PR 摘要](workbench-and-issues.md#pr-summary)只使用当前用户的 `resource_read`。组织团队可能保有 `repo.code` 却失去 `repo.pulls`，按仓库 ID 查询仍可返回同样的对象。列表返回前须再次通过 PR 单元读取验证权限。上游拒绝时丢弃已读摘要和链接。[组织团队实测](../records/2026-12-30-m1-pull-summary.md#在途撤权与修复)

[Issue 列表筛选](workbench-and-issues.md#issue-列表筛选)与候选目录仅用当前操作者的 `resource_read`。按稳定 ID 校验目标仓库及筛选项，负责人目录反映可分配用户，读取目录不授予分配权限。组织团队失去 `repo.issues` 时，`repo.code`、仓库元数据和三个分类目录仍可能可读。工作台[独立复核 Issue 单元](workbench-and-issues.md#组件-issue-只读入口)，拒绝时不交付内容或通过筛选错误暴露候选存在性。[组织私库实测](../records/2026-12-30-m2-issue-unit.md) [筛选实测](../records/2026-12-15-m2-issue-filters.md)

组织私库的[继承标签实测](../records/2026-12-30-m2-inherited-labels.md)中，`resource_read` 与 `issue_write` 都能读取仓库标签和 Issue 已选集合，访问组织标签目录均返回 403。沿用现有 OAuth scope。工作台只允许针对仓库目录 ID 发起变更，阻止通过互斥标签间接移除继承项。目录外标签仅显示在已选集合，不扩大授权或借用所有者身份。

### Issue 写授权

使用 `issue_write` 打开写入或回执查询时，先核对当前用户的 Issue 单元访问。发送前核对仓库、单元及本地授权，评论复读目标 Issue。实际变更由 Gitea 判权，回读时再验访问权限。已发送但未能确认的请求保留待核对状态。写授权单独失效时，页面仍按独立的只读授权判断可见范围。

写授权使用独立 confidential client、回调和同意流程。固定 scope 为 `openid read:user read:repository write:issue`。Gitea 的 `write:issue` 覆盖 Issue 路由组，工作台通过该授权创建 Issue、编辑标题和正文、发表评论、[关闭与重开](workbench-and-issues.md#关闭与重开-issue)、[单项增删仓库标签](workbench-and-issues.md#仓库标签)、[负责人分配与移除](workbench-and-issues.md#负责人分配与移除)及[里程碑分配、更换与清空](workbench-and-issues.md#里程碑分配更换与清空)。目录可见性和分配权限分别核对。授权记录及凭据认证数据包含用途，写授权停用只清除对应记录的凭据，显式解绑清除该绑定下的两种授权。实际仓库权限随每次操作向 Gitea 核对。 [部署配置](../deployment/strategy.md#启用-issue-写入) · [实际权限与停用验证](../records/2026-12-11-m2-issue-create.md)

[创建预设](workbench-and-issues.md#创建时预设分类)在发送前用 `issue_write` 重新核对分类目录。Gitea 28.2.0 的个人仓库须启用 Issue，所有者类型为 `User`。当前操作者的稳定 ID 须能在负责人目录中解析为登录名，公开 `GET /repos/{owner}/{repo}/collaborators/{login}/permission` 须返回同一 ID、登录名及 `write`、`admin` 或 `owner` 角色。仅有 `push` 或能看到候选不足以放行。普通读者可只提交标题与正文。组织成员的 Issue 读取和评论回查无法证明分类分配权限，组织仓库暂不开放预设。[多选标签](../records/2026-12-30-m2-exclusive-presets.md)在角色检查前后核对所选标签，仍以当前用户写授权复核仓库与 Issue 单元。最后检查后仍可能降权，按实际回读逐类核对。 [预设实测](../records/2026-12-15-m2-issue-presets.md)

## 权限模型

| 领域 | 判定方式 |
| --- | --- |
| 仓库 / Issue / PR | 用户在 Gitea 的实际资源权限；工作台角色不能扩大 |
| 镜像 | 用户 / 组织包权限单独检查，不从关联仓库权限推导 |
| 发布 | 仓库发布权限 + 工作台项目发布权限 |
| 部署 | 当前用户项目 / 环境部署权限 + 受限执行身份 |
| 平台配置 | 管理员角色；不能自动获得所有客户仓库内容 |
| 后台同步 | 明确范围的机器人授权，审计其来源及撤销 |

包与仓库关联仅保存关联记录，包可见性按所有者和当前组织权限判定。首版以私有组织作为制品隔离边界。需要项目间严格隔离时，分别验证不同组织或独立 Registry 的直接拉取权限。 [包权限核查](../records/2026-11-09-m0-package-access-mechanisms.md)

2026-11-04 的[OCI 切片](../records/2026-11-04-m0-oci-validation.md)使用独立的[Registry 契约](../../tests/contracts/gitea-upstream/gitea-registry-profile.json)：普通用户 `read:package` / `write:package` PAT 经固定同源 `/v2/token` 交换 Registry Bearer，不复用 OAuth 凭据。私有组织非成员及只有仓库协作权的用户直接拉取被拒绝；组织成员的读取基线与 team package 写权限分别判断，缺少 package 单元不等于没有读取权。公开个人包关联私有仓库仍可读，Registry 的 pull 请求参数也不能收窄 write PAT，不能承诺逐仓库包隔离或仅凭 query 得到只读凭据。

团队降权、移出私有组织和禁用账号已对旧 Registry Token 的相应操作生效。**G27** 单独核对删除 PAT 的影响。删除 PAT 后，原 PAT 交换返回 401。固定版 JWT 校验不回查来源 PAT，原 Registry JWT 仍可读取、开启上传，并换发可用的后继令牌。后继令牌保留原用户和 scope，声明的到期时间更晚。真实到期和连续换发未验证。 [ADR 0006 核查补充](../adr/0006-oci-authorization-and-digest-retention.md#2026-11-09-包可见性与-registry-scope-核查) · [G27 换发实测](../records/2026-11-09-m0-registry-bearer-reissue.md)

[首版决定](../adr/0006-oci-authorization-and-digest-retention.md#first-release-oci-decisions)接受已复制 Bearer 仍可访问与换发的风险，不承诺远端失效时限。产品停用、上游 PAT 删除、原 PAT 交换被拒和旧 Bearer 行为须分别记录。M3-02 / ART-01 联动 IAM-02 验证停用后拒绝新操作及待执行作业、清除关联缓存、迟到结果不得重新激活授权，并按实际状态对账在途请求。

排队到实际执行之间重新检查授权。生产 Runner 只消费已授权、固定清单和固定工作流的部署意图，不能接受普通 PR 任意指定目标、命令或秘密。用户失权时新操作拒绝，正在运行的外部任务记录已发生副作用与可取消范围。

## 会话和失败行为

Cookie 采用 Secure、HttpOnly、适当 SameSite；登录后轮换会话 ID，写请求防 CSRF，配置合理空闲与绝对过期时间。工作台登出和 IdP / Gitea 全局登出是不同动作，界面准确说明。

发行方不可用、Token 无效、权限不可核实分别显示；私有数据默认拒绝。测试跨用户资源猜测、同邮箱不同 issuer、重放回调、错误 audience、权限撤销和后台机器人越权。
