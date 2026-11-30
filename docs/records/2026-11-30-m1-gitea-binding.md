# 2026-11-30 M1-02 显式 Gitea 账号绑定

以本地 `dev` 的 `4bd50b4` 为基线，验证随后的工作区改动。收工时 Go、React、OpenAPI 绑定操作与 `migrations/0003_gitea_bindings.sql` 仍待提交。Go 将固定身份用途的 Gitea OAuth 回调转换为待确认账号。用户在工作台核对登录名和稳定 ID 后提交绑定。PostgreSQL 按工作台身份和底座实例、底座实例和上游账号分别约束唯一性。授权码交换所得 Token 当次使用后丢弃。 [绑定合同](../architecture/identity-access.md#显式-gitea-账号绑定) · [当日回顾](2026-11-30-day-review.md)

本机运行 Go `1.26.3 darwin/arm64`、Chrome `158.0.8127.38`、OrbStack `linux/arm64` 和缓存的固定镜像。

| 组件 | 版本及镜像 Digest |
| --- | --- |
| Gitea rootless | `28.2.0` · `sha256:94807314454f6525994a3b76286ba12bc7e7f8cd14f61d9e67431767f8103306` |
| PostgreSQL | `18.6` · `sha256:5c4783a8cc3f0074912164f94dfa1be4e043438f0f707cf968d7af9a0d31a2c8` |

Gitea 与自有库使用同一隔离 PostgreSQL 容器内的独立数据库和角色。自有库由迁移角色应用并校验迁移，API 使用受限角色。两个容器各限 1 核、512 MiB 和 256 MiB 数据 tmpfs，仅发布回环端口。Go 用任务 CA 验证 Gitea，独立 Chrome 会话用本次服务端证书的公钥摘要接受隔离证书。Gitea 关闭 Actions 与查询串 Token 鉴权。绑定客户端与工作台 OIDC 客户端分别注册，测试使用实际通过 Gitea 登录的普通账号和两条预置的合成工作台会话。前一切片已单独验证标准工作台 OIDC 登录。 [会话证据](2026-11-30-m1-oidc-session.md)

| 场景 | 实际结果 |
| --- | --- |
| 原生授权与明确确认 | Chrome 从工作台进入真实 Gitea 原生同意页并返回。Go 核对实际身份 scope、精确版本与当前用户。回调后界面显示登录名和稳定 ID，数据库绑定数为零，待确认事务已清除 nonce 与 verifier。用户键盘提交确认后写入一条，独立查询核对实例、发行方与真实账号 ID。 |
| 工作台会话隔离 | 匿名查询 401，跨源发起及确认 403。另一会话看不到候选，提交首个会话的确认句柄返回 409。首个会话重放同一确认、绑定后再次发起均返回 409。 |
| 重复认领与退出 | 另一会话单独完成真实 Gitea OAuth 后尝试认领同一账号，确认返回 409，原绑定仍归首个工作台身份。第二条会话退出后查询 401，候选随会话删除，首个身份的绑定保留。HEAD 回调返回 405。 |
| 浏览器交互 | Chrome 在 390×844 以键盘发起和确认，回到候选时焦点移动到绑定标题，页面无横向溢出。独立 Chrome 会话在 1280×900 重新读取已绑定状态，确认按钮已消失。 |
| PostgreSQL 回归 | 两个会话并发提交各自候选，恰有一个认领成功。覆盖旧 state 作废、跨会话消费、回调重放、确认重放以及过期候选不可见和不可确认。 |
| 授权证明负例 | 合成 TLS 发行方覆盖缺失 public-only、额外或重复 scope、inactive、版本不符、稳定 ID 不符与在线账号拒绝。成功路径还覆盖大于 JavaScript 安全整数的上游用户 ID。 |

实测中 Gitea 开启 `REQUIRE_SIGNIN_VIEW` 时，匿名 `GET /api/v1/version` 返回 403。改为通过完整 scope 校验后携带同一身份 Bearer 查询版本，固定版和当前用户验证成功。首次夹具 TLS 配置缺少 Authority Key Identifier，由 Python TLS 验证拒绝。为任务证书补齐证书扩展后重跑通过。

Go 测试通过，包含隔离 PostgreSQL 上的工作台 OIDC 回归与绑定并发回归。OpenAPI 重新生成客户端，TypeScript 和 Vite 构建通过。容器、卷、网络、回环服务、独立浏览器及本批临时凭据已清理。Radish 发行方联测、独立资源授权、凭据加密及停用和撤销仍待推进。 [定向验证入口](../development/validation.md) · [当前状态](../status/current.md)
