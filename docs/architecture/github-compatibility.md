---
maintenance: normative
---

# GitHub 兼容策略

状态：目标与验收设计，尚无已通过 GitHub 等价验收的兼容项；已有 Gitea 原生身份 / Issue / Release / OCI 切片证据及下列 M0 差异基线。以减少用户修改工作流和调用脚本为目标；每个承诺必须对应精确版本与行为证据。

## 三个独立层面

1. 工作流语法及 Action：文件发现、事件、表达式、context、job / step、Runner 与 Action 运行时。
2. API 与 Webhook：路径、字段、分页、状态码、认证、签名、事件语义及客户端使用。
3. 权限与部署语义：Token scope、fork PR、环境保护、并发、取消、审批与身份令牌。

某个 Action 跑通不证明 GitHub API 兼容；YAML 被解析不证明权限与环境字段生效；OIDC 用户登录也不等于 Actions 的工作负载 OIDC。

## 记录方式

每条记录包含：GitHub 文档 / REST API version、Gitea 和 Runner 精确版本、Action 仓库及 commit、运行平台、原始样例、改动 diff、预期 / 实际、证据、限制与负责人。状态限定为：待验证、直接兼容、需配置、需适配、不支持。只有原始行为验证通过才能标“直接兼容”；仅替换 endpoint / Token 的情况标“需配置”。

M0 固定[首批对照样例](../../tests/contracts/gitea-upstream/compat/README.md)和差异基线，M3 验收产品兼容范围。四份原始工作流固定六个 Action 提交，执行输入与通过条件随样例保存。

