---
maintenance: frozen
---

# 2026-12-30 · 兼容声明条件调整后的阶段复评

**M0、M1、M2 依次通过各自规定的范围。** M0 冻结开发用 arm64 组合和差异处置，M1 交接已接入的身份、仓库与单分支对账，M2 交接个人私库 Issue 主路径及基础交互。下一项核对组织私库的 Issue 单元权限。M3 暂不启动。

基线为本地 `dev` 的 `afcf530`。本次按仓内实测记录、样例字节和候选差异评审，没有重跑上游、托管 CI 或浏览器。[调整前的交接复核](2026-12-30-m0-exit-m1-handoff.md)保留当时第 1、4 项未通过的依据。本记录接续该次复核，未改变历史测试结果。

## 本次决定

所有者确认将独立 GitHub 普通角色对照移至[对应兼容声明之前](../planning/acceptance.md#github-role-evidence)。缺证的具体行为仍为待验证。GitHub 所有者、匿名与只读 PAT 的对照不能替代普通读者、写者或已移除协作者的结果。已测 Gitea 权限仅适用于所测配置和角色。

保留原首版目标、Gitea 权限与恢复要求、COMP-01 至 COMP-03 的产品验收以及 G0-02 的独立账号验证。未增加任何 GitHub 权限等价结论，也未放行未经验证的原始工作流。

## M0 六项出口

先按[验收矩阵](../planning/acceptance.md#m0-exit)确定必需样例与限制，再合并 S01—S04 的结果。冻结基线为 `afcf530` 下的[版本、许可和 OpenAPI](../planning/m0-s01-baseline.md)、[协议配置](../../tests/contracts/gitea-upstream/compose.yaml)、[授权配置](../../tests/contracts/gitea-upstream/gitea-auth-profile.json)和 [Runner 输入与平台 Digest](../../tests/contracts/gitea-upstream/compat/runner-runbook.md)。

| 出口 | 本次判定及证据 |
| --- | --- |
| 1 · 组合与来源 | **通过。** OrbStack 协议环境和 UTM 工作流环境分别冻结，使用 Gitea 28.2.0-rootless、PostgreSQL 18.6-bookworm。工作流固定 Runner 5.2.4、arm64 job、Go 1.27.3、Node 24.22.2、npm 11.19.1。单镜像夹具使用独立 rootless BuildKit 0.35.1。[来源快照](2026-11-01-m0-s01-sources.json)及五批运行记录的共同镜像摘要一致。产品工程工具链和发行平台单列。 |
| 2 · BASE-01 | **通过。** [Issue](2026-11-04-m0-issue-validation.md)、[无 Runner 排队与取消](2026-11-24-m0-actions-settings.md)、[失败、重跑、失联](2026-11-24-m0-runner-lifecycle.md)及[单镜像来源和附件](2026-11-24-m0-arm64-image-release.md)成立。复算源码 SHA、run / attempt / job、两处独立拉取与 463 字节来源附件一致。未知写入按原目标回查。 |
| 3 · 权限与恢复 | **通过，限已批准机制。** [G01—G27](../architecture/github-compatibility.md#closeout-disposition)保留受控授权、在线账号复核、写前校验、部分生效与结果回查。G06 仅有原生 UI 撤销，草稿读取须另核写权限。G26 已验实际清理和原字节恢复，跨环境 30 天窗口归 M5。G27 原 PAT 交换被拒，已有 Bearer 仍可能访问及换发，产品独立停用仍须验收。[首版决定](../adr/0006-oci-authorization-and-digest-retention.md#first-release-oci-decisions) |
| 4 · 样例与差异 | **通过样例冻结。** 四份原件与 `9f2b734` 逐字节相同，六个 Action 提交与清单相符。7 个夹具及配置的 9 处归档摘要复算相符。下表分列行为判定与未取证项。 |
| 5 · M1 接收 | **通过。** [交接表](2026-12-30-m0-exit-m1-handoff.md#m1-交接与复验条件)列明接口、权限、错误、恢复、限制和复验条件。经核对本次调整未改变工作台运行合同。 |
| 6 · 同步与资源 | **通过。** [任务](../planning/tasks.md)、[路线图](../planning/roadmap.md)、[专题](../planning/topics.md)、[当前状态](../status/current.md)和[架构图](../architecture/architecture-map.html)同批更新。未启动服务，无新增远端对象或运行资源待交接。 |

### S04 首批范围判定

| 样例 | M0 保留的实际结论 | 仍待验的能力 |
| --- | --- | --- |
| `toolchain.yml` | [Gitea arm64 原件](2026-11-24-m0-runner-arm64.md)通过 | GitHub 原件等价待验证。[托管 x64](2026-12-07-m0-x64-log-readback-run.md)的内层 Gitea 在 `setup-node` 失败，发布准备期补日志和复测 |
| `image.yml` | [arm64 夹具](2026-11-24-m0-arm64-image-release.md)以 Git 和 buildctl 替换 Docker Action 步骤，满足单镜像最小链路 | 原件仍待验证，独立 Docker daemon 边界须先确认 |
| `policy.yml` | [原生 job 权限失败](2026-11-24-m0-arm64-actions-policy.md)，同组自动取消已验。单一手动只读模板为需适配，原生环境审批不支持。[11 个准入负例](2026-11-30-m0-arm64-template-admission.md)及[3 个环境变体负例](2026-11-30-m0-arm64-environment-denial.md)均零新增 run / job | 参考端审批和产品入口明确拒绝与零派发另验，不支持任意 YAML 安全承诺 |
| `fork.yml` | 固定原件、事件与权限预期 | 两端同仓及受控 fork PR 配对、审批和秘密可见性待验证 |
| REST 与客户端 | [同源差异](2026-11-17-m0-rest-evidence-review.md)保留。固定 REST `2026-03-10`、gh `v2.96.0` 和[原始请求](../../tests/contracts/gitea-upstream/compat/README.md#rest-与客户端样例) | 普通角色与撤权、指定客户端及产品兼容入口的逐项结果待验证。声明前按[对应操作](../architecture/github-compatibility.md#role-comparison)补齐 |

## M1 与 M2 依赖复评

| 顺序 | 已满足的验收 | 候选及限制 |
| --- | --- | --- |
| M1-01、M1-02 | [BASE-02](2026-11-30-m1-web-foundation.md)、[IAM-01](2026-12-07-m1-stage-review.md)和 [IAM-02 已接入路径](2026-12-30-m1-permission-validation.md)有集成、浏览器和真实权限证据 | 两套合成发行方不合并身份，显式绑定及[本地解绑](2026-12-07-m1-gitea-unbind.md)。`4fec5cb` 覆盖私库撤权、新读和在途停用、独立后台账号排队后失权。Radish 发行方和新增消费者另验 |
| M1-03、M1-04 | [REPO-01 与页面交互](2026-12-30-m1-pull-summary.md)、[EVENT-01](2026-12-30-m1-event-recovery.md)通过 | 个人项目、代码浏览和逐条 PR 跳转，含组织私库仅撤销 PR 权限。事件限单仓单分支，末次失败与租约耗尽为隔离库注入。自 `49f7db0` 起仅改 Web 检查和文档，未改运行代码 |
| M2-01、M2-02 | 个人私库 [ISSUE-01 同版连续操作](2026-12-21-m2-issue-continuity.md)与 [UI-01 键鼠复验](2026-12-21-m2-issue-keyboard.md)通过 | `fd19239` 对应同一 Issue 的 12 次写入，`5174974` 对应预设误提交修复与另批 10 次写入。各有独立回读。代理键鼠操作与自动化分列，未做自然人或读屏器体验验收 |

M2 实测后，`4fec5cb` 将读取授权核验集中到共享 GET 入口，补上终查失败时丢弃结果。[隔离回归](2026-12-30-m1-access-review.md)覆盖列表失权和 PATCH 后失权仅写一次。`49f7db0` 提取的两个共用定位函数保留原 Issue 实现，随后[Web 状态检查](2026-12-30-web-state-checks.md)覆盖 13 项回归。本批沿用上述分项结果，未将历史写入计为当前提交的真实重跑。

## 整体进度与下一步

- **P0、G0**　规划与本地治理完成。基础保护及必需检查有历史证据，G0-02 的独立账号拒绝行为和安全报告渠道仍待验。
- **近期**　先查[组织私库 Issue 单元失权](../status/current.md#org-issue-check)。[PR 实测](2026-12-30-m1-pull-summary.md#在途撤权与修复)发现仓库元数据可在单元失权后保持不变。[Issue 列表及详情](../../internal/identity/repository_issues.go)会核对仓库和本地授权，是否仍能返回迟到内容须实测。继承标签后续单列。
- **M3—M6**　M3 四项均未启动。条件具备且明确恢复后再评工作流、普通用户 Actions 授权、作业失权和独立 Runner。M4 五组件发布、M5 同 Digest 部署及回退、M6 安装、升级、备份恢复与分发许可仍待实施。首版端到端交付尚未完成。
