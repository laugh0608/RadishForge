# 2026-12-07 M1-04 Gitea 事件与对账

基线为本地 `dev` 的 `ad0d302`。实现范围为一个已登记 Gitea 仓库分支的原生 JSON 推送。合法投递经原始正文 HMAC 验证后，在同一 PostgreSQL 事务写入摘要与队列。对账用独立只读用户查询当前分支，接收的推送 SHA 只作为原始通知的一部分。 [接收和队列合同](../architecture/overview.md#首个事件与对账切片) · [部署入口](../deployment/strategy.md#启用-gitea-事件与对账)

## 固定版集成

OrbStack Linux arm64 使用缓存的 Gitea rootless 28.2.0 `sha256:94807314454f6525994a3b76286ba12bc7e7f8cd14f61d9e67431767f8103306`、PostgreSQL 18.6 `sha256:5c4783a8cc3f0074912164f94dfa1be4e043438f0f707cf968d7af9a0d31a2c8` 和 Go 1.26.3 编译的 Linux arm64 临时接收器。仓库写者与只读协作者均为合成普通账号。接收器使用独立的 `read:repository` Token，私有 Gitea API 通过任务 CA 验证。只读 Token 对写入 Issue 的请求返回 403。

| 场景 | 实际结果 |
| --- | --- |
| 原生推送 | 真正的 Git HTTP push 触发 Gitea Webhook。隔离 PostgreSQL 读回新增投递回执，部署 CLI 读回实际分支 SHA。 |
| 乱序和重复 | 补发合法签名的旧 SHA 通知，精确重放返回 `duplicate`，同一 UUID 的不同摘要返回 409，修改正文后的错误签名返回 401。实际 SHA 以对账读取为准。 |
| 漏投递 | 停用仓库 Webhook 后继续 Git push，回执数保持原值。15 秒夹具周期内的后续查询恢复了最新分支状态。 |
| 服务重启 | 接收器停止时通过部署 CLI 排队。PostgreSQL 中任务仍待执行，服务重启后领取并成功对账。 |
| 实际撤权 | 移除普通协作者后任务在四次尝试后进入失败，CLI 保留最后成功 SHA 和错误状态。恢复仓库只读权限后，新一轮查询成功。 |

早期夹具曾使用已迁移的 `[webhook].ALLOWED_HOST_LIST` 配置项。修正至 `[security]` 后，原生测试投递还确认私网 DNS 目标需要明确允许其 IP。最终夹具使用独立网络的固定接收地址，并只允许该 IP；Go 接收逻辑无需为夹具放宽。 [Gitea 原生 Webhook](https://docs.gitea.com/usage/repository/webhooks/)

## 故障与回归

隔离 PostgreSQL 验证并发投递只产生一份回执和一个活动任务，租约到期后可换版本接管，迟到结果不能覆盖当前版本，处理期间的新投递触发重查并丢弃本轮成功观测。还验证了重试退避、最后一次租约耗尽和失败历史。真实库升级从 `ad0d302` 的五条迁移开始，应用 `0006` 后保留既有组件关联，事件表初始为空。

Go 竞态检查、`go vet`、仓库治理、74 项 Python 测试、前端 OpenAPI 生成及构建均通过。三批隔离环境的容器、网络和卷均已读回归零，回环端口释放，临时凭据、仓库夹具及缓存已清理。M1-04 改动保存在本地工作区。构建、发布、部署等消费者及对外 GitHub 兼容 Webhook 继续在各自阶段验收。 [定向验证入口](../development/validation.md) · [当前进度](../status/current.md)
