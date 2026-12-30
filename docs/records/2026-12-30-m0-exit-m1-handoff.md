---
maintenance: frozen
---

# 2026-12-30 · M0 六项出口与 M1 正式交接复核

**M0 暂不通过。** 第 4 项缺 GitHub 普通角色对照和首批兼容逐项结论，第 1 项因此还不能冻结支持组合。M1 四项在已接入范围有交接证据，待 M0 通过后核对差异再决定正式晋级。M2 保留个人私库验收结果，仍依赖 M1。M3 暂不启动。

基线为本地 `dev` 的 `49f7db0`。本次复算仓内证据和 Git 树，按[现行出口](../planning/acceptance.md#m0-exit)复评[上次结论](2026-11-30-m0-exit-review.md)。没有连接远端账号、启动服务或重跑真实上游。

## 六项判定

| 出口 | 判定 | 依据与解除条件 |
| --- | --- | --- |
| 1 · 输入与支持组合 | 待冻结 | [两个 arm64 环境](2026-11-30-m0-first-support-combination.md)可追溯。待第 4 项明确必需路径后，合并 S01—S04 的版本、平台、配置、Digest、来源、许可及限制，评审通过后冻结。 |
| 2 · BASE-01 | 已满足最小范围 | [Issue](2026-11-04-m0-issue-validation.md)、[真实 Runner](2026-11-24-m0-runner-lifecycle.md)、[单镜像与发布附件](2026-11-24-m0-arm64-image-release.md)以及[写后对账](2026-11-04-m0-release-validation.md)有独立证据。限所测操作和单镜像。 |
| 3 · 权限、保留和恢复 | 已选机制有据 | 沿用[已批准的限制](../architecture/github-compatibility.md#closeout-disposition)。上次待验的环境字段拒绝已补齐。若入选范围扩大、发现可绕过的路径或依赖未定补丁，须重开本项。 |
| 4 · 首批兼容 | 未满足 | [参考端现有结果](2026-11-17-m0-rest-evidence-review.md)只证明所有者、匿名或凭据限制。须补普通角色与撤权，对照入选路径的实际行为，保留失败和未验项。调整首批承诺须所有者明确确认。 |
| 5 · M1 接收合同 | 内容齐备 | 下表列明可沿用的接口、权限、错误、恢复和限制。[路线图](../planning/roadmap.md)要求先通过 M0，再评 M1 权限隔离与各项验收。 |
| 6 · 同步与资源 | 本批完成 | [任务](../planning/tasks.md)、[专题](../planning/m0-validation.md#closeout-blockers)、[当前状态](../status/current.md)、[架构图](../architecture/architecture-map.html)和记录同步。仅使用自动清理的临时索引和对象目录。上批资源清理见各次原始记录。 |

## 已有证据的适用范围

- **环境分开核对。** [协议环境](../planning/m0-s01-baseline.md#首批组合与支持边界)为 OrbStack Linux arm64，Engine 29.8.2、Compose 5.5.0，关闭 Actions。工作流在 UTM Debian 13 arm64、Engine 26.1.5+dfsg1、Runner 5.2.4 上运行。两者使用 Gitea 28.2.0-rootless 与 PostgreSQL 18.6-bookworm。工具链样例的 Go 1.27.3、Node 24.22.2、npm 11.19.1 与工作台构建版本分列。
- **归档一致性。** [来源快照](2026-11-01-m0-s01-sources.json)中 Gitea、PostgreSQL、Runner 的 arm64 子摘要与实测一致。工具链、生命周期、单镜像、模板准入和环境拒绝五批记录的上述镜像及 job 镜像 Digest 一致。复算[样例目录](../../tests/contracts/gitea-upstream/compat/README.md)的工具链、生命周期、策略、arm64 镜像、只读模板、Runner 配置及 REST 源码夹具，7 个文件共 9 处摘要相符。
- **独立读回。** [交付数据](2026-11-24-m0-arm64-image-release-results.json)中，Tag `m0-oci-arm64-01` 指向 `eb7b90db4f93fb9e1820856847052d466f23aa3d`，run / attempt / job 为 `1 / 1 / 1`。构建与发布两处独立拉取结果一致，Manifest 为 `sha256:88ca004767ce4e2202d5be275fa5abc9eb165d95afde806c789ee1d7ee8e3e20`。按归档字段重建来源附件，463 字节及 SHA-256 均吻合。仓库归属按请求路径与嵌套对象核对，不采信值为 0 的顶层仓库 ID。
- **失败和恢复。** 运行 3 明确失败，运行 4 取消后第 2 次尝试成功，运行 5 失联后等待上游报失败。Issue / Release 响应丢失后按稳定目标回查，缺少唯一证据则保留未知，禁止盲重写。未据此判定工作流派发超时、五组件发布或生产恢复通过。

## 关键限制与兼容差距

沿用 [G01—G27 分组](../architecture/github-compatibility.md#closeout-disposition)。[四种 OAuth 用途](../architecture/identity-access.md)分别为 `identity`、`resource_read`、`issue_write` 和 `release_write`，凭据分离，按当前账号和对象复核权限。G06 保留原生 UI 撤销，公开的自动单用户撤销仍缺。Issue 和 Release 保留输入前检、部分生效与未知结果回查。草稿各入口另核写权限，自动清空说明仍受限。包权限按实际所有者和对象判定，关联仓库不能收窄 Bearer 权限。

[G26 / G27 决定](../adr/0006-oci-authorization-and-digest-retention.md#first-release-oci-decisions)未变。[清理及恢复短测](2026-11-17-m0-oci-retention-validation.md)已验隔离发布引用与原坐标、原字节恢复。持续引用及成功切换后 30 天的跨环境保留仍需产品验收。[删除 PAT](2026-11-09-m0-registry-bearer-reissue.md)后原 PAT 交换被拒，已有 Bearer 仍可访问和换发。产品应独立停用授权，不承诺远端失效时限。

四份原件与 `9f2b734` 的初始内容逐字节一致，六个 Action 的完整提交与[样例清单](../../tests/contracts/gitea-upstream/compat/README.md)一致。对照[双端矩阵](../architecture/github-compatibility.md#m0-s04-四份原始样例的证据范围)保留以下边界。

| 原件 | 固定版实测与差异 | 后续归属 |
| --- | --- | --- |
| `toolchain.yml` | Gitea arm64 原件已通过。托管 x64 内层在 `setup-node` 失败 | GitHub 原件参考待验。[amd64 失败取证](2026-12-07-m0-x64-log-readback-run.md)及 Linux / Windows 额外宿主复测按 12 月 8 日调整列入发布准备期 |
| `image.yml` | `image-arm64.yml` 改用 Git 和 rootless BuildKit 的 buildctl，未跑原件的 Docker Action 链 | 原件须先决定独立 Docker daemon 边界，再取双端结果 |
| `policy.yml` | 原生 job 权限失败，同组自动取消成立，环境审批不支持。另选的 `readgate-arm64.yml` 仅适配手动读取单个私库 Issue 列表 | [模板准入](2026-11-30-m0-arm64-template-admission.md)的 11 项及[环境变体](2026-11-30-m0-arm64-environment-denial.md)的 3 项拒绝均零新增 run / job。参考端审批另验，产品拒绝与零派发归 COMP-02 |
| `fork.yml` | 两端同仓和受控 fork 的配对 PR 均待验证 | 获准独立贡献者、私库及审批配置后再核事件、权限和合成标记可见性 |

M0-S04 只对列为 M0 必需的路径要求本阶段真实结果。其余样例继续在 COMP-01 / COMP-02 跟踪，REST 与客户端差异归 COMP-03。不能以替代夹具、静默忽略字段或未运行项宣称等价。

## M1 交接与复验条件

| 任务 | 可沿用的合同与证据 | 触发复验的变化 |
| --- | --- | --- |
| M1-01 · BASE-02 | [生成客户端、服务与迁移](2026-11-30-m1-web-foundation.md)分开执行。工作台按受限角色访问自有 PostgreSQL，配置或就绪失败可见。近期两批均核验 10 条迁移，Gitea 自用临时 SQLite | OpenAPI、生成器、运行配置、迁移或权限变化时复验构建、空库迁移、只读验证与断连 |
| M1-02 · IAM-01/02 | [两套合成发行方](2026-12-07-m1-stage-review.md)按 issuer 和 subject 隔离，显式绑定。私库撤权后重查 403，本地停用后新读和在途读取 409。[解绑](2026-12-07-m1-gitea-unbind.md)清本地凭据。[排队后失权](2026-12-30-m1-permission-validation.md)的独立对账身份不能替代用户 | 新发行方、授权配置、持久缓存或后台作业接入时复核实际身份、执行前权限及迟到结果。静止页面无即时撤权推送，Radish 发行方联测后置 |
| M1-03 · REPO-01 / UI-01 | [项目和代码](2026-12-07-m1-project-repositories.md)按实例和稳定仓库 ID 定位。[PR 摘要](2026-12-30-m1-pull-summary.md)额外复核 PR 单元，失权清除内容和链接。评审、合并留在 Gitea | 上游版本、定位、权限、分页或页面请求顺序变化时重验改名与同名替换、仅撤销 PR 单元、在途拒绝和旧视图清除 |
| M1-04 · EVENT-01 | 单仓单分支[验签、持久化、去重和 API 对账](2026-12-07-m1-gitea-event-reconciliation.md)。[中断接管](2026-12-21-m1-event-review.md)与[末次失败补验](2026-12-30-m1-event-recovery.md)证明新投递可再领取且旧失败可追溯 | 事件类型、执行身份、队列或租约变化时补真实投递和故障注入。末次读失败与租约耗尽仅在隔离库注入 |

以临时索引把 `49f7db0` 的 19 个代码与测试变更叠加到 `e455582`，复得 M1-03 验收树 `fb6239277e7c8fe64a39e94bc473b9669d37bc25`。对比 `6771e03`，事件模块、迁移、命令和 Go 依赖未变。对比 `4fec5cb`，提取共用的 `openRepositoryByID` 和 `readComponent` 时保留了原 Issue 两个函数的实现。

M2 继续引用[同版连续验收](2026-12-21-m2-issue-continuity.md)与[键鼠复验](2026-12-21-m2-issue-keyboard.md)各自的候选和写入次数。M1-03 的浏览器未配置 Issue 写授权，不能把两批历史写入合并为本次实测。若共用入口的目标选择或授权行为改变，须同时回归受影响的代码、PR 和 Issue。

## 下一决定

先按[普通角色操作单](../../tests/contracts/gitea-upstream/compat/rest-runbook.md#普通角色取证的目标选择)补参考端权限证据，再按[阻塞清单](../planning/m0-validation.md#closeout-blockers)确定首批范围和组合。若条件未齐，保留缺证项，不扩大平台矩阵。M0 通过后，按上表逐项核对冻结输入与已验输入，只补变化或新失败涉及的路径。权限隔离和四项验收均成立后再决定 M1 是否晋级。
