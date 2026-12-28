# 2026-11-30 M0 出口复核与首版 Actions 范围

以本地提交 `b921c99` 为基线，复核六项 M0 出口。普通用户在固定 arm64 组合上的单镜像交付主路径已有证据。所有者确认首版采纳单一私有 Issue 列表的固定模板作为「需适配」路径。依赖原生 `environment` 审批的工作流必须在派发前明确拒绝。RadishForge 手动生产部署的授权与凭据隔离继续按 M5 验收。M0 继续进行。 [M0 出口](../planning/acceptance.md#m0-exit) · [兼容专题](../architecture/github-compatibility.md#首版受控模板与环境审批边界) · [CD 信任边界](../architecture/delivery-flow.md#cd-信任边界)

## 出口逐项复核

| 出口条件 | 证据与剩余条件 |
| --- | --- |
| 1 · 固定支持组合 | OrbStack 的协议组合与 UTM 的 arm64 工作流组合有各自版本和镜像记录。Go `1.27.3`、Node `24.22.2`、npm `11.19.1` 在工作流夹具中已实测。补入的 Runner 配置逐字节复算与实测摘要一致。仍需冻结实际支持组合，并为首批纳入的原生 Linux amd64 工作流取得独享目标和真实结果。发行与恢复按原阶段验收。 [候选与来源](../planning/m0-s01-baseline.md) · [arm64 工具链](2026-11-24-m0-runner-arm64.md) |
| 2 · BASE-01 最小真实操作 | 固定上游的 Issue 最小操作、arm64 私有工作流、OCI 与 Release 已取得证据。复算归档中的源码 SHA、run / attempt、镜像 Digest 和 Release 来源附件字段，关联一致。独立读者已按 Digest 拉取并核对字节。取消、重跑、失联及写入结果未知有独立记录。该证据用于已测 arm64 切片。 [Issue](2026-11-04-m0-issue-validation.md) · [单镜像交付](2026-11-24-m0-arm64-image-release.md) · [Runner 生命周期](2026-11-24-m0-runner-lifecycle.md) · [Release 对账](2026-11-04-m0-release-validation.md) |
| 3 · 权限、保留与未知结果 | G26 / G27 首版取舍已确认，保留机制与原 PAT 失效有对应证据。普通写者的固定模板准入和只读入口已实测，原始 job 权限失败仍保留。待对依赖 `environment` 的工作流取证明确拒绝、零新增 run / job，并随批准的支持组合记录边界。 [OCI 决定](../adr/0006-oci-authorization-and-digest-retention.md#first-release-oci-decisions) · [准入实测](2026-11-30-m0-arm64-template-admission.md) |
| 4 · 兼容子集与参考端 | 已按四份原件区分执行结果，受控模板路径的首版范围已确认。GitHub 普通写者和撤权仍缺独立身份及获准目标，原生 amd64 仍缺执行位置。待补项目按相应承诺取证，涉及从首批排除的事项由所有者分别决定。 [四份样例](../architecture/github-compatibility.md#m0-s04-四份原始样例的证据范围) · [REST 角色复核](2026-11-17-m0-rest-evidence-review.md) |
| 5 · M1 交接 | 移交项已有正式入口，包括四种 OAuth 用途、在线账号复核、凭据停用与迟到结果处理、仓库稳定 ID 和上游失败语义。M0 阶段通过后按原 M1-01—M1-04 启动工程、身份与仓库基础。 [身份与访问](../architecture/identity-access.md) · [任务清单](../planning/tasks.md) |
| 6 · 文档及资源 | 本批沿用已入档的准入数据，未新建运行资源。上批 Runner、VM、虚盘、临时目录和回环端口已读回清理。评审结论同步到任务、current、兼容专题和架构图。 [上批清理](2026-11-30-m0-arm64-template-admission.md#清理) · [当前状态](../status/current.md) |

## 原生审批与明确拒绝

复核固定版 `28.2.0` 与截至本次核对的稳定版 `28.4.0`。两份 OpenAPI 都有 342 个路径，没有环境或部署配置路径。两版都提供 `/actions/runs/{run}/approve`，该接口处理已经等待批准的运行。仅从该接口和 `NeedApproval` 无法推导环境审批，固定源码中的准入判断面向 fork PR，官方对照明确 `jobs.<job_id>.environment` 会被忽略。`28.4.0` 的 OpenAPI SHA-256 为 `61988d442f767a5846ffacb9510eca549345c65cee92bcfe7da721a167f2862e`。此次仅核对该版本的公开契约与源码，真实行为证据仍来自已测 `28.2.0`。 [28.4.0 发行](https://github.com/go-gitea/gitea/releases/tag/v28.4.0) · [固定 OpenAPI](https://raw.githubusercontent.com/go-gitea/gitea/0b5dfdeeeaadf6350314246c5936b53cce38170c/templates/swagger/v1-openapi3.generated.json) · [审批触发条件](https://github.com/go-gitea/gitea/blob/0b5dfdeeeaadf6350314246c5936b53cce38170c/services/actions/notifier_helper.go#L527-L534) · [官方对照](https://docs.gitea.com/usage/actions/comparison/#jobsjob_idenvironment)

选中的固定模板以已审阅字节、受保护的引用和发现目录、固定仓库级 Runner 与只读入口为执行边界。先补一次 `environment` 单字段变体的有界负例。预期普通写者无法将变体引入可派发引用，原生派发该引用被拒，独立读者确认零新增 run / job。产品兼容入口在 M3 还须以可辨识的错误报告不支持该环境语义，并验证未派发。 [固定 Runner 配置](../../tests/contracts/gitea-upstream/compat/arm64-readgate-runner.yaml) · [明确拒绝操作单](../../tests/contracts/gitea-upstream/compat/runner-runbook.md#原生环境审批字段的拒绝对照)

GitHub 环境审批若作为对照另行运行，应先核实目标仓库的可见性、计划和 Required reviewers 实际可用，再以合成 canary 取证批准前等待、拒绝后零执行和批准后才可访问。GitHub 官方文档指出 Free、Pro、Team 的 Required reviewers 只适用于公开仓库。此项与已选首版拒绝路径、GitHub 普通角色 REST 对照及 RadishForge 生产部署授权分别验收。 [GitHub 环境配置](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments)

本次出口复核之后，单字段负例已在获准的临时 arm64 VM 取得受控仓库拒绝和零新增 run / job 的证据，先前待取证的这一切片已验证。最终支持组合、原生 amd64 及 GitHub 普通角色对照仍沿上述条件收口。 [后续实测](2026-11-30-m0-arm64-environment-denial.md)

## 原生 amd64 执行位置评审

以 `a0a4608` 为基线，本机无可用的独享原生 amd64 环境。GitHub 官方给私有仓库的标准 `ubuntu-24.04` 标注 x64、2 vCPU、8 GB 内存、14 GB SSD，每个 job 分配新的 VM。官方镜像清单列有 Docker Engine 和 Compose。可以在一个 VM 内临时运行固定的 Gitea、PostgreSQL 和仓库级 Runner，并仅由合成普通写者在该 Gitea 中派发一次原样工具链。实际宿主架构、Docker daemon、数据盘余量和网络隔离仍须在当次运行开始时读回。GitHub 托管镜像版本随平台更新，实测时记录当次镜像。 [托管 Runner 规格](https://docs.github.com/en/actions/reference/runners/github-hosted-runners) · [Ubuntu 24.04 镜像清单](https://github.com/actions/runner-images/blob/main/images/ubuntu/Ubuntu2404-Readme.md) · [原生首批操作单](../../tests/contracts/gitea-upstream/compat/runner-runbook.md#原生-amd64-首条工作流)

用固定 REST `2026-03-10` 只读复查 `laugh0608/RadishForge-Test`。仓库 ID `1451320859`，个人私有仓库，默认分支 `main`，Actions 关闭。工作流与历史运行各为 0，两个现存分支的完整树中均无 `.github/workflows/` 文件。协作者仍只有所有者一人。两条既有分支的提交与前次记录相同，GitHub 普通角色实测仍缺独立账号。 [前次角色读回](2026-11-17-m0-rest-evidence-review.md#个人仓库普通写者复查)

放行前确认测试仓设置、临时分支写入、运行与清理的授权。候选仅推送独立临时分支一次，通过 `push` 的精确分支过滤启动一个外层 job，时限 30 分钟。外层 `permissions: {}`，仅携带合成夹具，内层沿固定镜像、任务 CA、独立数据库网与 job 内网、受限出站和无 job Docker socket 的条件执行。预算保留 2 GiB 测试下载上限与末段清理窗口。额度以实际账户为准，公开单价为每分钟 US$0.006，30 分钟标准 Linux x64 计算按该单价约 US$0.18。待外层终态与证据读回后按本批归属清理临时分支并恢复 Actions 关闭。若预检不合格、结果未知或超时，停止后续触发，按该分支和完整 SHA 对账。 [推送触发](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#push) · [托管费率](https://docs.github.com/en/billing/reference/actions-runner-pricing) · [额度与费用](https://docs.github.com/en/actions/concepts/billing-and-usage)

本次结论为候选执行位置通过文档与仓库状态复查，实际运行待授权。成功结果仅增加固定 Gitea 组合的原生 amd64 工具链证据。GitHub 原样工作流参考、独立 GitHub 普通角色与原始镜像用例分别保留待验。 [四份原始样例](../architecture/github-compatibility.md#m0-s04-四份原始样例的证据范围)
