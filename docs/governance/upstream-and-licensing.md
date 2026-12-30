---
maintenance: normative
---

# 上游维护与许可边界

## 集成原则

首选 Gitea 作为独立服务，React / Go 扩展通过公开 API、OAuth/OIDC、Webhook、Git 与 OCI 协议连接。首版零核心补丁是工程目标，不承诺所有未来需求无需修改底座。

扩展顺序：配置 → 官方自定义入口 → 公开 API / Webhook → 上游贡献 → 有必要且经评估的小补丁。不得直接读写底座数据库、调用其私有前端接口或把 Gitea 内部 Go 模块嵌入自有业务服务。

品牌层限制在自定义 Logo、语义主题与导航入口，避免覆盖整页模板、注入 DOM 操作或 iframe 包装整个产品。

## 来源与升级

按[首批组合与支持边界](../planning/m0-s01-baseline.md#首批组合与支持边界)复现。M0 分别核对 Gitea 和 Runner 的发行、完整提交、镜像 index 与平台 Digest，并记录 OpenAPI 摘要、许可和各平台已验证的行为。[M0 复评](../records/2026-12-30-stage-review.md)冻结开发范围，发行支持与分发许可按实际交付物另验。

- **初始来源**。2026-10-29 仅静态参考 Gitea v28.2.0，当时尚未选定 Runner。2026-11-01 的[来源快照](../records/2026-11-01-m0-s01-sources.json)记录首个候选组合，未验签镜像来源证明。
- **本机协议**。OrbStack arm64 按固定 Digest 验证 Gitea 与 PostgreSQL。[首轮本机取证](../records/2026-11-01-m0-local-validation.md)未启动 Runner，未升级宿主工具。
- **工作流**。UTM arm64 专用 VM 上的 Gitea 28.2.0 与 Runner 5.2.4 已运行[私有工具链工作流](../records/2026-11-24-m0-runner-arm64.md)。[托管原生 x64 对照](../records/2026-12-07-m0-x64-log-readback-run.md)中检出和 `setup-go` 成功，`setup-node` 失败，最终版本断言跳过。

根许可只覆盖对应来源的声明。发行时按 [M6-04 / LIC-01](../planning/acceptance.md)核对实际交付包中的镜像、依赖、Action 和其他第三方内容。

RadishForge 自有源码与上游运行镜像分离维护，不复制整个上游仓库。若未来确需补丁，再建立单独的底座维护分支或仓库，保留原始历史、上游 remote、补丁目的、测试、负责人和退出条件。

升级独立于普通业务提交：阅读变更 → 比较接口 → 隔离恢复副本 → 执行契约与完整交付回归 → 验证迁移与恢复 → 记录兼容组合 → 获授权后发行和部署。不能只更新镜像标签后宣称兼容。

## 许可

Gitea v28.2.0 根许可为 MIT；Forgejo 官方说明 v9 及以后为 GPLv3+。第三方依赖、镜像、主题、图标与 Action 另有来源，不能凭根许可免除核查。

自有 Go 服务使用 `github.com/jackc/pgx/v5` `v5.10.0` 连接 PostgreSQL，许可为 Jack Christensen 的 MIT 条款。运行时同源的 `pgpassfile`、`pgservicefile` 和 `puddle/v2` 采用 MIT，`golang.org/x/sync` 和 `golang.org/x/text` 采用 Go Authors 的 BSD-3-Clause。版本和校验和分别在 [go.mod](../../go.mod) 与 [go.sum](../../go.sum) 固定。迁移使用自有 SQL 与 PostgreSQL 事务。 [pgx 发行](https://github.com/jackc/pgx/releases/tag/v5.10.0) · [pgx 许可](https://github.com/jackc/pgx/blob/v5.10.0/LICENSE)

OIDC 验证使用 CoreOS `go-oidc/v3` `v3.21.0`（Apache-2.0）和 Go Authors `golang.org/x/oauth2` `v0.36.0`（BSD-3-Clause）。JOSE 传递依赖为 `go-jose/v4` `v4.1.4`（Apache-2.0）。版本和校验和由 Go 模块文件固定。 [go-oidc](https://github.com/coreos/go-oidc/releases/tag/v3.21.0) · [x/oauth2](https://go.googlesource.com/oauth2/+/refs/tags/v0.36.0) · [go-jose](https://github.com/go-jose/go-jose/releases/tag/v4.1.4)

工作台使用 React / React DOM `19.3.1`（React 团队，MIT），Vite `8.3.8`（Vite 团队，MIT），TypeScript `6.0.3`（Microsoft，Apache-2.0）和 Hey API OpenAPI TypeScript `0.99.0`（Hey API，MIT）。生成器的 YAML 解析传递依赖固定为 js-yaml `4.3.2`（nodeca，MIT）。分发核对按实际前端包和依赖进行，版本、许可元数据及完整性摘要见 [前端锁文件](../../apps/web/package-lock.json)。 [React](https://github.com/facebook/react/releases/tag/v19.3.1) · [Vite](https://github.com/vitejs/vite/releases/tag/v8.3.8) · [TypeScript](https://github.com/microsoft/TypeScript) · [Hey API](https://github.com/hey-api/hey-api/releases/tag/2026-06-22) · [js-yaml 修复版](https://github.com/nodeca/js-yaml/releases/tag/4.3.2)

本项目原创软件、配置、测试工具和文档采用 [RadishForge Source-Available License 1.0](../../LICENSE)。个人与组织可研究、评估、私有修改并为自己的项目内部使用或自托管。再分发、公共代码托管以及对外提供托管或代运营服务须另获书面授权。

若未来分发修改的 Forgejo，须按实际分发组合履行适用的 GPL 义务，包括提供对应源码。

固定保留上游声明、第三方清单及构建来源；自有内容与上游资产分别说明。正式发行前核对实际源码包、前端包、镜像和 Action 镜像，商标不随代码许可自动转移。

依据见[来源核查](../references/source-review.md)。
