---
maintenance: living
status: done
statusNote: 开发用 arm64 组合与差异处置已冻结，产品兼容和发行支持分别验收。
---

# M0 底座可行性子专题计划

M0 用独立 Gitea 与 Runner 的实际行为验证公开接口、身份授权和最小交付链路，界定首批 GitHub 兼容范围。四个子专题共同支撑[唯一阶段出口](acceptance.md#m0-exit)。

**[M0 开发范围通过](../records/2026-12-30-stage-review.md)。** 已冻结两套 arm64 组合、首批样例及差异处置。GitHub 普通角色对照仅约束[对应兼容声明](acceptance.md#github-role-evidence)。后续工作按[当前安排](../status/current.md#下一步)推进，托管 x64 的失败定位与复测仍在发布准备期。

## 层级、状态与完成口径

S01—S04 的牵头和协同归属见[专题索引](topics.md)。实施批次沿用既有任务与验收 ID。

[任务表](tasks.md)维护逐项状态，本页维护范围、依赖与复测条件，[验收矩阵](acceptance.md)规定上位标准。实测记录注明子专题、任务、验收子集和未覆盖面。分项结果不能代替阶段或产品验收。

## 执行顺序与首批范围

1. M0-S01 先核查来源、选定候选和隔离方案。确认资源影响并取得具体授权后再建立环境。
2. M0-S02 用该候选验证普通用户读写、跨用户拒绝和撤权失效。M0-S03 的受保护操作依赖对应授权证据。
3. M0-S03 验证 Issue、Actions、OCI 和 Release。M0-S04 可提前固定样例，差异决策须依据实际结果。
4. M0-02 / M0-03 只依赖 M0-01 的候选与隔离准备。最终冻结在四项证据合并、关键边界完成评审后进行。候选变化时复验受影响的契约。

缺少 IdP、隔离环境或授权时只记录静态核查和待验证清单。首批权限链路见[本机实测](../records/2026-11-01-m0-local-validation.md)。

<a id="closeout-batches"></a>

## 2026-11-10 剩余收口批次

[原四批计划](../records/2026-11-10-m0-closeout-planning.md)沿用原任务、验收和产品范围。下表列出各批证据及适用边界，分环境输入见[首批组合](m0-s01-baseline.md#首批组合与支持边界)。

| 批次 / 既有子专题 | 已有证据 | 适用边界 |
| --- | --- | --- |
| 关键取舍 / S01、S04 | [G26 / G27 首版决定](../adr/0006-oci-authorization-and-digest-retention.md#first-release-oci-decisions) | 受控保留、产品停用与原 PAT 交换拒绝。已复制的 Bearer 仍有风险 |
| 最小 Runner 链路 / S01、S03、S04 | 专用 arm64 VM 的[私有检出与工具链](../records/2026-11-24-m0-runner-arm64.md)、[触发与生命周期](../records/2026-11-24-m0-runner-lifecycle.md) | 先无 Registry 写凭据运行，区分失败、取消、失联和未知。平台结论不外推 |
| 定向补证与组合 / S02、S03、S04 | [权限、清理与恢复短测](../records/2026-11-17-m0-oci-retention-validation.md)和 [arm64 单镜像与 Release](../records/2026-11-24-m0-arm64-image-release.md) | 普通读者已独立核对 SHA → run / attempt → Digest → Release 附件。五组件交付及完整恢复另验 |
| 阶段评审 / S01—S04 | [11 月 30 日复核](../records/2026-11-30-m0-exit-review.md) · [调整前交接](../records/2026-12-30-m0-exit-m1-handoff.md) · [调整后复评](../records/2026-12-30-stage-review.md) | 12 月 30 日按新确认的声明条件复核第 4 项，合并四个子专题的证据后冻结第 1 项，六项通过 |

<a id="closeout-blockers"></a>

### 必要阻塞与范围边界

[六项出口](acceptance.md#m0-exit)在已验范围内成立。后续变更或对外声明按下表判断是否需要补证。

| 阻塞对象 | 必要条件 / 解除方式 |
| --- | --- |
| 第 4 项 · M0-04 | [原件及差异](../architecture/github-compatibility.md#m0-s04-四份原始样例的证据范围)已分列实测、适配、拒绝和待验证项。已选路径的权限负例仍须可复验。调整其他首批承诺须明确确认 |
| 第 1 项 · M0-01 | 已合并 S01—S04 的[两套 arm64 输入](m0-s01-baseline.md#首批组合与支持边界)、接口与许可来源、关键差异及适用范围。上游、角色、配置或执行环境变化时复验受影响的路径 |
| 发布准备期的原生 amd64 工作流对照 | 托管 x64 已观测受限内层 job，检出和 `setup-go` 成功，`setup-node` 失败。仓库外三项读取均为 `404`；独立读者的完整日志超限。按失败步骤补有界日志证据后再复测。镜像原件的 Docker daemon 权限另行评审。 [首批操作单](../../tests/contracts/gitea-upstream/compat/runner-runbook.md#原生-amd64-首条工作流) · [托管日志取证](../records/2026-12-07-m0-x64-log-readback-run.md) |
| 制品产品验收 | G24—G26 已有独立机制短测，G27 已有原 PAT 拒绝与 Bearer 换发证据。arm64 仅验证单镜像组合。产品的停用、保留、清单和跨环境恢复按 M3 至 M5 分验 |
| 对应兼容声明 | [普通角色对照](acceptance.md#github-role-evidence)缺证时保持相应行为待验证。不能用所有者凭据或 Gitea 实测推导 GitHub 角色等价，完整产品兼容验收归 M3 |
| 重新评审 | 已选路径存在未处置的权限旁路、来源关联不可信、失败恢复不成立，或依赖未决底座补丁 / 新基础设施时，重开受影响项并停止沿用对应通过结论 |

[差异分组](../architecture/github-compatibility.md#closeout-disposition)承接 G01—G27，沿既有 ADR 保留原始失败与通过证据，不按编号另建工程。新增取证须说明会改变哪个首版决定，固定输入、资源 / 时间上限与结束结论。每个阻塞先安排一次有界取证；失败后定位，再选择定向修正、改选或等待，不自动追加同类矩阵、候选或通用基础设施。相关输入未变且无新失败时，不重复已经通过的切片。

### 后置与投入边界

- M1：产品会话、绑定、Token 存储、缓存 / 后台授权停止和事件基础；M2：Issue 界面、持久请求与部分完成处理；M3：完整构建 / 制品能力、首批兼容入口与 Webhook；M4：五组件清单、发布持久化与崩溃恢复；M5：生产 CD；M6：完整安装、升级、备份恢复及发行。
- 兼容扩展后置：缓存、LFS、submodule、通用 artifacts、复用工作流和工作负载 OIDC；更广平台 / IdP、对象存储及自定义权限组合按启用范围另验，不恢复为默认矩阵。
- 首版已承诺的关键权限、保留 / 撤销保证与未知结果处理不能直接后置。若改变首版支持范围，明确记录原因与获批决定，再修改对应合同。
- 原 6—10 人日是未校准的阶段估算，不是剩余工期或继续扩张预算；具体批次按选定输入另定有限投入。等待条件未变时保持等待，不靠更多准备工程填充。

## M0-S01：底座组合与隔离验证准备

- 牵头：TOP-BASE；协同：TOP-OPS、TOP-GOV。
- 对应：M0-01；BASE-01 的版本、来源与环境部分。
- 设计依据：[总体架构](../architecture/overview.md)、[上游与许可](../governance/upstream-and-licensing.md)、[部署策略](../deployment/strategy.md)。
- [开发组合与隔离方案](m0-s01-baseline.md)、[初始来源记录](../records/2026-11-01-m0-s01-review.md)和[本机真实证据](../records/2026-11-01-m0-local-validation.md)共同支撑开发范围。发行环境另按 OPS-01、UPG-01、LIC-01 验收。

**场景与输入。** 复现首版主路径的最小组合。核对官方发行、版本化文档、OpenAPI、镜像来源、运行条件和许可。区分静态候选、分平台实测和正式支持版本。

**方案与范围。**

| 工作 | 应记录内容 |
| --- | --- |
| 底座与 Runner | 精确发行版 / 源码提交、镜像坐标与 Digest、平台架构、配套运行时；Runner 单独核实版本与来源 |
| 验证工具链 | Go、Node、包管理器、PostgreSQL、Docker / Compose 的精确版本和用途，按实际需要准备 |
| 接口与来源 | 对应版本 OpenAPI 来源、获取日期与校验摘要，官方文档及许可证入口；候选与已验证分别标记 |
| 隔离环境 | 宿主平台、独立目录 / 网络 / 端口、存储与预估资源、合成账号 / 数据、IdP 选择、启动和停止 / 清理方案 |

产品工程和 PR 工具链按[开发原则](../development/principles.md)单独维护。验证宿主与发行目标分别记录，macOS / arm64 上成功不能外推 Linux x86_64 安装通过。

**成功与失败边界。** 候选的版本、来源和平台可复现，实际获取的镜像与 API 描述可核对；不能只固定可移动标签。镜像不可用、平台不符、公开接口缺失或许可待核时保留失败，不自动换版本、关闭验证或转用底座私有接口。身份验证环境先启动所需底座 / IdP，Runner 在需要执行工作流时再启动。

**交付与证据。** 形成候选组合表、隔离执行说明和来源记录。实际启动后记录命令、目录、PID / 容器、端口、数据归属、资源影响与清理结果。本次冻结已纳入 M0-S02—S04 的实际结果。

## M0-S02：身份与私有权限可行性

- 牵头：TOP-IAM；协同：TOP-BASE。
- 对应：M0-02；IAM-01、IAM-02 的上游协议与授权证据。
- 依赖：M0-S01 已固定可复现候选，隔离实例 / IdP / 账号及具体操作已获授权。
- 设计依据：[身份与访问](../architecture/identity-access.md)。
- [授权配置](../../tests/contracts/gitea-upstream/gitea-auth-profile.json)固定四种 OAuth 用途。登录与资源读写按 [ADR 0003](../adr/0003-gitea-authorization-profiles.md)的白名单验证，独立的 `release_write` 见 [ADR 0005](../adr/0005-release-authorization-and-reconciliation.md)。[原始 scope 差异](../records/2026-11-01-m0-auth-profile-validation.md)单独保留。

**场景与输入。** 用户通过标准 IdP 认证，再以自己的 Gitea OAuth 授权访问私有资源。使用至少两个普通用户、隔离组织 / 私有仓库及撤权前后状态；管理员仅用于配置，不作为访问能力的唯一证据。Radish 可作为候选 IdP，但不能成为自部署硬依赖。

**最小方案与验收步骤。**

| 范围 | 操作与预期 |
| --- | --- |
| OIDC 能力 | 验证 Discovery、issuer、JWKS、授权码与 PKCE S256，以及 state / nonce / audience / 过期等适用校验；标明实际由谁执行校验，不把普通 OAuth 用户信息等同标准 OIDC |
| Gitea OAuth | 记录申请与实际授予 scope、Token 生命周期及撤销能力；验证 read / write 的真实权限，不假定 `openid email profile` 只提供身份权限 |
| 绑定前提 | 核实 issuer + sub、底座实例 + 用户 ID 的稳定来源，以及双方确认所需公开接口；同邮箱不同身份不能自动合并 |
| 正向访问 | 普通用户读取自己的私有资源并完成一次受权写入，回读确认结果 |
| 越权与撤权 | 第二用户猜测同一资源标识、无权限写入、撤销授权 / 仓库权限后重试；记录拒绝、过期及无法核实的真实行为 |

协议客户端只验证上游行为，无法注入的负例标记未覆盖。浏览器 Cookie、CSRF、会话轮换、绑定交互、加密存储和后台作业失权按产品合同单独验收。已测范围见[M1 阶段复核](../records/2026-12-07-m1-stage-review.md)。

**失败停止线。** Token 超出预期权限、撤权仍可访问、只能靠管理员凭据写入、没有标准 OIDC 或公开绑定接口不足时，保存脱敏证据并记录差异。不得按邮箱自动绑定、用服务账号绕过或把 UI 隐藏当作拒绝；关键问题未解决不进入依赖它的工程实现。

**交付与证据。** 记录角色 / 资源矩阵、scope、版本、脱敏请求结果、撤权时点及未覆盖项。只确认上游可行部分，不关闭整个 IAM-01 / IAM-02 产品验收。

**生命周期复测。** 对照[三种原始受控组合的实测](../records/2026-11-04-m0-lifecycle-validation.md)与 [ADR 0003 补充](../adr/0003-gitea-authorization-profiles.md#2026-11-04-生命周期补充决定)复核以下行为。

1. 对照原配置与显式关闭表单 / 查询串资源鉴权的配置，核查 introspection 的目标 `token` 是否先被中间件处理；保留原始状态、正文类型和最终路径。区分客户端认证错误、Token 失效、账号被拒绝和网络无法核实；不以 HTTP 200、active metadata、空 scope 或无上限重试兜底。禁用账号仍可刷新保留为上游差异，以在线账号复核拒绝使用。
2. 验证 refresh token 自身到期和并发轮换 / 重放；真实时间等待单独预算，不修改系统时钟。记录哪些请求成功、后继凭据是否仍受只读 / 对象权限约束；写入超时或结果未知先停止依赖操作，不盲重放旧 Token。未跑完的长时用例保持待验证。
3. 通过原生用户设置页验证单用户撤销，确保共享应用、同应用另一用户、同用户其他应用和独立身份授权不受影响。撤销发生在 access token 正常到期前。账号禁用 / 恢复、显式重新同意及旧凭据仍失效分别记录。后续补证与产品侧验收见 [M0-S04](#单用户-grant-撤销补证条件)。

每批使用新归属和合成数据，记录配置回读 / 哈希、实际加载源码、预期 / 实际、未覆盖与 cleanup；原始 `discovery`、旧配置 `lifecycle-baseline` 和受控结果分开。提取共享探针后须在最终源码上回归已有组合；文件存在或本地通过不能替代真实结果。Runner 沿[独立操作条件](m0-s01-baseline.md#runner-resumption)另行授权。

## M0-S03：Issue 与交付接口最小验证

- 牵头：TOP-BASE；协同：TOP-WORKBENCH、TOP-COMPAT、TOP-DELIVERY。
- 对应：M0-03；BASE-01。
- 依赖：M0-S01 的候选环境；受保护资源操作沿用 M0-S02 确认的用户授权，不以管理员捷径替代。
- 设计依据：[工作台与 Issue](../architecture/workbench-and-issues.md)、[GitHub 兼容](../architecture/github-compatibility.md)、[交付链路](../architecture/delivery-flow.md)。

**场景与最小样例。** 用隔离仓库证明公开接口足以支持首版用例，不建设工作台或部署生产环境。

| 能力 | 成功路径 | 必查失败 / 权限边界 |
| --- | --- | --- |
| Issue | 创建、列表 / 分页、详情、编辑、评论、关闭 / 重开；标签 / 负责人 / 里程碑的查询与合法分配 | 列表排除 PR；普通用户越权、非法关联对象、资源删除；超时结果先回查 |
| Actions | push / Tag / 手动触发，查询 run / job / attempt、取消 / 重跑及日志获取 | 无 Runner、执行失败 / 取消 / 失联分别记录；触发回执与实际 run 可关联，不取“最新 run”代替 |
| OCI | 构建 / 推送一个最小样例镜像，Registry 回读 Digest，以固定 Digest 拉取并关联源码 / run | 私有组织包由第二用户直接 pull 验证拒绝；包权限不从关联仓库权限推导 |
| Release | 草稿、说明、附件上传 / 下载校验、发布及回读，关联固定 Tag / SHA | 无权访问、重复请求、部分上传 / 超时后的查询能力；不盲重试写操作 |

单镜像样例用于验证来源关联与协议行为。M4 五组件清单、幂等恢复和 M5 生产晋级另验。故障注入限本任务隔离数据，操作结果未知先对账。

- [Issue 实测](../records/2026-11-04-m0-issue-validation.md)覆盖个人仓库普通用户、真实 PR 排除与响应丢失。非法输入、筛选与部分写入差异见 [ADR 0004](../adr/0004-issue-validation-and-reconciliation.md)，前检与回查不证明产品幂等。
- [Release 实测](../records/2026-11-04-m0-release-validation.md)按[公开契约](../architecture/delivery-flow.md#m0-release--oci-契约准备)采用独立写用途，前置核查见[静态记录](../records/2026-11-04-m0-gap-and-delivery-preparation.md)。原生草稿、引用和附件差异按 [ADR 0005](../adr/0005-release-authorization-and-reconciliation.md)保留。Release / Issue / profiles 回归分别保留 5 / 12 / 1 条差异，退出码均为 2。
- [OCI 实测](../records/2026-11-04-m0-oci-validation.md)覆盖组织权限、PAT 与 Registry Bearer、Blob / Manifest Digest、推拉、撤权、删除及九个超时或半包场景。[ADR 0006](../adr/0006-oci-authorization-and-digest-retention.md)保留四条差异。真实 run 关联见[组合批](#closeout-batches)。

**交付与证据。** 按能力记录版本、端点、权限、合成数据、请求 / 回读、失败与未知结果，以及需要工作台补足的部分。若关键接口缺失或无法安全实现，先提出范围 / 方案差异，不直接扩为底座补丁或重写执行器。

## M0-S04：首批兼容范围与缺口决策

- 牵头：TOP-COMPAT；协同：TOP-IAM、TOP-DELIVERY。
- 对应：M0-04；COMP-01 的样例冻结与差异基线，完整兼容验收在 M3。
- 依赖：M0-S02、M0-S03 的真实结果；样例清单可提前静态整理。
- 设计依据：[GitHub 兼容策略及原有矩阵](../architecture/github-compatibility.md)。

**输入与方案。** [固定样例](../../tests/contracts/gitea-upstream/compat/README.md)包括四份工作流原件、六个 Action 提交、REST 与指定客户端对照。对照范围包括检出、Go / Node 工具链、单镜像构建推送、仓库、Issue、Actions、Release 及附件。缓存与通用 artifacts 后置。原件、受控适配和产品入口分别取证。

[原生差异基线](../architecture/github-compatibility.md#m0-现有差异基线)保留 G01—G27 的原始结果。按[差异分组](../architecture/github-compatibility.md#closeout-disposition)复核 Actions、单用户撤销、草稿权限与空字段、包所有者及留存与撤销承诺。

固定 GitHub REST 对照版本、客户端版本、Action 仓库 / commit、运行平台、原始工作流及预期输出。版本支持状态执行时核对官方来源，不沿用静态参考作为当前结论。权限负例至少包含 permissions、environment、concurrency、fork PR 秘密访问；不能只测 YAML 是否接受。

**成功与失败边界。** 每项使用既有状态：待验证、直接兼容、需配置、需适配、不支持。只有取得对应行为证据才能离开待验证；只固定样例而未运行时仍为待验证。静默忽略关键安全字段判失败，受控模板的补偿不等于任意工作流兼容。

**交付与证据。** 在既有兼容专题维护首批范围，records 保存原样例、diff、预期 / 实际与限制；影响公开协议、权限、零核心补丁目标或明显成本的缺口形成 ADR / 所有者决定。证据不足不宣传兼容，变更首版范围须明确确认。

### 接续事项

**固定模板只覆盖手动派发的单一私有 Issue 列表。** 该路径定为首版「需适配」，完整产品入口仍待 M3 验收。 [首版边界](../architecture/github-compatibility.md#首版受控模板与环境审批边界)

1. 固定 arm64 组合、受保护的分支 / Tag 和发现目录、已审阅模板、Runner 与只读入口。已验证拒写、零新增和授权写者 201，独立读者确认 11 个准入负例均无新增 run / job。其他触发器与执行形态另验。 [准入实测](../records/2026-11-30-m0-arm64-template-admission.md) · [只读入口](../records/2026-11-24-m0-arm64-readgate.md)
2. 同组自动取消已实测。原件的 job 权限验收失败。出现可定位的上游修正或有效配置后，在对应固定版本复测只读拒绝、零新增及授权写入对照。 [原件权限实测](../records/2026-11-24-m0-arm64-actions-policy.md) · [候选版本核查](../records/2026-11-24-m0-arm64-readgate.md#候选版本)
3. 首版明确拒绝依赖原生环境审批的工作流。受控 arm64 仓库的 `environment` 单字段负例已实测，独立读者核对三项拒绝均为零新增 run / job。参考端审批另行验收批准前等待、拒绝后无执行和批准后 canary 可用。 [拒绝实测](../records/2026-11-30-m0-arm64-environment-denial.md) · [环境审批证据](../records/2026-11-24-m0-arm64-actions-policy.md#受保护环境) · [M0 出口](acceptance.md#m0-exit)

新仓库权限上限重启后保留，停用 Actions 后新手动派发返回 403，无新增 run。分批实测与清理回执见 [11 月 9 日](../records/2026-11-09-day-review.md)、[11 月 17 日](../records/2026-11-17-day-review.md)和 [11 月 24 日](../records/2026-11-24-day-review.md)记录。

| 主题 | 证据 / 决定 | 剩余验收条件 |
| --- | --- | --- |
| M0-G26 | 已确认 30 天受控保留。清理保留规则有公开配置，覆盖最后 Tag 后旧 Manifest 404 | 独立发布引用、实际清理、例外删除及原 Digest 恢复已[取证](../records/2026-11-17-m0-oci-retention-validation.md)，arm64 组合已取证，产品窗口待验 |
| M0-G27 | 原 PAT 删除后交换返回 401，已复制 Bearer 仍可使用和换发。 [换发实测](../records/2026-11-09-m0-registry-bearer-reissue.md) | 验收产品侧停用。真实到期和连续换发未验，首版不承诺远端失效时限 |
| M0-G06 | 原生单用户撤销及[重启持久性](../records/2026-11-17-m0-oauth-restart-validation.md)已有实测，固定版公开自动撤销缺口保留。已区分产品侧停用、原生 UI 与自动化支持边界 | 按 [单用户 grant 撤销补证条件](#单用户-grant-撤销补证条件)分层验收。若首版必须自动远端撤销，先确认公开方案，再进行隔离取证 |
| M0-G19 / G20 | 有 Release 单元写权限的用户持只读凭据按 Tag 可读草稿，降权或撤权后被拒。REST PATCH 空正文保留原值，原生页面可清空 | [草稿权限与字段清除](#release-草稿权限与字段清除补证条件)按产品入口复验。对象存储直链按启用配置另验 |
| M0-G24 / G25 | 已定位包所有者权限、仓库 link 和 Registry 签发规则。逐仓库隔离、请求 scope 收窄缺口保留 | 已[验证](../records/2026-11-17-m0-oci-retention-validation.md)跨组织数据权限与独立读 PAT；后续产品按对象和用途控制 |
| COMP-01 首批样例 | 已固定 GitHub REST `2026-03-10`、gh `v2.96.0`、四份原始工作流及六个 Action 提交。仓库 / Issue / Release 已取得 GitHub 所有者及匿名参考、所有者只读 PAT 及删除后拒绝，以及 Gitea 同源普通角色对照。 [GitHub 参考](../records/2026-11-09-m0-github-rest-reference.md) · [只读 PAT](../records/2026-11-09-m0-github-owner-pat.md) · [Gitea 对照](../records/2026-11-09-m0-gitea-rest-comparison.md) | 声明相应 GitHub 角色兼容前补正向读写、越权及撤权。指定客户端与双端行为按[首批样例](../../tests/contracts/gitea-upstream/compat/README.md)及 [REST 取证手册](../../tests/contracts/gitea-upstream/compat/rest-runbook.md)复验 |

### 下批建议

本节按实际触发条件列出后续取证。产品侧顺序见[当前安排](../status/current.md#下一步)。

1. **声明涉及 GitHub 普通角色行为时补证。** [此前预检](../records/2026-11-17-m0-rest-evidence-review.md)仅见所有者。按[双端 REST 操作单](../../tests/contracts/gitea-upstream/compat/rest-runbook.md#普通角色取证的目标选择)做一次有界取证。
   - 确认独立身份、目标仓库 ID、允许的凭据用途、写入与清理范围。已有个人私库可验普通写者和移除，独立 Read / Write 角色优先用获准的组织私库。保持 Actions 关闭。
   - 沿用固定源码夹具与 REST `2026-03-10`，核实实际角色、仓库和提交读取。用新批次标记与新 Tag 验证 Issue 创建、评论和关闭，核对 Release 草稿、附件字节与已发布对照。分开记录凭据范围和对象权限，普通读者越权负例选创建 Release 等确实需要写权限的操作。
   - 移除权限后用原凭据确认 `GET /user` 仍识别同一用户，再复查读写拒绝。由独立有权身份确认对象仍存在、被拒操作无副作用。凭据失效、角色不明或结果未知时停止判定，保留原始状态并按授权清理。
   - 对照[Gitea 同源记录](../records/2026-11-09-m0-gitea-rest-comparison.md)，交付逐操作的身份、权限、状态码、读回与差异。无法补证时保留相应行为待验证，不作兼容声明。
2. **发布准备期先在本地验证有界日志读取。** 以普通读者读取最后一次内层 job 的输出格式为目标，准备按流取证。分别限定总读取量、保留的错误段和请求时间，只归档脱敏的 `setup-node` 错误及必要上下文。触及预算时标记截断，保留已取得的 run / attempt / job 终态。用合成响应验证超限、断流及在读取预算内取得失败片段。 [日志取证补丁](../../tests/contracts/gitea-upstream/compat/runner-runbook.md#托管-x64-日志取证草稿)
3. **发布准备期在获准的单次运行中定位根因。** 沿用固定 amd64 镜像、原样工具链 YAML、Action 提交及独立角色。先保留失败证据，再按实际原因修正并安排后续复测。通过条件仍是原样例成功、Go / Node / npm 版本与源码标记一致，以及原有权限拒绝成立。 [最新托管证据](../records/2026-12-07-m0-x64-log-readback-run.md)

### 单用户 grant 撤销补证条件

已有[正常原生撤销与隔离对照](../records/2026-11-04-m0-lifecycle-validation.md#新负例与资源结果)和[重启持久性](../records/2026-11-17-m0-oauth-restart-validation.md)证据。针对版本 / 配置变化、未覆盖场景或新公开端点，另用固定镜像、任务 CA、合成普通用户、共享应用和私有仓库开展隔离补证。

1. **M0 原生设置页。** 复核登录用户与目标应用，以原生 UI 确认 Revoke 并回读授权列表。撤销前证明目标 access / refresh 可用，以无 cookie 的独立请求在 access 正常到期前验证资源读写拒绝、refresh 拒绝、正确客户端 introspection 为 inactive。回读共享应用、同应用另一用户、同用户其他应用及独立身份发行方的对照。定向补证检查撤销前签发且尚未兑换的授权码、与撤销并发的 refresh，以及任何竞态返回的凭据在撤销后无法访问或继续刷新。显式重新同意后，重新验证新授权可用、旧凭据仍失效。网络中断或目标不明时先核实原生页面与凭据状态，保留未知结果。
2. **M1 产品侧停用与 IAM-02 验收。** 只停用目标资源授权，确认停用在重复操作和重启后仍生效。现有缓存、新操作、刷新与等待执行的作业均不得继续使用该授权。模拟在途刷新、迟到回调和外部写入响应丢失，验证旧授权不会重新激活，已发出的外部操作可追溯并按已知结果或未知状态处理。独立登录、其他用户与其他授权继续正常工作。界面区分本地停用完成、上游未确认及已取得的凭据状态证据。
3. **公开自动化方案的准入。** 先有固定版本的官方公开端点及其客户端认证、归属和权限文档。用同应用两名用户、同用户不同应用、错误客户端及重复撤销对照验证实际影响，回读目标的 access / refresh、同应用其他 grant 和应用登记。若是 RFC 7009，另外验证其撤销粒度能否覆盖目标 grant，不能仅从成功响应推导全部关联凭据失效。拒绝跨用户 / 跨客户端目标；网络超时先对账，未知结果保留，未取得公开方案及真实行为证据时维持 G06。

[资源授权](../records/2026-12-07-m1-gitea-resource-read.md)和[解绑实测](../records/2026-12-07-m1-gitea-unbind.md)已覆盖工作台本地停用。PostgreSQL 回归验证迟到回调与刷新不能改写新绑定的授权。[真实私库撤权与排队后失权](../records/2026-12-30-m1-permission-validation.md)已覆盖现有读取和对账路径。真实上游撤销时尚未兑换的授权码和在途刷新仍缺运行证据。 [撤销时序复核](../records/2026-11-17-m0-oauth-revocation-timing-review.md)

### Release 草稿权限与字段清除补证条件

沿用 [11 月 4 日 Release 原始证据](../records/2026-11-04-m0-release-validation.md#保留的五项差异)。新增用例使用固定镜像、任务 CA、合成普通用户和私有仓库。先固定 Release ID、Tag / SHA、草稿状态、附件身份和摘要，再选择独立凭据和对照对象。

- G19 的[同源 REST](../records/2026-11-09-m0-gitea-rest-comparison.md)、[个人仓库](../records/2026-11-09-m0-release-draft-role-transitions.md)和[组织 team](../records/2026-11-17-m0-release-org-role-transitions.md)已区分凭据用途与用户角色。普通写者降权或撤权后，原凭据按 Tag 读取草稿及两路下载均为 404。已发布对照按当前权限读取。
- G20 已核对[省略、混合更新与 null](../records/2026-11-17-m0-release-edit-fields.md)。[原生编辑](../records/2026-11-09-m0-release-native-edit.md)可手动清空草稿说明，空标题返回 400 且同次说明未写入。公开自动清除仍有缺口。
- G22 已在固定版 Gitea 隔离验证正常发布和两种超时回查。探针按原 Release ID、Tag 名与完整 SHA 核对，超时后仅发 GET，保留 `observed` / `unknown`。原生 G21—G23 差异、产品实现及实际交付组合各沿既有验收。 [G22 隔离实测](../records/2026-11-17-m0-release-publication-readback.md#固定版-gitea-隔离实测)
- G23 已在固定版 Gitea 验证两条新建 Tag 前检路径。提交返回同一完整 SHA 时仅发送一次 PATCH。目标提交返回 404 时仅有三次 GET，普通所有者独立回读原草稿保留、原 Tag 缺失。其他读取失败由本地模拟覆盖，原生发布 500 差异保留。 [G23 正向](../records/2026-11-17-m0-release-target-preflight.md#固定版-gitea-隔离复测) · [G23 拒绝](../records/2026-11-24-m0-runner-platform-and-g23.md#g23-目标提交缺失)

1. **G19 原生权限。** 同一所有者分别使用 `resource_read` 和 `release_write`，以无 cookie 请求比较列表、按 ID 与按 Tag 详情、REST 附件列表 / 单项元数据、UUID 与 Tag / 文件名下载。重点验证只读用途按 Tag 是否返回草稿及哪些字段。用普通写者、降权后的读者、已撤权用户、外部用户和匿名请求对照，记录拒绝或跳转的原始状态。已发布对照应保持各角色应有的读取能力。下载成功核对实收字节及摘要，路径错配和失权请求检查是否返回任何字节。涉及组织单元或对象存储直链时按启用配置另行验证。
2. **G20 原生字段语义。** 在独立草稿或已发布夹具上比较省略、显式空、非空及适用的 `null` 输入，逐字段记录请求与回读，混合更新同时核实其他字段是否已修改。验证手动清空说明时，由普通写者进入原生编辑页，草稿选择保存草稿。按原 ID 回读 `body == ""`，核对标题、状态、附件身份和 Tag / SHA 保持预期；另验证空标题的拒绝及原值保留。若发现新公开方案，使用同一套回读条件，按原 Release ID 验收真实清空。
3. **产品验收。** M4-01 / REL-01 对草稿各入口统一要求 `release_write`、当前单元写权限与对象归属检查。失权或无法核实时，下游下载调用及响应均不得交付草稿字节。M4-02 / REL-02 验证混合编辑包含不受支持的清空意图时，在提交前整次拒绝，上游写入次数为零。正常更新逐字段回读，结果未知先对账，保留部分生效的实际副作用。

### OCI 补证条件

以新隔离批次、固定组件与镜像 Digest、同源 TLS、合成账号及私有组织验证。启动前确认方案、环境、资源归属、时长、公开操作入口和清理责任。用独立夹具区分权限、同名覆盖、直接删除、清理和撤销。记录请求预期、实际响应及对象回读，导出中只保留脱敏标识和时间。以下为后续验收条件。

1. **G24 · 所有者与关联。** 在公开个人名下及私有组织内准备合成镜像，对照关联前、关联后与解除关联后的同一 Digest 直拉，单独回读所有者可见性、关联记录、成员和 team 角色。用普通写者、只有代码权限的成员、仅仓库协作者、非成员和匿名请求验证差异。需要承诺组织之间或同组织内逐仓库隔离时，另设两个命名空间或两个仓库验证直连，拒绝场景核对未返回 Manifest 或 Blob 字节。对 `limited`、受限账号、严格登录等超出原批条件的能力按启用配置补测。
2. **G25 · 签发与数据权限。** 用同一普通写者的独立 `read:package` 和 `write:package` PAT 对照 pull 与 pull,push 请求，记录脱敏 JWT scope、相同目标的读、开启上传和清理结果。再用同一个 JWT 访问另一允许命名空间和另一拒绝命名空间，区分实际对象权限与请求中的镜像名。scope 或 service 变体只在原生隔离用例中直接发送。受控客户端应在发送凭据前拒绝非固定 origin、service 或目标，读用途始终使用独立读 PAT。
3. **G26 · 保留与恢复。** 按 [OCI 操作单](../../tests/contracts/gitea-upstream/compat/oci-retention-runbook.md)验收独立发布引用、真实清理、普通写者无发布包破坏权限，以及管理员例外删除后按原字节恢复。涉及 Index 时，完整验收扩及子 Manifest 及其 Blob。M3-02 / ART-01 验证防误删、缺失阻断和原字节恢复。M4 校验清单全部引用。M5-02 / DEP-02 验证当前引用持续保留，上一可回退版本从成功切换的 UTC 时点起保留 30 天。连续切换不能缩短已有窗口，多环境取最晚期限，例外删除须可追溯。
4. **G27 · 本地停用与原 PAT 交换拒绝。** 已有原 PAT 删除后交换 401、已复制 Bearer 与后继仍可读取和开启上传的证据。M3-02 / ART-01 联动 IAM-02，验证停用后拒绝新操作和排队作业、清除缓存、迟到回调不能恢复授权。在途写入先对账。固定版本或授权机制变化时重验受影响路径。 [G27 换发实测](../records/2026-11-09-m0-registry-bearer-reissue.md)

保留原始差异和回执。未知写入只读对账，发现未覆盖路径继续保留缺口。以上取证按既有 BASE-01 / ART-01 与 M0-04 的差异证据入档。

有界远端失效候选及其签发、到期与访问入口验证条件保存在[撤销方案核查](../records/2026-11-09-m0-registry-revocation-options.md#选型前的最小验收)。

## 阶段出口与交接

[本次复评](../records/2026-12-30-stage-review.md)采用已冻结的[开发组合](m0-s01-baseline.md#首批组合与支持边界)，Gitea 权限、撤权、保留和恢复要求不变。原生 amd64 对照及其发行支持结论列入发布准备期。

评审后同步任务表、当前状态、相关设计、架构与进度图及实测记录。对已推进的 M1 / M2 能力逐项说明可沿用证据与待复验合同，不从产品进度倒推 M0 晋级。结束默认停止并清理本任务资源，需保留时明确目录、端口、数据、秘密保管与停止责任。

证据字段沿用[验证专题](../development/validation.md)，不新建第二套结果格式。治理收尾仍按[专题索引](topics.md)和原 G0 任务推进，不由本计划隐式授权测试 PR、Ruleset 写入、提交、推送、发布或部署。
