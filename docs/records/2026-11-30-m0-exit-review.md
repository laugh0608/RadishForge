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

选中的固定模板以已审阅字节、受保护的引用和发现目录、固定仓库级 Runner 与只读入口为执行边界。先补一次 `environment` 单字段变体的有界负例。预期普通写者无法将变体引入可派发引用，原生派发该引用被拒，独立读者确认零新增 run / job。产品兼容入口在 M3 还须以可辨识的错误报告不支持该环境语义，并验证未派发。 [固定 Runner 配置](../../tests/contracts/m0/compat/arm64-readgate-runner.yaml) · [明确拒绝操作单](../../tests/contracts/m0/compat/runner-runbook.md#原生环境审批字段的拒绝对照)

GitHub 环境审批若作为对照另行运行，应先核实目标仓库的可见性、计划和 Required reviewers 实际可用，再以合成 canary 取证批准前等待、拒绝后零执行和批准后才可访问。GitHub 官方文档指出 Free、Pro、Team 的 Required reviewers 只适用于公开仓库。此项与已选首版拒绝路径、GitHub 普通角色 REST 对照及 RadishForge 生产部署授权分别验收。 [GitHub 环境配置](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments)

本次出口复核之后，单字段负例已在获准的临时 arm64 VM 取得受控仓库拒绝和零新增 run / job 的证据，先前待取证的这一切片已验证。最终支持组合、原生 amd64 及 GitHub 普通角色对照仍沿上述条件收口。 [后续实测](2026-11-30-m0-arm64-environment-denial.md)