- **REST 与客户端**。2026-11-09 核对的 [GitHub REST 版本](https://docs.github.com/en/rest/about-the-rest-api/api-versions#supported-api-versions)为 `2026-03-10` 与 `2022-11-28`。首批使用前者和 GitHub CLI `v2.96.0`，旧版保留独立 profile。仓库、Issue 和 Release 已取得 [GitHub 所有者与匿名参考](../records/2026-11-09-m0-github-rest-reference.md)、[所有者只读 PAT 写入及删除后拒绝](../records/2026-11-09-m0-github-owner-pat.md)与 [Gitea 同源普通角色对照](../records/2026-11-09-m0-gitea-rest-comparison.md)。GitHub 独立普通角色读写与撤权仍缺证据。
- **运行与日志**。Gitea 专用 arm64 VM 的[生命周期夹具](../records/2026-11-24-m0-runner-lifecycle.md)中，分支和 Tag 各触发一个 run。轻量 Tag 的 run 省略 `head_branch`，按 Git ref、工作流 `path`、SHA 与日志核对。取消后重跑沿用同一 run，按 attempt 和 job ID 可分别读取原取消日志与新成功日志。顶层 `repository_id` 实测为 0，须用嵌套仓库 ID、全名及作用域路径核对归属。
- **平台**。M0 完成[两套 arm64 开发组合](../planning/m0-s01-baseline.md#首批组合与支持边界)评审。托管原生 amd64 原件的失败保留在下表，日志补证、复测和发行支持结论在发布准备期处理。

<a id="role-comparison"></a>

### 普通角色的声明条件

依据[验收矩阵](../planning/acceptance.md#github-role-evidence)，M0 固定参考样例、已知差异和适配边界。普通角色对照随具体声明补验，当前相关能力均为**待验证**。验证同一能力时，分别记录原生 Gitea、GitHub 参考端和实际产品入口的结果。只对已验证的版本、操作、角色和配置给出结论。

| 声明涉及的行为 | 声明前须能核对的证据 |
| --- | --- |
| 私库或提交读取、Issue 读写、Release 及附件 | 独立普通用户的有效身份和对象权限，按角色区分允许与拒绝。用有权身份回读目标、写入结果及拒绝后的零副作用 |
| 降权或移除协作者 | 同一凭据仍能识别原用户，目标权限确已变化，复查资源访问及写入。身份校验失败单列为凭据结果 |
| 工作流、fork 或审批 | 对应身份、可见性与参考环境可用，配对记录事件、权限限制、审批和可见副作用。REST 读写通过不能替代工作流验收 |

按[角色操作单](../../tests/contracts/gitea-upstream/compat/rest-runbook.md#普通角色取证的目标选择)选择获准的账号与仓库。个人私库的写者与移除证据不覆盖组织的 Read / Write 角色。缺证时仅说明已测端的行为和限制，保留对应声明待验。

## 首批工作流测试矩阵

### M0-S04 四份原始样例的证据范围

| 原件 | Gitea 28.2.0 / Runner 5.2.4 · Linux arm64 | COMP-01 尚缺的证据 |
| --- | --- | --- |
| `toolchain.yml` | 原件通过私有 checkout、Go / Node / npm 版本断言和 marker 核对。Runner 标签绑定固定 arm64 job 镜像。 [运行记录](../records/2026-11-24-m0-runner-arm64.md) | 托管原生 amd64 中，Gitea 内层检出和 `setup-go` 成功，`setup-node` 失败，版本断言跳过。需补齐错误日志与原件成功结果，GitHub 参考端的原件运行亦待验证。 [托管 x64 日志取证](../records/2026-12-07-m0-x64-log-readback-run.md) |
| `image.yml` | 已验证 Git 检出、rootless BuildKit、按 Digest 晋级和独立读者下载。arm64 夹具用 Git / buildctl 替换原件的 Action 步骤。 [夹具与原件的差别](../records/2026-11-24-m0-arm64-image-release.md) | 原件使用 `docker-container`，先明确独立 Docker daemon 接入边界，再在原生目标取证 checkout、login、setup-buildx 和 build-push，双端核对 Digest 与源码。 [组合核对](../records/2026-11-30-m0-first-support-combination.md#收口顺序) |
| `policy.yml` | job 权限验收失败。已核实仓库权限上限的继承与持久性，[关闭仓库 Actions 可拒绝手动派发](../records/2026-11-24-m0-actions-settings.md)。另一个固定模板通过[只读列表入口](../records/2026-11-24-m0-arm64-readgate.md)取得拒绝和零新增证据，首版已采纳该模板适配范围。固定版原生不支持环境审批。同组第二次派发自动取消活动 job 并成功结束。 [逐项结果](../records/2026-11-24-m0-arm64-actions-policy.md) | 原生 amd64、GitHub 普通身份和具备所选审批规则的参考环境 |
| `fork.yml` | 待验证。同仓 PR 与受控 fork PR 需要成对核对事件、审批设置及合成 canary 的可见性。 | 两端的私有仓库、获准的独立贡献者及配对 PR 记录 |

### 首版受控模板与环境审批边界

2026-11-30，所有者确认首版采纳单一私有 Issue 列表的固定模板，分类为「需适配」。已测范围为 Gitea 28.2.0、Runner 5.2.4 的 arm64 手动派发，采用已审阅的模板、受保护的引用和发现目录、固定仓库级 Runner 及只读资源入口。普通写者的 11 项负例均为零新增 run / job。该路径限已冻结的[开发组合](../planning/m0-s01-baseline.md#首批组合与支持边界)。 [准入实测](../records/2026-11-30-m0-arm64-template-admission.md) · [出口复核](../records/2026-11-30-m0-exit-review.md)

对依赖原生 `jobs.<job_id>.environment` 审批的工作流，首版在受理执行前返回明确的不支持错误并拒绝派发。受控仓库已实测单字段变体的模板更新和分支创建拒绝、原生派发 404 及零新增 run / job。产品入口的拒绝原因与零上游派发归 M3 `COMP-02` 验收。RadishForge 的手动生产部署按 M5 重新授权、固定来源、环境锁和独立 Runner 验收，生产凭据仅由受控部署执行使用。 [拒绝实测](../records/2026-11-30-m0-arm64-environment-denial.md) · [CD 信任边界](delivery-flow.md#cd-信任边界)

### 按能力验收

“入选”指进入[原始样例对照](../../tests/contracts/gitea-upstream/compat/README.md#工作流样例)，通过条件限固定的输入、角色、版本和平台。M3-03 / COMP-01 记录逐项行为与改动，COMP-02 对选中路径的关键权限负例单独验收。

| 能力 | 首批范围 | 证据与待验项 |
| --- | --- | --- |
| 文件发现与事件 | 入选原件的 `.github/workflows`、手动派发与输入、轻量 Tag 推送、同仓与 fork PR | 逐次核对触发数量、SHA、ref、actor 和 event payload。独立夹具核查 `.gitea/workflows` 与双目录优先级，保留未验证项 |
| 执行与上下文 | 入选原件使用的 job、step、表达式与 context | 按真实运行核对输出、失败传播、取消与重跑。arm64 生命周期证据限固定夹具 |
| 私有检出与工具链 | 入选 `actions/checkout`、`setup-go`、`setup-node` 的固定提交 | arm64 原件已通过。原生 amd64 在 `setup-node` 失败，出网与安装失败原因待取证 |
| 镜像构建 | 入选 `docker/login-action`、`setup-buildx-action` 与 `build-push-action` | 原件待验。arm64 替代夹具仅证明该组合下的构建、源码与 Digest 读回 |
| 权限、审批和并发 | 入选 `permissions`、`environment`、`concurrency` 及 fork PR 的 Token 与秘密隔离 | 只读 job 的权限验收断言失败，同组取消有 arm64 证据，fork 仍待成对验证。原生环境审批不支持 |
| 受控模板 | 需适配，仅限[单一私有 Issue 列表](#首版受控模板与环境审批边界) | arm64 手动派发已有准入证据。产品对不支持的审批依赖须明确拒绝并验证零上游派发 |
| Release 附件与 Actions 日志 | 入选[独立 REST 样例](../../tests/contracts/gitea-upstream/compat/README.md#rest-与客户端样例)，归 M3-04 / COMP-03 | 分别核对附件字节、日志下载权限与跳转目标。客户端调用和双端拒绝仍须对照 |
| 缓存、通用制品与复用 | 首批未选中，后置 cache、`upload-artifact` / `download-artifact`、复用工作流 | 后续独立验证版本协议、下载权限、保留期和输入 / 秘密传递。附件或日志下载不能证明通用制品协议可用 |
| 扩展检出与身份 | 首批未选中，后置 submodule、LFS 与工作负载 OIDC | 后续另验检出权限、id-token 请求、issuer / audience / subject 与目标云信任 |

更广的 push、schedule、分支 / 路径过滤、needs、if、matrix、env、outputs、服务容器、fetch-depth 和 composite Action 等能力，按实际入选用例覆盖的行为判断，不从单个成功样例推导通用支持。

Action 的主版本标签仅用于发现，验收及发行锁定具体提交；分别记录 JavaScript、Docker、composite 的运行时条件。官方对照页可能随主线变化，不把旧文档中的“忽略字段”列表或新文档中的支持声明直接套到所有版本。

发现静默忽略的权限 / 环境 / 并发字段时视为失败。可在工作台受控模板中拒绝执行，或以自有部署授权 / 锁补足并标记“需适配”；不能声称已覆盖用户直接推送的任意 YAML。若底座不能强制关键边界，首版限制工作流与 Runner 信任范围，而不是仅靠 UI 提醒。

## API 与 Webhook

Gitea 原生 API 是独立契约，不能直接把 `/api/v1` 重命名为 GitHub API。M0 固定[原始请求](../../tests/contracts/gitea-upstream/compat/README.md#rest-与客户端样例)的仓库基址，GitHub 使用 `https://api.github.com/repos/{owner}/{repo}`，Gitea 使用 `/api/v1/repos/{owner}/{repo}`。工作台沿用自有 API。兼容入口建议以独立基址下的 `/repos/{owner}/{repo}` 为仓库路径，实际部署域名由安装配置提供。入口实现与客户端行为按 M3-04 验收。

首批优先级：仓库 / 提交只读，Issue 列表与创建 / 评论 / 状态，Release 与附件，Actions 工作流触发 / runs 查询 / 取消 / 重跑。每项对照字段、分页与 Link、错误体、状态码、权限、时间格式、上传域名、速率限制及未知字段行为。无法等价映射时明确拒绝或公布差异，不返回看似成功但语义改变的结果。

使用用户自己的 RadishForge 兼容 Token（设计候选）或经验证的授权映射；不能把任意 GitHub Token 当作 Gitea 凭据。Token 必须可撤销、限定 scope，并绑定真实上游用户权限。禁止把 Token 透传至任意用户提供的地址。

Webhook 另验收 event 名、action、payload、投递 ID、HMAC、重放与重试。接收 Gitea webhook 和对外提供 GitHub 形状事件是不同通道，保留来源，不伪造为 github.com 发出的事件。

## M0 现有差异基线

本节是 M0-S04 的已取证输入，不是新的兼容状态矩阵或阶段放行。`M0-G01`—`M0-G27` 仅为差异引用编号，不增加任务 / 验收项；执行状态仍由 [tasks](../planning/tasks.md)维护。前三项 scope、两项生命周期、一个公开撤销接口缺口及十二项 Issue 差异的原始输入见[基线记录](../records/2026-11-04-m0-gap-and-delivery-preparation.md)；接续五项 Release 与四项 OCI 差异分别见[Release 记录](../records/2026-11-04-m0-release-validation.md)和[OCI 记录](../records/2026-11-04-m0-oci-validation.md)。原始来源和命名记录可定位，不按复现批次数重复计数；先前导出快照不回写。

表中处理沿用 [ADR 0003](../adr/0003-gitea-authorization-profiles.md) / [ADR 0004](../adr/0004-issue-validation-and-reconciliation.md) / [ADR 0005](../adr/0005-release-authorization-and-reconciliation.md) / [ADR 0006](../adr/0006-oci-authorization-and-digest-retention.md)的 M0 约束和后续实现契约；没有新增自动远端撤销、生产幂等、强制制品保留或任意工作流兼容承诺，也未批准缩减关键权限要求。

| 编号 | 已取证的原始行为 | 现有处理与仍须保留的边界 |
| --- | --- | --- |
| M0-G01 | public-only 原身份组合 UserInfo 403 | 使用显式 `read:user` 完整身份组合并复核私有资源仍拒绝；原组合不宣称可用 |
| M0-G02 | 常见 OIDC scope 能读私有仓库 | 身份与资源客户端 / 凭据分离，校验完整组合；不保证任意第三方应用受限 |
| M0-G03 | 未知 scope 被接受并能读私有仓库 | 联网前拒绝未知组合、回读实际 grant；不宣称上游已拒绝原始请求 |
| M0-G04 | 旧配置过期 Token introspection 401 | 受控实例禁用查询 / 表单资源鉴权后 inactive；错误 secret 和原因未知的 401 仍拒绝，不伪造 inactive |
| M0-G05 | 禁用账号仍可 refresh / active | M1 [资源只读授权](identity-access.md#资源只读授权与本地停用)已接入在线账号复核和本地停用。复核失败即拒绝使用，账号恢复不得自动恢复已停用授权。缓存与后台失权仍须按 IAM-02 验收 |
| M0-G06 | 固定公开 REST / Discovery 无单用户 grant 撤销端点，`DELETE /api/v1/token` 删除 PAT | 原生 UI 撤销与[重启持久性](../records/2026-11-17-m0-oauth-restart-validation.md)已实测。产品侧停用与上游状态分别报告，公开自动撤销缺口保留。见 [ADR 0003 撤销边界](../adr/0003-gitea-authorization-profiles.md#2026-11-09-单用户-grant-撤销边界) |
| M0-G07 | 外仓库标签添加 200、无改变 | 当前目录前检 + 写后核对；原始接口仍忽略输入 |
| M0-G08 | 不存在标签添加 200、无改变 | 明确拒绝失效 ID，不把 200 当作分类已完成 |
| M0-G09 | 小数标签 ID 200 且 labels 改变 | 仅接受真正整数，拒绝小数 / 布尔 / 重复 ID；不沿用数值截断 |
| M0-G10 | 外仓库里程碑编辑 500 | 核对当前仓库归属，错误后回读；不将其标为正确 4xx |
| M0-G11 | 不存在里程碑编辑 500 | 前检及结果核对；删除竞态仍可能使前检过期 |
| M0-G12 | 不存在负责人编辑 500 | 当前可分配目录校验，角色授权另查；不自动重试 |
| M0-G13 | 复合编辑 500 后标题已变 | 回读并呈现部分完成、保留草稿；不承诺整个 PATCH 原子性 |
| M0-G14 | 外仓库标签参与创建 201，分类丢失 | 前检及逐字段回读；Issue 已创建，不能因分类缺失再创建一条 |
| M0-G15 | 外仓库里程碑参与创建 201，分类丢失 | 同上；不宣称整体请求成功或自动删除补偿 |
| M0-G16 | 无效标签筛选 200，结果变宽 | 失效约束明确失败，不移除约束回退；没有证据证明跨用户泄漏 |
| M0-G17 | 无效里程碑筛选 200，结果变宽 | 同上；目录前检不能替代结果 / 权限核对 |
| M0-G18 | 仓库读者创建 Issue 201，分类字段被忽略 | 区分正文创建与分类权限；不能从 scope 或创建成功推导分类管理权 |
| M0-G19 | 有 Release 单元写权限的用户持只读 scope，按 ID 查草稿为 404，按 Tag 查草稿和两路下载为 200。普通写者降权和撤权后，原凭据在这三个入口均为 404 | 产品统一要求 Release 写用途和当前单元写权限，原生差异保留。 [角色切换实测](../records/2026-11-09-m0-release-draft-role-transitions.md) · [ADR 0005 核查补充](../adr/0005-release-authorization-and-reconciliation.md#2026-11-09-草稿权限与字段清除核查) |
| M0-G20 | Release PATCH 空 name / body 为 200，原值保留；原生页面可清空草稿说明，空标题返回 400 | 保留固定版公开自动清除缺口，可引导用户在原生页面手动清空草稿说明。 [原生编辑实测](../records/2026-11-09-m0-release-native-edit.md) · [ADR 0005 核查补充](../adr/0005-release-authorization-and-reconciliation.md#2026-11-09-草稿权限与字段清除核查) |
| M0-G21 | Tag POST 文档 200，处理器 / 实测 201 | 精确版本接受 201 并保留声明 gap，不扩为任意 2xx |
| M0-G22 | 已有 Tag 与 target 不同仍发布 200，Tag 指向原提交 | 发布前查精确 Tag / SHA，不符拒绝；发布后再查，不能宣称竞态已消除 |
| M0-G23 | 无效 target 发布 500 | 新建 Tag 前按完整 SHA 读回提交。实测提交缺失返回 404 时前检零发布写入，原草稿保留、Tag 缺失。已发送的请求遇到 500 时保留原错误，按实际草稿和 Tag 回读判断副作用。 [前检正向](../records/2026-11-17-m0-release-target-preflight.md) · [前检拒绝](../records/2026-11-24-m0-runner-platform-and-g23.md#g23-目标提交缺失) |
| M0-G24 | 公开个人包关联私有仓库后其他用户仍可 pull | 直接拉取按包所有者、可见性及组织权限判定，link 仅保存关联。同组织内逐仓库隔离缺口保留。见 [包权限核查](../records/2026-11-09-m0-package-access-mechanisms.md#g24--所有者仓库关联与包权限) |
| M0-G25 | Registry 请求 pull，但 write:package PAT 仍可上传 | 固定版签发保留原 scope，目标权限在数据请求判定。单镜像和操作级收窄缺口保留。见 [ADR 0006 核查补充](../adr/0006-oci-authorization-and-digest-retention.md#2026-11-09-包可见性与-registry-scope-核查) |
| M0-G26 | 覆盖最后一个 Tag 后原 Manifest Digest 404 | 固定版包保留规则只约束清理流程。按原 Digest 复核，缺失时阻断。强制保留缺口和取舍见 [ADR 0006 核查补充](../adr/0006-oci-authorization-and-digest-retention.md#2026-11-09-公开机制核查补充) |
| M0-G27 | 删除 PAT 后原 PAT 交换 401，原 JWT 仍可读取、开启上传并换发可用后继 | 校验不回查签发 PAT，后继声明的到期时间晚于原 JWT。单凭据远端失效缺口保留。 [G27 换发实测](../records/2026-11-09-m0-registry-bearer-reissue.md) |

正文 `content_version` 冲突 409、只读 / 越权 / 撤权拒绝、删除与响应丢失回查均为原生切片证据。已核对部分 REST 字段、分页 Link 与附件字节。正确拒绝不另计差异，成功路径也不抵消已知失败。

产品侧已有 [M1 会话与绑定](../records/2026-12-07-m1-stage-review.md)、[Issue 写入回执](domain-model.md#issue-写入回执)和[编辑草稿与失败回查](../records/2026-12-11-m2-issue-edit.md)证据。[M2-02 同版验收](../records/2026-12-21-m2-issue-continuity.md)已验证 Gitea 28.2.0 个人私库的普通协作者路径。撤权再恢复后，按负责人筛选仍返回已无负责人的行，工作台校验关联并以 422 拒绝展示。[组织私库补验](../records/2026-12-30-m2-issue-unit.md)只覆盖保留代码读取时的 Issue 单元撤权与恢复。[继承标签实测](../records/2026-12-30-m2-inherited-labels.md)确认仓库名称筛选不覆盖组织标签。工作台只按仓库目录筛选并保护目录外已选项。组织标签写入、其他权限组合、普通角色错误体与指定客户端的完整双端对照仍须另验。

M0 的[阶段复评](../records/2026-12-30-stage-review.md)已核对授权、保留和未知结果处理边界。后续按[接续事项](../planning/m0-validation.md#接续事项)和实际声明范围补证。

<a id="closeout-disposition"></a>

## 2026-11-10 差异分组与收口归属

所有者确认沿原 ADR 和任务编号收口。原始 gap、失败与已通过证据保留；具体执行顺序见[M0 四批计划](../planning/m0-validation.md#closeout-batches)。

| 差异组 | M0 处置与适用边界 | 后续产品归属 |
| --- | --- | --- |
| G01—G05 | 沿用已接受的授权组合、受控配置和在线账号复核。输入不变且无新失败时不重跑历史切片 | M1 已验会话、资源授权、刷新协调及[现有路径失权](../records/2026-12-30-m1-permission-validation.md)。新缓存和作业按 IAM-02 另验 |
| G06 | 保留原生 UI 撤销引导与公开自动撤销缺口。若在途授权码或并发刷新影响承诺，再定向补证，不封装私有接口 | M1 已验证[本地停用与拒绝迟到结果](../records/2026-12-07-m1-gitea-resource-read.md)。自动远端撤销仅在明确列为硬要求后另作底座决定 |
| G07—G18、G21—G23 | 保留输入前检、结果回读、部分完成和未知结果合同 | M2 核对 Issue 界面、回执与恢复，M4 核对 Release 持久请求、对账与恢复 |
| G19 / G20 | 已取证[私有组织 / 单元权限](../records/2026-11-17-m0-release-org-role-transitions.md)与[混合 PATCH 部分生效](../records/2026-11-17-m0-release-edit-fields.md)。对象存储直链按启用配置补验，保留原生手动清空说明入口 | M4-01 / REL-01 核对草稿各入口统一授权。M4-02 / REL-02 核对含不支持清空意图的请求整次拒绝、零上游写入，以及部分生效后的回查 |
| G24 / G25 | 已[验证](../records/2026-11-17-m0-oci-retention-validation.md)同一 Bearer 跨两个允许组织可读写、访问发布组织拒绝，以及独立只读 PAT。保留原生 scope 差异 | M3 按实际所有者 / 对象权限执行，关联不改变可见性或权限 |
| G26 | [隔离短测](../records/2026-11-17-m0-oci-retention-validation.md)已覆盖实际清理和原 Digest 恢复 | M3-02 / ART-01 验证误删防护、缺失阻断和原字节恢复，M4 核对清单全部引用，M5-02 / DEP-02 验证跨环境 [30 天受控保留](../adr/0006-oci-authorization-and-digest-retention.md#first-release-oci-decisions) |
| G27 | 原 PAT 交换被拒，已复制 Bearer 仍可能访问及换发。[首版决定](../adr/0006-oci-authorization-and-digest-retention.md#first-release-oci-decisions)未承诺远端失效时限 | M3-02 / ART-01 联动 IAM-02 验证[产品停用](identity-access.md#权限模型)后拒绝新操作与待执行作业、清除缓存并对账在途请求。迟到结果不得重新激活授权 |

工作流按[Runner 分步条件](../planning/m0-s01-baseline.md#runner-resumption)执行。GitHub 普通角色缺证时按[声明条件](#role-comparison)处理。M0 必需路径仍须真实证据，排除首批承诺须明确确认。M3 验收首批兼容范围，更广平台另验。选中路径的权限负例不能后置。静默忽略关键字段时，必须验证可强制执行的首版限制或明确排除相应能力，UI 提醒不关闭缺口。

## 缺口处理顺序与边界

先验证底座原生能力，再提供明确配置、少量工作流 / API 适配，必要时向上游贡献；不为追求兼容直接重写底座执行器。全量 GitHub GraphQL、GitHub Apps 安装协议、官方 Runner 注册协议、市场全部 Action 和所有 gh 子命令不在首版承诺内。

若关键样例无法在既定底座和零核心补丁目标下满足，M0 提交带成本的差异决策，不能静默降级需求或直接开始维护大分叉。Forgejo 加入时重新执行本矩阵，不继承 Gitea 的通过结果。
