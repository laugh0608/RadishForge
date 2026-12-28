---
maintenance: frozen
---

# 2026-11 M0 历史实验与进展归档

> 归档说明。下文“29 条”指归档前 `7532657` 版 `docs/status/current.md` 的“当前事实”条目，包含规划、治理和实验，归并后见下方明细。“27 条”按[上游差异与接口缺口](../architecture/github-compatibility.md#m0-现有差异基线)编号 M0-G01 至 M0-G27 统计。
>
> 跨月补记。明细第 9 项保留了 2026-12-07 的只读复查（`7c5e27b`）。其中 `3111071` 对应 [2026-11-17 的协作者权限复查](2026-11-17-m0-rest-evidence-review.md#个人仓库普通写者复查)。两次均未取得 GitHub 普通写者与撤权的实际验证结果。

本记录归档原 `docs/status/current.md` 中截至 2026-11-30 的 M0 阶段进展日志与 29 条历史实验细节，供追溯使用。历史记录不授予新的运行、依赖或远端操作授权；当前阶段、下一步与现行停止线见[当前状态](../status/current.md)。

## 2026-11 进展时间线

- **2026-11-30 · M0 出口复核与首批组合收敛**：单一私有 Issue 列表固定模板通过三组 arm64 准入对照（普通写者成功派发获准模板，11 项负例零新增 run / job，CA 挂载失败补齐后同 SHA 成功派发，资源已清理）。所有者确认采纳该固定模板作为首版「需适配」路径，依赖原生 `environment` 审批的工作流须在派发前明确拒绝；单字段变体实测模板更新 403、分支创建被拒、派发 404、零新增 run / job。两个 arm64 环境运行时与镜像已核对，amd64 五个子 manifest 及 config 已静态验证，发行组合与原生 amd64 / GitHub 普通角色待补证。[准入实测](2026-11-30-m0-arm64-template-admission.md) · [首版边界](../architecture/github-compatibility.md#首版受控模板与环境审批边界) · [拒绝实测](2026-11-30-m0-arm64-environment-denial.md) · [出口复核](2026-11-30-m0-exit-review.md) · [首批组合](../planning/m0-s01-baseline.md#首批组合与支持边界) · [核对与收口顺序](2026-11-30-m0-first-support-combination.md)
- **2026-11-24 · 主线 CI 门禁与专用 arm64 VM 工作流**：[PR #1](https://github.com/laugh0608/RadishForge/pull/1) 以 merge commit `dd88e4b` 合入 master 并快进回流 dev，托管 CI（治理检查、70 项 Python 测试、`Candidate Quality`）及草稿失败/跳过/取消传播均已验收。专用 arm64 VM 跑通普通写者提交 → run / attempt → 私有镜像 Digest → Release / 附件，独立读者按 Digest 拉取并核对字节；同组自动取消通过，job 权限验收失败，原生不支持环境审批。G23 目标缺失时零发布 PATCH；`162d0e7` 记录固定模板只读入口。[当日提交与证据复核](2026-11-24-day-review.md) · [CI 验收记录](2026-11-24-candidate-quality.md) · [权限配置与停止条件](2026-11-24-m0-actions-settings.md) · [arm64 权限与并发实测](2026-11-24-m0-arm64-actions-policy.md) · [四份原始样例证据范围](../architecture/github-compatibility.md#m0-s04-四份原始样例的证据范围) · [arm64 单镜像与 Release 实测](2026-11-24-m0-arm64-image-release.md) · [G23 拒绝](2026-11-24-m0-runner-platform-and-g23.md#g23-目标提交缺失)
- **2026-11-17 · Runner 操作单、OCI / Release / G06 补证与 REST 复核**：保存 12 个提交，70 项本地测试通过，OrbStack 资源已清理。交付[基础 Runner 操作单](../../tests/contracts/gitea-upstream/compat/runner-runbook.md)并确认本机 OrbStack 为 Linux arm64。所有者确认 G26 验证 30 天受控保留、G27 停用/删除 PAT 后拒绝交换；完成 G24–G26 权限/清理/原 Digest 恢复。G19 补私有组织 `repo.releases` 写到读与移出 team 证据（`041cd88`）；G20 补混合 PATCH 字段实测（`2a1bf3e`）；G06 补正常自助撤销重启持久性（`d3cd475`）与撤销时序验收边界（`596d1b7`）；G22 隔离实测提交 `dc33663`；COMP-01 复核双端 REST 与 GitHub 个人私有仓库只读证据。[提交回顾](2026-11-17-day-review.md) · [静态准备](2026-11-17-m0-runner-preparation.md) · [首版 OCI 决定](../adr/0006-oci-authorization-and-digest-retention.md#first-release-oci-decisions) · [OCI 保留实测](2026-11-17-m0-oci-retention-validation.md) · [G19 实测](2026-11-17-m0-release-org-role-transitions.md) · [G20 实测](2026-11-17-m0-release-edit-fields.md) · [G06 重启实测](2026-11-17-m0-oauth-restart-validation.md) · [撤销时序复核](2026-11-17-m0-oauth-revocation-timing-review.md) · [REST 复核](2026-11-17-m0-rest-evidence-review.md) · [G22 隔离实测](2026-11-17-m0-release-publication-readback.md#固定版-gitea-隔离实测) · [G23 正向](2026-11-17-m0-release-target-preflight.md)
- **2026-11-10 · 收口路线确认**：所有者确认按“关键取舍 → 最小 Runner 链路 → 定向补证与组合 → 阶段评审”收口，保留原 M0-S01–S04。[规划记录](2026-11-10-m0-closeout-planning.md)
- **2026-11-09 · M0-S04 REST 与撤销核查**：取得固定版 Gitea 同源 REST、GitHub 所有者/匿名参考及只读 PAT 证据；G19 / G20 / G27 补证与 Harbor 静态核查完成。[当日提交与交接](2026-11-09-day-review.md) · [G27 方案核查](2026-11-09-m0-registry-revocation-options.md)
- **2026-11-04 · 生命周期、Issue、Release 与 OCI 对照验证**：五笔提交（`78d11a2`、`a6eca0d`、`c825fb2`、`c77b29e`、`01eb1b0`）与 63 项本地测试通过，最终 OCI / Release / Issue / profiles 分别保留 4 / 5 / 12 / 1 条差异退出 2，七批资源清理读回为 0。[收工回顾](2026-11-04-day-review.md)

## M0 历史实验明细与差异基线

以下保留原 M0 阶段形成的 27 条上游差异基线与关键实验事实：

1. **治理与规划起步**：P0-07 文档整合（`bac115e`）建立[专题索引](../planning/topics.md)与 [M0-S01–M0-S04](../planning/m0-validation.md)，参考五个只读兄弟项目提炼[治理来源](../references/governance-review.md)；Python 标准库治理检查器与初始 Git/远端配置分别记录于[整合记录](2026-11-01-planning-integration.md)、[M0-S01 记录](2026-11-01-m0-s01-review.md)、[治理记录](2026-10-29-governance-foundation.md)、[初始化记录](2026-10-29-local-git-bootstrap.md)与[远端记录](2026-10-29-remote-governance.md)。
2. **候选组合与隔离探针**：M0-S01 选定 Gitea 28.2.0-rootless、PostgreSQL 18.6-bookworm（OrbStack `orbstack` 本机 arm64 与 UTM 专用 arm64 VM Runner 5.2.4），配置[M0 隔离探针](../../tests/contracts/gitea-upstream/README.md)（仅回环端口、独立网络/卷、任务 CA，无 Runner/socket/privileged）。[arm64 私有工作流](2026-11-24-m0-runner-arm64.md)
3. **本机协议与授权组合（3 条 scope 差异）**：[11 月 1 日验证](2026-11-01-m0-local-validation.md)覆盖 TLS、PKCE、私有资源、Issue 读写、跨用户隔离与撤权；保留 3 条 scope 差异（public-only 原组合 UserInfo 403，常见 OIDC / 未知 scope 可读私有仓库）。按 [ADR 0003](../adr/0003-gitea-authorization-profiles.md) 收敛最初三种[授权组合](../../tests/contracts/gitea-upstream/gitea-auth-profile.json)，并在 Release 切片新增第四种独立 `release_write`（[ADR 0005](../adr/0005-release-authorization-and-reconciliation.md)）。
4. **OAuth 生命周期与撤销边界（2 条生命周期差异 + 1 条公开撤销接口缺口）**：[11 月 1 日](2026-11-01-m0-auth-profile-validation.md)与[11 月 4 日](2026-11-04-m0-lifecycle-validation.md)覆盖拒绝同意、并发刷新、旧值重放、3602.849 秒真实 refresh 到期与原生单用户撤销；关闭表单/查询串资源鉴权后过期目标 Token 返回 inactive，但禁用账号仍可 refresh / introspection active（在线账号 403）。固定版无公开单用户 grant 自动撤销入口，见 [ADR 0003 撤销边界](../adr/0003-gitea-authorization-profiles.md#2026-11-09-单用户-grant-撤销边界)。
5. **Issue 上游切片（12 条差异）**：[Issue 切片](2026-11-04-m0-issue-validation.md)覆盖排除 PR、正文版本冲突、分类、权限与 TLS 响应丢失回查（32 条命名记录保留 12 条 gap：非法输入被忽略/转换、无效筛选变宽、部分 500、复合编辑部分生效、创建分类静默丢弃），边界收敛于 [ADR 0004](../adr/0004-issue-validation-and-reconciliation.md)。
6. **Release 上游切片（5 条差异）**：[Release 切片](2026-11-04-m0-release-validation.md)覆盖草稿/分页、Tag SHA、附件字节摘要、撤权与响应丢失对账；保留 5 条差异（草稿只读 scope 元数据/下载不一致、空字段清除被忽略、Tag POST 状态码不一致、已有 Tag 与 target 不同仍发布、无效 target 500）。
7. **OCI / Registry 切片（4 条差异）**：[OCI 切片](2026-11-04-m0-oci-validation.md)使用[Registry 契约](../../tests/contracts/gitea-upstream/gitea-registry-profile.json)与临时工具 regctl v0.11.7 验证私有组织、Blob/Manifest Digest、降权与 9 个超时/半包场景；保留 4 条差异（公开个人包仓库 link 不提供隐私、Registry pull 不收窄 write PAT、覆盖最后 Tag 后旧 Digest 404、删除 PAT 后旧 JWT 仍可读写且可换发后继），首版承诺见 [ADR 0006](../adr/0006-oci-authorization-and-digest-retention.md)。
8. **差异总汇与清理结果**：[M0-S04 差异基线](../architecture/github-compatibility.md#m0-现有差异基线)合计 27 条差异（3 scope + 2 生命周期 + 1 撤销缺口 + 12 Issue + 5 Release + 4 OCI）。11 月 1 日与 11 月 4 日七批实验的容器、网络、卷、任务镜像及 `.local/m0` 凭据/证书均已清理归零（端口 18443 / 19443 / 18543 已释放）。
9. **GitHub 个人私有仓库只读复查**：`RadishForge-Test`（ID `1451320859`，私有，默认分支 `main`，Actions 关闭，协作者仅所有者）已于 2026-12-07 以固定 REST `2026-03-10` 复查（`3111071`）；暂不注册机器账号，普通角色读写与撤权待独立身份与获准目标后补证。[角色复查](2026-11-17-m0-rest-evidence-review.md#个人仓库普通写者复查)
