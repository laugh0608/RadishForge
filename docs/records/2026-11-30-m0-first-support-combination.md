# 2026-11-30 M0 首批支持组合收敛

以本地 `dev` 的 `3e06afe` 为基线，复核已归档的实际环境、精确输入、结果和公开来源。本批明确后续复现使用的 M0 输入，并固定原生 amd64 下一批验证的镜像元数据。两个工作环境分别留档。发行组合和 M0 阶段出口仍待评审。 [M0-S01 基线](../planning/m0-s01-baseline.md#首批组合与支持边界) · [M0 出口](../planning/acceptance.md#m0-exit)

## 可复用的已测组合

| 组合 | 已测输入与范围 |
| --- | --- |
| arm64 协议环境 | OrbStack 上 Linux arm64，Engine `29.8.2`、Compose `5.5.0`，Gitea `28.2.0-rootless` 和 PostgreSQL `18.6-bookworm`。沿固定 Compose、任务 CA、独立库与两套 Gitea issuer，覆盖已归档的 OIDC / OAuth、普通用户、Issue、Release 与 OCI 协议切片。此组合的 Actions 关闭。 [Compose](../../tests/contracts/gitea-upstream/compose.yaml) · [协议取证](2026-11-01-m0-local-validation.md) · [差异基线](../architecture/github-compatibility.md#m0-现有差异基线) |
| arm64 工作流环境 | UTM `4.7.5`、Debian 13 `20261123-2671`、Engine `26.1.5+dfsg1` / API `1.45`、同版 Gitea / PostgreSQL、基础 Runner `5.2.4`、`ubuntu-24.04` 对应的固定 arm64 job 镜像。私有工具链原样例、触发生命周期和单镜像 Digest → Release / 附件各按原运行记录适用。单镜像验证使用独立 rootless BuildKit `0.35.1` 和 Skopeo `1.18.0`。 [工具链](2026-11-24-m0-runner-arm64.md) · [生命周期](2026-11-24-m0-runner-lifecycle.md) · [单镜像交付](2026-11-24-m0-arm64-image-release.md) |
| 首版受控 Actions 路径 | 沿 arm64 工作流环境，核对固定手动模板、治理规则、仓库级 Runner 和独立私有 Issue 列表只读入口。配置和模板逐字节复算与归档相同。现有证据覆盖普通写者准入、`environment` 字段变体的受控仓库拒绝，以及独立读者回读零新增 run / job。产品入口的明确拒绝仍在 M3 验收。 [固定配置](../../tests/contracts/gitea-upstream/compat/arm64-readgate-runner.yaml) · [准入](2026-11-30-m0-arm64-template-admission.md) · [环境字段拒绝](2026-11-30-m0-arm64-environment-denial.md) |
| M1 工具链候选 | Go `1.27.3`、Node `24.22.2` 和随附 npm `11.19.1` 的实际版本断言已在 arm64 原样工具链 job 通过。包管理器配置、应用构建与开发机安装按 M1 工程验收。 [版本断言](2026-11-24-m0-runner-arm64.md) · [候选来源](../planning/m0-s01-baseline.md#候选选择) |
| 发行环境候选 | 保留 Linux x86_64、Engine `29.9.2` 与 Compose `5.6.1` 的规划入口和验收要求。此前两个 arm64 环境使用不同 Engine，部署、升级与恢复按 M6 实测。Gitea `28.4.0` 发行说明列有 Actions API 修正与依赖安全更新。本批继续使用 `28.2.0` 作为实测版本，新版如入选须固定输入并复验相关契约和运行。 [部署策略](../deployment/strategy.md) · [Gitea 28.4.0 发行](https://github.com/go-gitea/gitea/releases/tag/v28.4.0) · [Engine 29.9.2 发行](https://docs.docker.com/engine/release-notes/29/#2992) · [Compose 5.6.1 发行](https://github.com/docker/compose/releases/tag/v5.6.1) |

工作流记录中的 Gitea、PostgreSQL、Runner 和 job 镜像在工具链、制品和受控模板三个切片的实际 Digest 一致。OrbStack 配置固定 Gitea 与 PostgreSQL 的 index，`linux/arm64` 子 manifest 与 UTM 运行记录相同。发行候选变更仍按上游版本维护流程评估。 [原始 index 快照](2026-11-01-m0-s01-sources.json) · [上游升级规则](../governance/upstream-and-licensing.md#来源与升级)

## amd64 固定输入的静态核对

从官方 Gitea Registry 和 Docker Hub 读取已固定 index、`linux/amd64` 子 manifest 与 config 元数据。复算响应 SHA-256 并核对平台。Gitea 官方 Registry 的首次读取返回 403，随后从官方 Registry 读回 index，从 Docker Hub 读取同一 Digest 的子 manifest 和 config 并复算。没有下载镜像层。以下均为 SHA-256，压缩层字节数来自 manifest 声明。 [平台来源快照](2026-11-01-m0-s01-sources.json) · [job 镜像来源](../../tests/contracts/gitea-upstream/compat/runner-runbook.md#固定输入与待回填项) · [BuildKit 0.35.1](https://github.com/moby/buildkit/releases/tag/v0.35.1)

| 镜像 | `linux/amd64` 子 manifest | config | 压缩层字节 |
| --- | --- | --- | ---: |
| `gitea/gitea` `28.2.0-rootless` | `dbfe22e3478e391f0b3bd2eac8df024657aa3c52da2af23ea77530e73caf5f7d` | `59da66858680ede18c275c2f1d656ebdcdc4ce6600dab94e4e14263bf181e317` | 68,093,846 |
| `library/postgres` `18.6-bookworm` | `41a369edc91d9bdd7a58be6bc71ea0f8f7a3f49e82818a9f0829021ea7840b7c` | `dc3f873bf9f13956c6821197edd8e0224b93086f3312830faf5d76699d43710b` | 157,269,181 |
| `gitea/runner` `5.2.4` | `7ca211c42399fc372f18d46940ac9f3876ff5f506e5f920378f0b864740e0f8b` | `5144f99fb6d4336b85cb9e78b30039a3212110f830b00a7496ff48d420507aef` | 18,152,956 |
| `gitea/runner-images` `ubuntu-24.04` | `2ab47e089354b21919f911cb1d5d633f9ff8e68cc270d5e2abc0c91af32f927a` | `5b1ce525331ef84acdd412e2150ac0274ddfffb2e1051c218dab1b3c24bab1c0` | 582,964,476 |
| `moby/buildkit` `v0.35.1` | `7583a0667093d941826bcd1d2878d6a360dfd08a82c93e6d6a6f6cce78801e12` | `d0ff8587a88d8adf2744704927bc567a23f4e8a1f4e732b579d673623a8a0fb2` | 113,878,293 |

首批工具链用前四个镜像。压缩层声明合计 826,480,459 字节，另计工具链、系统与 HTTPS 元数据开销。BuildKit 保留为构建单项的候选输入。当前 Mac 为 arm64，三个 Docker context 均为本机 Unix socket，OrbStack 本轮读回为 `linux/arm64`，Engine `29.8.2`。在当前已配置目标中未找到独享的原生 amd64 daemon。

## 收口顺序

1. 获准的独享原生 Linux amd64 到位后，先执行一条原样 `m0-toolchain.yml`。记录 daemon 和 job 平台、固定镜像、普通写者回执、完整 SHA、独立读者的 run / attempt / job 和三个工具版本。该用例无 Registry 写凭据或 job Docker daemon 接入。 [Runner 操作单](../../tests/contracts/gitea-upstream/compat/runner-runbook.md#固定输入与待回填项)
2. 镜像原件显式选用 `docker-container`，需能通过 Docker daemon 创建 BuildKit 容器。现有受控 job 没有此访问权。保留原件及其待验状态，先评审独享构建执行边界。若选择复用受限 rootless BuildKit worker，按独立适配样例记录改动和真实结果。 [镜像原件](../../tests/contracts/gitea-upstream/compat/image.yml) · [Docker container driver](https://docs.docker.com/build/builders/drivers/docker-container/) · [arm64 已测独立构建器](2026-11-24-m0-arm64-image-release.md)
3. GitHub REST 继续以固定 API 版本 `2026-03-10` 和 gh `2.96.0` 为对照输入。普通写者和撤权实测待独立身份与获准仓库。原生 amd64、普通角色、受控 fork 和首批支持冻结的验收分别记录。具备证据或明确批准的范围决定后，按唯一 M0 出口复核。 [首批样例](../../tests/contracts/gitea-upstream/compat/README.md) · [角色取证条件](2026-11-17-m0-rest-evidence-review.md) · [M0 出口](../planning/acceptance.md#m0-exit)
