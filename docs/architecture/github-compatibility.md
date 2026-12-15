# GitHub 兼容策略

状态：目标与验收设计，尚无已通过 GitHub 等价验收的兼容项；已有 Gitea 原生身份 / Issue / Release / OCI 切片证据及下列 M0 差异基线。以减少用户修改工作流和调用脚本为目标；每个承诺必须对应精确版本与行为证据。

## 三个独立层面

1. 工作流语法及 Action：文件发现、事件、表达式、context、job / step、Runner 与 Action 运行时。
2. API 与 Webhook：路径、字段、分页、状态码、认证、签名、事件语义及客户端使用。
3. 权限与部署语义：Token scope、fork PR、环境保护、并发、取消、审批与身份令牌。

某个 Action 跑通不证明 GitHub API 兼容；YAML 被解析不证明权限与环境字段生效；OIDC 用户登录也不等于 Actions 的工作负载 OIDC。

## 记录方式

每条记录包含：GitHub 文档 / REST API version、Gitea 和 Runner 精确版本、Action 仓库及 commit、运行平台、原始样例、改动 diff、预期 / 实际、证据、限制与负责人。状态限定为：待验证、直接兼容、需配置、需适配、不支持。只有原始行为验证通过才能标“直接兼容”；仅替换 endpoint / Token 的情况标“需配置”。

