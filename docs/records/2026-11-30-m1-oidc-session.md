# 2026-11-30 M1-02 OIDC 登录与工作台会话

以本地 `dev` 的 `286d2b2` 为基线，完成 M1-02 的首段。React 通过生成客户端读取会话状态，浏览器以同源表单启动登录和退出。Go 使用 Authorization Code + PKCE S256、一次性回调事务和服务端会话。身份使用 `issuer + sub`，发行方 Token 在校验后丢弃。 [登录合同](../architecture/identity-access.md#oidc-配置与会话合同) · [迁移](../../migrations/0002_identity_sessions.sql) · [自有 OpenAPI](../../api/openapi.json)

在本机 Chrome `158.0.8127.38`、Go `1.26.3 darwin/arm64` 和隔离 PostgreSQL `18.6` 验证。PostgreSQL 复用 OrbStack `linux/arm64` 的固定镜像，限 1 核、512 MiB 和 256 MiB tmpfs。Go、Vite、合成 HTTPS 发行方和数据库均使用本批回环端口。Go 进程使用配置的任务 CA 验证发行方，独立 Chrome 会话仅固定合成发行方证书的公钥摘要，系统信任保持原状。工作台与发行方使用不同主机名。 [数据库组合](2026-11-30-m1-postgres-migrations.md)

| 场景 | 实际结果 |
| --- | --- |
| 登录与续接 | Chrome 从工作台前往合成 HTTPS 发行方，在确认后返回精确回调。PostgreSQL 形成一条该测试身份的会话，页面显示退出入口。1280 和 320 像素下均无横向溢出。 |
| 会话边界 | 浏览器 Cookie 为 Secure、HttpOnly、SameSite=Lax、无 Domain、Path `/`。工作台 Cookie 未出现在发行方 origin，JavaScript 可见 Cookie 和本地存储均未读到会话值或合成 Access Token。工作台退出后 Cookie 消失，`/api/v1/auth/session` 为未认证，独立查库确认对应会话为零。 |
| 事务与身份负例 | 真 TLS 合成发行方和隔离 PostgreSQL 的集成测试拒绝错误发起 origin、缺浏览器绑定、HEAD 回调、重复 state、已消费或过期的登录，以及错误 nonce、issuer、audience、签名、过期 ID Token 和缺少必要 `azp`。发行方 503 与身份拒绝分别返回不同状态。 |
| 轮换与撤销 | 成功再次登录后旧 Cookie 失效；无 Origin 的退出被拒；同源退出撤销本地会话。由夹具所有者设置空闲期限后，API 角色不能继续使用过期会话。 |

首次浏览器预检被 Vite 字符串形式代理改写 `Host` 拦截。将代理设为保留原始 `Host` 后完成浏览器验证，服务端继续校验工作台原始 Host 和 Origin。过期场景由夹具所有者修改期限，应用角色只获得会话所需权限。Go 与前端构建、定向测试和仓库治理通过，测试进程、回环端口、容器、网络、浏览器会话及临时凭据已清理。 [Vite 代理配置](../../apps/web/vite.config.js)

本次证据覆盖合成标准 OIDC 发行方的工作台会话。Radish 联测、真实 Gitea 账号绑定、多发行方对照与上游 Token 加密和撤销继续按 IAM-01 / IAM-02 推进。 [验收矩阵](../planning/acceptance.md) · [当前状态](../status/current.md)
