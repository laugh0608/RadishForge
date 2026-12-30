---
maintenance: living
---

# 工作台与 Issue

工作台已接入运行状态、OIDC 登录、显式 Gitea 账号绑定与解绑、资源只读授权、个人项目的代码浏览、[组件只读 PR 摘要](#pr-summary)，以及组件仓库的 Issue 读取、筛选、带可选分类的创建、标题正文编辑、评论、关闭与重开、标签和负责人增删、里程碑分配与清空。Web-first，PC、窄屏和键盘均纳入验收。 [M0 Issue 上游契约](../records/2026-11-04-m0-issue-validation.md)

## 运行状态

React 工作台通过由 OpenAPI 生成的 TypeScript 客户端同时读取 `/api/v1/health` 和 `/api/v1/ready`。页面显示检查中、正常、数据库未就绪和响应无法确认。用户可手动重新检查，焦点留在按钮，检查完成后由状态区域播报结果。公网生产安装按 M6 验收。 [本地运行入口](../../README.md#本地运行-react-工作台) · [状态页面](../../apps/web/src/StatusPage.tsx)

登录控件通过生成客户端读取 `/api/v1/auth/session`，在登录启用时显示同源提交的登录或退出按钮。登录交给登记的发行方，退出只终止当前工作台会话。 [登录控件](../../apps/web/src/SessionControl.tsx) · [会话合同](identity-access.md#oidc-配置与会话合同)

Gitea 绑定入口只在工作台已登录且服务已启用时出现。原生授权后，回到工作台核对登录名和稳定 ID，选择确认或重新授权。成功后显示已绑定账号及仓库访问另行授权的提示。 [绑定控件](../../apps/web/src/GiteaBinding.tsx) · [浏览器实测](../records/2026-11-30-m1-gitea-binding.md)

解绑前显示影响范围，键盘焦点先进入取消按钮。确认后回到账号区，工作台会话与原项目关联保留，重新绑定后须单独授权才能恢复私有仓库读取。 [解绑实测](../records/2026-12-07-m1-gitea-unbind.md)

资源只读区域在已确认绑定且服务启用时显示。用户可开启独立授权，输入所有者和仓库名称读取该仓库，并在工作台停用。授权回调返回后焦点移至授权标题。当前仓库权限由 Gitea 实时判定。加载、权限拒绝和权限无法确认分别显示，停用时说明上游撤销状态。 [资源只读控件](../../apps/web/src/GiteaResource.tsx) · [浏览器实测](../records/2026-12-07-m1-gitea-resource-read.md)

## 导航与页面

以下为首版目标导航。已接入范围见本页各实现章节，构建、发布与部署仍在规划中。

```text
总览
项目
  概览 / 代码 / Issue / PR / 构建 / 镜像与制品 / 版本发布 / 环境与部署 / 设置
平台管理
个人账号与底座授权
```

项目概览围绕“提交 → 构建 → 制品 → Release → 部署”显示可追溯关联。Issue / PR 链接保留仓库上下文，不把数字编号当全局 ID。复杂 PR 评审、冲突处理和实时日志提供原生入口，并保持当前项目与底座来源可辨认。

### 个人项目与代码只读

已绑定账号的用户可以创建自己的项目，为项目添加多个组件，并按 Gitea 仓库的所有者和名称发起关联。项目和组件名称分别在所属身份及项目内唯一。RadishForge 只保存本地名称、Gitea 实例和验证后的仓库稳定 ID。新关联需要当前用户在线读权限；稍后重名的仓库需要显式建立自己的关联。 [领域模型](domain-model.md) · [项目迁移](../../migrations/0005_projects.sql)

代码页面按关联的实例与稳定 ID 解析当前仓库名，访问目录、文本文件、分支、Tag 和提交。分支、Tag 和提交可按其返回的 commit SHA 打开文件。文件预览只显示受限的 UTF-8 纯文本，二进制及特殊条目可见但不作普通文本处理。原生 PR 链接由已配置的 Gitea origin 和当前仓库名构造。 [自有 API](../../api/openapi.json)

工作台每次打开均验证项目归属和当前 Gitea 权限。Gitea 无法按组件关联的仓库稳定 ID 返回对象时，页面统一提示失联或无权访问。权限、授权版本或仓库名称在读取期间变化时丢弃结果。浏览器刷新、切换路径或重新检查时重新请求，保存项目关联不保存仓库权限或代码。 [REPO-01](../planning/acceptance.md)

[代码页](../../apps/web/src/RepositoryBrowser.tsx)只在当前读取成功时显示路径、修订、仓库信息与原生链接。收到 401、403、404 或 409 时，清除旧路径和修订，保留视图类型并回到第一页。404 也可能表示组件已不可用。页面等待用户重新检查，文件视图从默认分支根目录重新读取。普通断网或 503 时隐藏旧内容，保留原位置供显式重试。[读取状态](../../apps/web/src/repositoryReadState.ts)按本次请求核对回调，即使连续读取相同位置，旧结果也不能覆盖新状态。[合成响应回归](../records/2026-12-30-m1-access-review.md#仓库浏览回归) · [普通协作者撤权与恢复](../records/2026-12-30-m1-permission-validation.md#工作台用户)

<a id="pr-summary"></a>

### 首版 PR 摘要

选中组件后，在代码和 Issue 旁选择 [PR](../../apps/web/src/RepositoryPulls.tsx)。工作台显示当前仓库全名、页码、仓库内编号、纯文本标题和状态。选择标题在新窗口打开对应的 Gitea PR，沿用 Gitea 自身登录。Diff、评审、合并与冲突处理留在原生页面。代码页原有的仓库级 PR 入口保留。

[列表接口](../../api/paths/projects.json)为 `GET /api/v1/projects/{project_id}/components/{component_id}/pulls`。唯一可选查询参数 `page` 为 1 至 10000 的十进制正整数，默认 1。服务端核对项目归属和组件关联，只用当前用户的 `resource_read`。按稳定仓库 ID 解析当前位置，向 Gitea 查询 `state=all`，每页 20 条。满页且未到页码上限时以同一页长预读下一页确定 `has_more`。相邻页重叠时整次返回 409，分页没有跨请求快照。

[读取实现](../../internal/identity/repository_pulls.go)逐条核对目标分支所属仓库的 `base.repo_id`、`base.repo.id`、`base.repo.full_name`、正整数编号及非空标题。编号以字符串返回。`state=open` 且 `merged=false` 为打开，`closed` 按合并标志分为已关闭和已合并。缺少标志、状态矛盾、同页重复或目标不符时拒绝整页。链接由登记的 HTTPS origin、当前仓库全名和编号构造，忽略上游提供的跳转地址。自有库不保存 PR 数据。

返回前复核仓库 ID、全名和 PR 开关，再向列表端点请求第一页的一条记录核对 PR 单元权限，最后复核本地授权版本。[实测](../records/2026-12-30-m1-pull-summary.md#在途撤权与修复)显示，团队失去 PR 权限时仓库元数据可完全不变。仓库不可读、PR 禁用及单元拒绝统一返回 403。只有核权通过的空数组才显示空态。

[页面状态](../../apps/web/src/pullReadState.ts)按请求区分重试。加载、失败或切换组件时隐藏旧摘要与链接，忽略迟到结果。401、403、404、409 后显式重查从第一页开始，断网或 503 可在原页重试。翻页后焦点移至标题，重查保留按钮焦点。权限以最后一次核对为准，静止页面没有实时撤权通知。

## 组件 Issue 只读入口

从个人项目选择组件，再打开 Issue。默认显示打开的 Issue，可切换至已关闭列表并翻页，每页最多 20 条。详情按当前仓库内的 Issue 编号读取，返回列表时恢复筛选和页码。正文按纯文本展示。加载、空列表、授权失效与网络错误分开显示，重新读取时先清除旧结果。 [自有 API](../../api/openapi.json) · [Issue 只读实测](../records/2026-12-11-m2-issue-read.md)

Go API 按当前工作台身份核对项目归属，使用组件的稳定仓库 ID 和用户已有的 `resource_read` 授权访问 Gitea 公开 API。列表明确请求 `type=issues`，详情拒绝 PR 编号。上游返回的 Issue 必须属于该稳定仓库 ID，回传前再复核仓库名称、Issue 单元和本地授权版本。列表、详情、分类与筛选目录按当前身份另读无筛选的第一页，使用 `type=issues&state=all&page=1&limit=1`。若已读到 Issue，复核却返回空数组，也不交付旧结果。评论复读原 Issue 并比对稳定 ID。Issue 内容按请求读取，Gitea 保存权威数据。 [只读实现](../../internal/identity/repository_issues.go)

## Issue 列表筛选

在组件 Issue 列表输入关键词，可同时选一个标签、一名负责人、一个里程碑。点击“应用筛选”或在关键词框按 Enter 从第一页查询。切换打开或已关闭保留分类条件并返回第一页，翻页、重新读取和详情返回沿用已应用的条件。尚未应用的输入单独保留。“清空筛选”只清除关键词和分类，保留开关状态。创建结果不明时，“查看全部打开的 Issue 核对”回到无分类约束的打开列表。 [筛选控件](../../apps/web/src/RepositoryIssueFilters.tsx) · [列表](../../apps/web/src/RepositoryIssues.tsx)

- `GET …/components/{component_id}/issue-filters` 用当前用户的 `resource_read` 读取本仓库标签、可分配用户及开放和已关闭的里程碑。读取目录和解析分类 ID 前先核对 Issue 权限，目录返回前再次核对。复用详情的目录校验与分页。标签名含逗号、首尾空白、控制字符或存在重名歧义时，保留名称并标为 `unavailable`，避免 Gitea 将一项解析成多项。组织仓库的筛选只覆盖仓库目录。已选的继承标签不提供筛选入口，直接传其 ID 返回 422。同名仓库标签按仓库目录的名称查询，返回行须匹配仓库标签的 ID、名称和来源。
- `GET …/components/{component_id}/issues` 在 `state` 和 `page` 之外接受单值 `q`、`label_id`、`assignee_id`、`milestone_id`。关键词至多 128 个 Unicode 码点，不接受空白值或控制字符，匹配语义沿用 Gitea 搜索。分类参数为规范正整数字符串。服务端按当前目录将稳定 ID 映射为标签名称、登录名或里程碑 ID，分别传给 `labels`、`assigned_by` 和 `milestones`。每次查询均指定 `type=issues`。 [OpenAPI](../../api/paths/issues.json) · [实现](../../internal/identity/issue_filters.go)
- 页码为 1 至 10000，每页最多 20 条。未达页码上限且当前页满时，以同一条件预读下一页。到达上限后不再预读，不能据此断言已遍历全部结果。校验返回行的仓库、状态、PR 标记和所选分类，复核候选仍有效。无匹配返回空列表。候选失效、分类不符或预读与当前页重叠时，确认仍有权限才返回 422，提示重新读取或调整条件。跨次请求没有一致性快照，工作台无法证明上游从未漏项。失权时清除旧结果和候选名称，异常时不自动去掉约束。 [筛选实测](../records/2026-12-15-m2-issue-filters.md)

## 创建 Issue 与核对结果

普通用户先在 Gitea 账号区同意独立 Issue 写授权，再从项目组件的 Issue 视图提交标题和正文。服务端校验项目归属、当前账号和稳定仓库 ID，Gitea 执行仓库和 Issue 单元的实际权限判断。未选择预设时只提交标题和正文。已有 Issue 可在详情中单项增删仓库标签和负责人，分配、更换或清空里程碑。Gitea 返回 201 后，服务按返回编号回读详情，核对仓库、作者、标题与正文，再显示创建成功。 [Issue 写授权](identity-access.md#issue-写授权) · [创建实测](../records/2026-12-11-m2-issue-create.md)

工作台在发送 POST 前用 PostgreSQL 记下请求 UUID、目标仓库、操作人、正文及标题摘要和处理状态。相同请求 UUID 只能认领一次，同仓库对当前工作台身份最多有一条处理中或待确认的请求。已收到可靠的 Gitea 编号时持久记录该编号，查询结果时仅按这个编号回读；响应丢失且没有编号时保留“结果待确认”，用户可刷新列表核对。该状态下仍保留当前草稿，确认已人工核对后才开放新请求。自有请求记录保存操作事实，Issue 正文和状态由 Gitea 管理。 [自有 API](../../api/openapi.json) · [失败回查决定](../adr/0004-issue-validation-and-reconciliation.md)

## 创建时预设分类

在组件 Issue 列表的创建区展开“预设分类”。标签、负责人各可选至多 50 项，里程碑可选一项。预设与筛选条件分开保存。目录暂不可用时仍可只提交标题和正文。已选项失效时保留输入，移除失效项或重新读取后才可提交。 [创建表单](../../apps/web/src/RepositoryIssueCreation.tsx) · [分类控件](../../apps/web/src/IssueCreationPresets.tsx)

- 创建接口接受可选的 `label_ids`、`assignee_ids` 与 `milestone_id`。ID 为规范正十进制 int64 字符串。已传数组必须非空且无重复 ID，三类预设均不接受 null。服务使用当前操作者的独立写授权重新核对仓库目录与角色，按整数 ID 发送标签和里程碑，按稳定 ID 解析负责人当前登录名。名称含逗号的标签可以按 ID 创建预设。 [契约](../../api/paths/issues.json) · [授权边界](identity-access.md#issue-写授权)
- 同组互斥标签只能选一个。按 Gitea 返回的 `exclusive=true` 和最后一个 `/` 前的完整非空前缀分组，后缀也须非空。相同前缀下的普通项可共存。多选在核对角色后再次读取标签目录，比较已选 ID 对应的名称、来源和互斥组。工作台以本次请求中的目录为准，不凭页面名称推断互斥关系。[创建与单项添加的差异](../records/2026-12-30-m2-exclusive-presets.md)
- 无法确认个人仓库写入角色、候选已失效或前检不可用时，返回 `rejected` 回执及 `preset_error`，不向 Gitea 提交。互斥冲突或两次核对间已选标签变化时原因是 `candidate`。表单保留草稿，用户修正或主动清空预设后以新请求提交。服务不会自行删选项或改成纯文本创建。
- 一次创建只发一次上游 POST。回读确认仓库、编号、作者、标题与正文后，`created` 表示 Issue 已创建。只对请求中指定的分类比较完整 ID 集合或里程碑 ID，`presets` 分别返回 `applied`、`different` 或 `unconfirmed`。多选标签 ID 全部吻合时还须核对回读分组，发现互斥冲突或分组信息不完整则仅标签为 `unconfirmed`。明确的空值表示没有关联，字段缺失或格式异常表示无法确认。已确认创建时清空已提交的表单，分类差异在已有 Issue 详情中处理。回执反映核对当时的观测，查看最新状态需重新读取详情。
- 未确认时保留当前页面的输入并禁止新建。按原 UUID 查询，有可靠编号时只读回查，缺少编号时人工核对。等待核对时不因另一标签页的新请求改查最近一条。 [回执模型](domain-model.md#issue-写入回执) · [服务端预设](../../internal/identity/issue_presets.go) · [预设实测](../records/2026-12-15-m2-issue-presets.md)

标题和正文共用原生表单，提交按钮通过 `form` 属性关联。预设选择框在表单外，按 Enter 选择分类时不会触发创建。标题 Enter 可以提交，正文 Enter 只换行。待核对期间禁用提交，已知编号只在已有 Issue 上补分类。[键鼠复核](../records/2026-12-21-m2-issue-keyboard.md)

## 编辑 Issue 标题与正文

从 Issue 详情打开编辑，使用已有的独立 Issue 写授权，Gitea 决定当前用户的实际编辑权限。工作台提交已读修订和修改字段。服务按仓库与 Issue 对同一时间的工作台编辑取锁，比较当前 Issue 的身份、标题、正文及正文版本，再发送 PATCH。只改标题时仅发送标题，修改正文时同时发送已核对的 `content_version`，空字符串可清空正文。Gitea 的正文版本保护适用于正文，外部渠道对标题的并发修改仍可能发生在前检与写入之间。 [自有 API](../../api/openapi.json) · [Gitea 编辑接口](https://docs.gitea.com/api/operations/issue-edit-issue/)

版本不符时返回 409。PATCH 后回读同一 Issue，分别报告已核对保存、已观察到请求值、部分生效、拒绝和结果待确认。状态未确认时保留草稿，提供只读回查。用户采用当前版本继续编辑时，保留草稿中改过的字段，并合入当前版本中用户未改的字段。再次写入由用户确认保存触发。 [编辑实测](../records/2026-12-11-m2-issue-edit.md) · [失败回查决定](../adr/0004-issue-validation-and-reconciliation.md)

## Issue 评论与提交回查

Issue 详情通过资源只读授权读取 Gitea 的评论端点，显示作者、时间和正文原文。此端点按 Issue 返回整组评论，超过现有上游响应上限时工作台提示无法读取，并保留 Gitea 原生 Issue 入口。发表评论沿用独立 Issue 写授权，Gitea 校验当前用户与 Issue 的实际权限。评论正文按文本渲染，Markdown 原文随写入保存在 Gitea。 [Gitea 评论列表](https://docs.gitea.com/api/operations/issue-get-comments/) · [评论实测](../records/2026-12-11-m2-issue-comments.md)

评论提交携带请求 UUID 和已读的稳定 Issue ID。写前登记回执，同一工作台用户在同一 Issue 同时只有一条处理中或待确认请求。拿到 Gitea 评论 ID 后，回查该评论的目标 Issue、作者和正文摘要。响应丢失且缺少编号时保留待确认状态与当前页面草稿，由用户刷新讨论核对。重新提交同一 UUID 只读取原回执。确认已人工核对后，用户可以发起新的评论请求。 [评论 API](../../api/openapi.json) · [失败回查决定](../adr/0004-issue-validation-and-reconciliation.md)

## 关闭与重开 Issue

详情返回字符串形式的稳定 `issue_id`。有独立写授权的用户可以选择关闭或重新打开，确认后发送 `PUT /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/state`。请求携带 `issue_id`、已读的 `expected_state` 和明确的 `target_state`，只接受 `open → closed` 或 `closed → open`。页面在处理期间阻止重复提交，返回列表时重新读取原筛选和页码。 [路径契约](../../api/paths/issues.json) · [操作组件](../../apps/web/src/RepositoryIssueActions.tsx)

服务端使用当前用户的 `issue_write` 凭据和自有项目归属，按稳定仓库 ID 定位。与标题正文编辑共用事务锁。先读 Gitea 详情，排除 PR 并核实仓库、编号和稳定 Issue ID。已在目标状态时跳过写入，否则只发送 `state`，不携带标题、正文或 `content_version`。发送后再次读取同一对象并复核权限。工作台锁无法约束 Gitea 原生操作，前后状态也无法证明中间未发生其他修改。 [服务端实现](../../internal/identity/issue_state.go) · [状态实测](../records/2026-12-15-m2-issue-state.md)

| 结果 | 含义与后续 |
| --- | --- |
| `saved` / `unchanged` | 已收到写入成功响应且回读一致，或前检时已达到目标，后者没有再次写入。 |
| `observed` | 当前值与目标一致，缺少能将变化归于本次请求的成功响应。 |
| `conflict` | 工作台同时修改、目标身份变化或回读与预期冲突。重新核对后由用户决定。 |
| `rejected` | 上游拒绝。即使此时他人已改到目标状态，仍保留拒绝原因。 |
| `unconfirmed` | 无法确认写入结果。保留待确认提示，使用只读详情回查。超时后读到原状态也不自动重发。 |

## 仓库标签

详情显示已选标签和仓库目录。用户选择一个标签后，再明确点击添加或移除。只读用户可以浏览目录。筛选、详情和创建预设按纯文本名称与稳定 ID 展示仓库标签。目录外的已选项（含组织继承标签）仅供查看，不按名称匹配或推断来源。长名称可以换行。写入期间防止重复提交，冲突或结果不明时焦点移到“重新核对标签”，回查只发 GET。 [操作组件](../../apps/web/src/RepositoryIssueSelection.tsx) · [标签实测](../records/2026-12-15-m2-issue-labels.md)

- `GET /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/labels` 使用当前用户的 `resource_read`。按稳定仓库 ID 定位并排除 PR。目录按 50 条一页读取，遇空页结束，最多 20 个数据页。重复 ID、目录异常、超限或权限核对失败不返回部分目录。Issue 明确返回空数组或 null 表示无已选标签，缺失字段视为无法核实。组织仓库还要核对目录条目的 URL 是否指向本实例、当前仓库与同一标签 ID，只比对字符串，不访问返回的 URL。
- `PUT …/issues/{number}/labels/{label_id}` 使用独立的 `issue_write`。请求携带字符串 `issue_id`、标签快照的 `revision` 和目标布尔值 `selected`。修订覆盖仓库、Issue、标签 ID、名称、目录归属、互斥分组与选中状态，独立于正文版本。与内容编辑和状态操作共用事务锁。已达到目标返回 `unchanged`，否则旧修订或无效关联返回 409。添加向 Gitea POST 单个整数 ID，移除只 DELETE 指定 ID。
- Gitea 28.2.0 的互斥标签按最后一个 `/` 前的非空名称分组，后缀也须非空。若添加会替换同组已选互斥项，包括目录外项，工作台返回 409 `label_unavailable`，不发 POST。不同组或非互斥项仍可单独操作。组织仓库增删前再核对目标标签和 Issue 已选集合，发现更名、同名重建或并发变化即停止。[真实替换与复验](../records/2026-12-30-m2-inherited-labels.md)
- 写后重新读取同一 Issue 和目录，复核权限与整个目标集合。响应和回读均符合预期才返回 `saved`。上游拒绝保留 `rejected`，成功响应与回读不一致返回 `conflict`。超时后读到目标集合仅为 `observed`，无法确认时返回 202 `unconfirmed`。原生并发修改仍可能发生，工作台不自动重发或覆盖整组标签。 [服务端](../../internal/identity/issue_labels.go) · [OpenAPI](../../api/paths/issues.json)

## 负责人分配与移除

详情分别列出当前负责人和仓库可分配用户。读取使用 `resource_read`，写入使用独立的 `issue_write` 和操作者的实际仓库权限。已分配但不在当前候选目录中的用户只展示。标签和负责人共用[选择控件](../../apps/web/src/RepositoryIssueSelection.tsx)，各自保存选择、处理中状态和回查结果。 [负责人实测](../records/2026-12-15-m2-issue-assignees.md)

- `GET …/issues/{number}/assignees` 按稳定仓库 ID 定位，排除 PR。将同一 Issue 的已分配集合与仓库目录按稳定用户 ID 核对，返回 ID 字符串、登录名、是否可选和是否已分配。目录中登录名与 ID 映射不唯一、字段缺失或无权读取时不返回未核实的集合。修订覆盖仓库、Issue、用户 ID、登录名、候选资格和分配状态，独立于正文和标签。
- `PUT …/issues/{number}/assignees/{user_id}` 接收 `issue_id`、`revision` 和布尔值 `assigned`。锁内重新核对候选资格，目标已满足时跳过写入。需要变更但修订已过期时返回冲突。服务端从核实过的目录取登录名，向 Gitea 的 Issue assignees 接口 POST 或 DELETE 单元素数组，保留其他人的分配。
- 写后读回同一 Issue 和目录，比较完整目标集合。成功、拒绝、冲突与结果待确认沿用[标签回读语义](#仓库标签)。用户改名或登录名复用仍可能发生在前检和上游处理之间。读回不一致时提示核对，不自动补写。 [服务端](../../internal/identity/issue_assignees.go) · [OpenAPI](../../api/paths/issues.json)

## 里程碑分配、更换与清空

详情显示当前里程碑和本仓库可选目录。开放条目在前，已关闭条目带状态标记，固定版 Gitea 允许协作者选择已关闭条目。选择另一项后点击“更换里程碑”。已有关联时可选择“清空里程碑”并提交，空白选项不触发清空。标签、负责人和里程碑各自维护选择和回查状态。 [选择控件](../../apps/web/src/RepositoryIssueSelection.tsx) · [里程碑实测](../records/2026-12-15-m2-issue-milestones.md)

- `GET …/issues/{number}/milestone` 使用 `resource_read`。按稳定仓库和 Issue ID 核对归属，排除 PR。查询 Gitea 的 `milestones?state=all`，与标签共用[有界分页](../../internal/identity/issue_catalog.go)。重复 ID、未知状态、当前关联与目录不一致或字段缺失均停止，不返回部分目录。仅明确的 null 表示未设置。上次关联的 ID 已从目录消失时显示可能删除的提示。
- `PUT …/issues/{number}/milestone` 要求独立 `issue_write`。传入 `issue_id`、`revision` 和必填的 `milestone_id`。目标是本仓库的正整数字符串或明确的 null。修订覆盖仓库、Issue、当前关联和按固定顺序排列的完整目录。锁内重新核对，已达到目标时不再写入，过期修订或无效目标返回冲突。
- 分页后再次读取 Issue，原关联变化则停止。向 Gitea 只 PATCH 整数 `milestone`，用 0 清空。写后核对权限、对象和完整目标修订，沿用[状态回读语义](#关闭与重开-issue)。原生操作仍可能在前检后发生。冲突或无法确认时先只读回查，禁止自动重发。 [服务端](../../internal/identity/issue_milestones.go) · [OpenAPI](../../api/paths/issues.json)

## Issue 首版契约

| 操作 | 输入与状态 | 验收重点 |
| --- | --- | --- |
| 列表 / 筛选 | 仓库、开关状态、关键词、标签、负责人、里程碑、分页 | 空态、翻页、无权限；不把 PR 混成普通 Issue |
| 创建 | 必填标题、可选正文、可选标签 / 负责人 / 里程碑 | 核对角色和候选，拒绝同组互斥多选，按 UUID 防重，分别确认创建与各类预设 |
| 编辑 | 已加载正文 `content_version`、标题与正文 | 过期版本冲突后回读；不将正文版本视为所有字段共享原子版本；无适用条件更新能力时明确覆盖风险 |
| 评论 | Markdown 正文 | 转义与 XSS 防护、失败保留草稿、重复提交处理 |
| 开关状态 | 稳定 Issue ID、已读状态、目标状态 | 失权、已被他人修改、失败回读 |
| 分配与分类 | 可用人员、标签和里程碑 ID | 按仓库目录核对目标，目录外标签只读，禁止通过互斥替换间接移除已选项 |

Issue 正文、评论、状态和分类的权威事实归 Gitea。工作台可保存短期表单草稿及缓存，不建立第二套 Issue 存储或独立编号体系。负责人和标签的管理动作与分配动作权限分开核对。

创建与评论共用[回执查询逻辑](../../apps/web/src/useIssueWriteReceipt.ts)。浏览器丢失响应时先按原 UUID 查询。只有该查询返回 404 时才提供显式的同号提交入口。已有回执为 `sending` 或 `unknown` 时不再提交，缺少可靠上游编号时由用户核对实际结果。人工结束等待只允许发起新请求，不能证明原写入失败。已确认创建但分类缺失时只调整已有 Issue。

## Gitea 28.2.0 上游验证边界

2026-11-04 的[M0-S03 切片](../records/2026-11-04-m0-issue-validation.md)已取得列表 / 筛选 / 分页排除 PR、编辑 / 关闭 / 重开、标签 / 负责人 / 里程碑增删和管理操作、真实用户权限、资源删除与响应丢失的证据；最终批次保留 12 条原始差异，不等于整个 ISSUE-01 或工作台可用。

- 显式请求 `type=issues`；负责人筛选使用 `assigned_by`。无效标签 / 里程碑约束可能返回更宽列表，不能去掉约束后默认展示成功。候选对象与筛选值来自目标仓库的有效目录，失效约束明确处理。
- 正文编辑传已回读的 `content_version`，旧版本 409 后回读当前状态并保留草稿。复合编辑可能在 500 前已修改标题，失败 / 冲突 / 超时都不能当作整体回滚；不能宣称完整 PATCH 原子性。
- 标签 / 里程碑 ID 严格为整数并核对归属；目录成员资格不代表当前用户有分配权限。普通读者可创建自己的 Issue，但管理字段可能被上游静默忽略，201 不等于全部请求字段已处理。写后逐项对照实际结果，不借管理员或服务账号补足权限。
- 超时后的唯一匹配、零匹配、多匹配和查询失败分别处理；本批合成标记不是生产幂等键。工作台的[创建和评论回执](domain-model.md#issue-写入回执)、编辑草稿及部分生效交互已有产品验证。后续缓存与后台作业仍需逐路径验证撤权。

受控前检、权限与结果的分界见[ADR 0004](../adr/0004-issue-validation-and-reconciliation.md)。原始差异见 [M0-S04](github-compatibility.md#closeout-disposition)。[组织私库单元撤权](../records/2026-12-30-m2-issue-unit.md)已验证普通团队成员的读取与在途评论回查。[继承标签](../records/2026-12-30-m2-inherited-labels.md)仅按已选集合只读展示。组织创建预设仍不开放。个人私库[互斥多选实测](../records/2026-12-30-m2-exclusive-presets.md)显示，创建可以保留两个同组互斥项，单项添加却可能替换已有项。两条路径都要写前核对。

## 通用交互

每页定义 loading、empty、ready、stale、forbidden、not-found、error。403 / 404 是否统一隐藏由接口策略决定；页面不能因缓存泄漏资源名。长仓库名、日志和表格可滚动，窄屏保留主要操作，危险动作有明确对象和结果。

[Issue 页面](../../apps/web/src/RepositoryIssues.tsx)按[查询与目标身份](../../apps/web/src/issueReadState.ts)接收读取和写后回读。评论、三类分类、编辑或状态核对的读取返回 403、404、409，或回读对象身份不符时，隐藏旧详情、评论、原生链接、分类和操作入口，焦点回到标题。重试期间及再次断网时继续隐藏，直到读取成功。会话失效 401 时清除该 Issue 视图并提示重新登录。查询开始时即记录当前请求。面板拒绝终止本次查询，随后返回的成功详情或携带目录的 422 都不能恢复该视图。

列表筛选返回 422 且已读到有效候选目录时，允许用户修正条件，旧列表和详情仍不显示。仅有网络错误时，之前已被拒绝的内容继续隐藏。会话一旦返回 401，后到的成功结果也不能恢复该视图。[读取状态回归](../../apps/web/tests/issueReadState.test.mjs)

写入被拒、旧版本冲突和按请求号查询回执的 404 各按对应契约处理。普通网络失败保留编辑和评论草稿，详情失效时隐藏同仓创建区，返回可读列表后仍按原 UUID 核对待确认的创建。保存中暂停详情重读，保存成功或取消后焦点回到编辑按钮。[失权、恢复及焦点实测](../records/2026-12-21-m2-issue-continuity.md)

页面应支持清晰的焦点、标签、键盘操作和屏幕阅读提示，错误须有颜色以外的提示。[个人私库键鼠复核](../records/2026-12-21-m2-issue-keyboard.md)覆盖焦点和键盘操作，尚未验证读屏器体验。当前 Issue 正文与评论按纯文本显示。后续渲染 Markdown 和日志时须使用审查过的渲染 / 清洗链，秘密掩码是辅助措施，原始日志访问仍受权限约束。

M6 安装目标要求前端公共配置从运行时加载，同一静态镜像用于不同安装；相对 API 地址优先，不把构建环境的客户域名编译进包。