M0 固定首批样例，M3 完成首版验收。2026-11-09 核对官方仍支持 `2026-03-10` 与 `2022-11-28`。首批样例使用 `2026-03-10` 和 GitHub CLI `v2.96.0`，旧版保留独立 profile。四份原始工作流固定六个 Action 提交，执行输入与通过条件随样例保存。仓库、Issue 和 Release 已取得 GitHub 所有者与无凭据参考、所有者只读 PAT 的写入拒绝和删除后拒绝，以及 Gitea 同源普通角色对照。Gitea 已在 arm64 专用 VM 执行原样工具链工作流，分支和 Tag 各触发一个真实 run。轻量 Tag 的 run 省略 `head_branch`，需按 Git ref、工作流 `path`、SHA 与日志核对。取消后重跑沿用同一 run，按 attempt 和 job ID 可分别读取原取消日志与新成功日志。顶层 `repository_id` 实测为 0，嵌套仓库 ID、全名及作用域路径可核对真实归属。GitHub 普通角色、原生 amd64 工作流对照及产品兼容验收仍待验证。 [arm64 首条私有工作流](../records/2026-11-24-m0-runner-arm64.md) · [arm64 生命周期实测](../records/2026-11-24-m0-runner-lifecycle.md) · [首批对照样例](../../tests/contracts/m0/compat/README.md) · [GitHub 参考](../records/2026-11-09-m0-github-rest-reference.md) · [只读 PAT](../records/2026-11-09-m0-github-owner-pat.md) · [Gitea 对照](../records/2026-11-09-m0-gitea-rest-comparison.md) · [GitHub REST 版本](https://docs.github.com/en/rest/about-the-rest-api/api-versions#supported-api-versions)

## 首批工作流测试矩阵

### M0-S04 四份原始样例的证据范围

| 原件 | Gitea 28.2.0 / Runner 5.2.4 · Linux arm64 | COMP-01 尚缺的证据 |
| --- | --- | --- |
| `m0-toolchain.yml` | 原件通过私有 checkout、Go / Node / npm 版本断言和 marker 核对。Runner 标签绑定固定 arm64 job 镜像。 [运行记录](../records/2026-11-24-m0-runner-arm64.md) | 托管原生 amd64 中，Gitea 内层检出和 `setup-go` 成功，`setup-node` 失败，版本断言跳过。需补齐错误日志与原件成功结果，GitHub 参考端的原件运行亦待验证。 [托管 x64 日志取证](../records/2026-12-07-m0-x64-log-readback-run.md) |
| `m0-image.yml` | 已验证 Git 检出、rootless BuildKit、按 Digest 晋级和独立读者下载。arm64 夹具用 Git / buildctl 替换原件的 Action 步骤。 [夹具与原件的差别](../records/2026-11-24-m0-arm64-image-release.md) | 原件使用 `docker-container`，先明确独立 Docker daemon 接入边界，再在原生目标取证 checkout、login、setup-buildx 和 build-push，双端核对 Digest 与源码。 [组合核对](../records/2026-11-30-m0-first-support-combination.md#收口顺序) |
| `m0-policy.yml` | job 权限验收失败。已核实仓库权限上限的继承与持久性，[关闭仓库 Actions 可拒绝手动派发](../records/2026-11-24-m0-actions-settings.md)。另一个固定模板通过[只读列表入口](../records/2026-11-24-m0-arm64-readgate.md)取得拒绝和零新增证据，作为需适配候选。候选原生不支持环境审批。同组第二次派发自动取消活动 job 并成功结束。 [逐项结果](../records/2026-11-24-m0-arm64-actions-policy.md) | 原生 amd64、GitHub 普通身份和具备所选审批规则的参考环境 |
| `m0-fork.yml` | 待验证。同仓 PR 与受控 fork PR 需要成对核对事件、审批设置及合成 canary 的可见性。 | 两端的私有仓库、获准的独立贡献者及配对 PR 记录 |

### 首版受控模板与环境审批边界

2026-11-30，所有者确认首版采纳单一私有 Issue 列表的固定模板，分类为「需适配」。已测范围为 Gitea 28.2.0、Runner 5.2.4 的 arm64 手动派发，采用已审阅的模板、受保护的引用和发现目录、固定仓库级 Runner 及只读资源入口。普通写者的 11 项负例均为零新增 run / job。最终支持组合仍按 M0 出口冻结。 [准入实测](../records/2026-11-30-m0-arm64-template-admission.md) · [出口复核](../records/2026-11-30-m0-exit-review.md)

对依赖原生 `jobs.<job_id>.environment` 审批的工作流，首版在受理执行前返回明确的不支持错误并拒绝派发。受控仓库已实测单字段变体的模板更新和分支创建拒绝、原生派发 404 及零新增 run / job。产品入口的拒绝原因与零上游派发归 M3 `COMP-02` 验收。RadishForge 的手动生产部署按 M5 重新授权、固定来源、环境锁和独立 Runner 验收，生产凭据仅由受控部署执行使用。 [拒绝实测](../records/2026-11-30-m0-arm64-environment-denial.md) · [CD 信任边界](delivery-flow.md#cd-信任边界)

### 按能力验收

| 能力 | 样例 / 必查结果 | 验收状态 |
| --- | --- | --- |
| 文件发现 | `.github/workflows` 与 `.gitea/workflows` 的发现 / 优先级；避免双触发 | 待验证 |
| 触发器 | push、tag、PR、schedule、workflow_dispatch 及输入类型、分支 / 路径过滤 | 待验证 |
| 基本执行 | needs、if、matrix、env、outputs、服务容器、失败传播与取消 | 待验证 |
| 表达式 / context | github / gitea context 的实际字段、SHA、ref、actor、event payload | 待验证 |
| Checkout | actions/checkout 精确版；私有仓库、submodule、LFS、fetch-depth | 待验证 |
| 工具链 | setup-go、setup-node 精确版；Node 运行时、缓存与出网 | 固定 Gitea arm64 私有工作流已通过。托管原生 amd64 当前在 `setup-node` 失败，出网与安装失败原因待取证。 |
| 镜像构建 | docker/login-action、setup-buildx-action、build-push-action；精确 Digest 输出 | 待验证 |
| 缓存 / 附件 | cache、upload-artifact、download-artifact 各版本协议、下载权限和保留期 | 待验证 |
| 复用 | composite Action、reusable workflow、输入 / 秘密传递 | 待验证 |
| 发布 | release 创建 / 更新 / 附件；常用 gh / Octokit 调用按指定命令验收 | 待验证 |
| 权限语义 | permissions、environment、concurrency、fork PR 秘密与 Token 权限 | 环境审批原生不支持。job 权限需处置，同组取消已有 arm64 实测。fork 及双端验收待验证。 |
| 工作负载 OIDC | id-token 请求、issuer / audience / subject 与目标云信任 | 待验证，首版不默认承诺 |

Action 的主版本标签仅用于发现，验收及发行锁定具体提交；分别记录 JavaScript、Docker、composite 的运行时条件。官方对照页可能随主线变化，不把旧文档中的“忽略字段”列表或新文档中的支持声明直接套到所有版本。

发现静默忽略的权限 / 环境 / 并发字段时视为失败。可在工作台受控模板中拒绝执行，或以自有部署授权 / 锁补足并标记“需适配”；不能声称已覆盖用户直接推送的任意 YAML。若底座不能强制关键边界，首版限制工作流与 Runner 信任范围，而不是仅靠 UI 提醒。

## API 与 Webhook

Gitea 原生 API 是独立契约，不能直接把 `/api/v1` 重命名为 GitHub API。工作台继续使用自有 API；常用自动化脚本则通过独立兼容入口适配已经验收的子集，建议独立 origin 的 `/repos/...` 路径，精确地址在 M0 冻结。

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
| M0-G05 | 禁用账号仍可 refresh / active | 在线账号复核拒绝后停止使用；恢复账号不自动恢复已终止的本地授权，M1 尚须实现 |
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

已有正文 `content_version` 冲突 409、只读 / 越权 / 撤权拒绝、删除和响应丢失回查是相应原生切片证据。它们与上述 gap 一同保留，不把正确拒绝再计为差异，也不把正确主路径抵消失败。部分 REST 字段、分页 Link 与实际附件字节已对照。组织继承标签、自定义单元权限、产品会话 / 草稿 / 请求持久化，以及普通角色错误体与指定客户端的完整双端对照仍待验收。上方兼容矩阵保留待验证状态。

Release / OCI 已取得相应原生切片证据。首批 Action 提交与 API 对照版本已固定为样例输入，其余运行时支持与等价行为按入选样例取证。M0-G06 的产品停用与原生撤销边界、M0-G19 / G20 的首版范围、G24—G27 的选定能力边界、关键权限、保留及未知结果处理按 M0 出口逐项评审。G06 保留已确认的原生自助撤销边界。外部取证等待期间可推进独立 M1 切片，正式阶段晋级仍按出口评审。 [M0-S04 接续事项](../planning/m0-validation.md#接续事项) · [阶段出口](../planning/acceptance.md#m0-exit)

<a id="closeout-disposition"></a>

## 2026-11-10 差异分组与收口归属

所有者确认沿原 ADR 和任务编号收口。原始 gap、失败与已通过证据保留；具体执行顺序见[M0 四批计划](../planning/m0-validation.md#closeout-batches)。

| 差异组 | M0 剩余与处理边界 | 后续产品归属 |
| --- | --- | --- |
| G01—G05 | 沿用已接受的授权组合、受控配置和在线账号复核；输入不变且无新失败时不重跑历史切片 | M1 实现会话、缓存、刷新协调和后台授权，并验收真实产品行为 |
| G06 | 沿用产品侧停用与原生 UI 撤销引导；公开自动撤销缺口保留。剩余授权码 / 并发刷新若直接影响所承诺撤销安全，作一次定向补证，不封装私有接口 | M1 交付本地停用与迟到结果不复活；自动远端撤销仅在明确列为硬要求后另作底座决定 |
| G07—G18、G21—G23 | 固定输入前检、结果回读、部分完成和未知结果合同，沿既有证据判断公开接口可行性 | M2 / M4 实现持久请求、界面、对账与恢复，不在 M0 预建产品适配层 |
| G19 / G20 | G19 的[私有组织 / 单元权限](../records/2026-11-17-m0-release-org-role-transitions.md)已取证，对象存储直链按启用配置补验。G20 已[实测](../records/2026-11-17-m0-release-edit-fields.md)混合 PATCH 部分生效，产品须在转发前拒绝无法自动清空的整次编辑，保留原生手动入口 | 产品统一草稿权限与零上游写入的拒绝行为仍须实际验收 |
| G24 / G25 | 已[验证](../records/2026-11-17-m0-oci-retention-validation.md)同一 Bearer 跨两个允许组织可读写、访问发布组织拒绝，以及独立只读 PAT；保留原生 scope 差异 | M3 按实际所有者 / 对象权限执行，关联不授予隐私或权限 |
| G26 / G27 | 已确认 30 天受控保留、产品侧停用和原 PAT 交换拒绝；包权限、真实清理与原 Digest 恢复已[取证](../records/2026-11-17-m0-oci-retention-validation.md) | G26 的环境保留窗口与 G27 产品停用在产品阶段验收，已有原 PAT 拒绝和旧 Bearer 换发证据继续适用 |

G27 已有后继换发证据。首版按[已确认的撤销边界](../adr/0006-oci-authorization-and-digest-retention.md#first-release-oci-decisions)推进，接受已复制 Bearer 继续访问及换发的风险。

四份已固定工作流作为首批输入，实际执行按[Runner 分步条件](../planning/m0-s01-baseline.md#runner-resumption)推进。基础运行可先于 OCI 取舍及 GitHub 普通角色补证；这不把原样例标为兼容通过。GitHub 普通角色或参考环境能力不可得时，相关承诺保持待验证；M0 必需路径仍须真实证据，排除首批承诺须明确确认。完整首批兼容产品验收在 M3，不把上表广义能力矩阵全量展开为 M0 前置。

缓存、LFS、submodule、通用 artifacts、复用工作流、工作负载 OIDC 和更广平台后置。选中路径的权限负例不能后置；静默忽略关键字段时，必须验证可强制执行的首版限制或明确排除相应能力，UI 提醒不关闭缺口。

## 缺口处理顺序与边界

先验证底座原生能力，再提供明确配置、少量工作流 / API 适配，必要时向上游贡献；不为追求兼容直接重写底座执行器。全量 GitHub GraphQL、GitHub Apps 安装协议、官方 Runner 注册协议、市场全部 Action 和所有 gh 子命令不在首版承诺内。

若关键样例无法在既定底座和零核心补丁目标下满足，M0 提交带成本的差异决策，不能静默降级需求或直接开始维护大分叉。Forgejo 加入时重新执行本矩阵，不继承 Gitea 的通过结果。
