---
maintenance: frozen
---

# 2026-12-30 · M1-04 单分支事件恢复验收

**单仓库单分支的 EVENT-01 通过。** 本次补齐末次失败后重查期间的状态证据。[任务](../planning/tasks.md) · [验收矩阵](../planning/acceptance.md) · [操作入口](../development/validation.md#事件与对账)

## 候选与执行

- 本机 macOS arm64，Go 1.26.3，`dev` 候选 `6771e03`。执行 `git diff --exit-code 9b1dafa..HEAD -- internal/events migrations go.mod go.sum` 无差异。保留 `0069439` 修复与 `9b1dafa` 新增断言。
- OrbStack Linux arm64，缓存的 PostgreSQL 18.6 镜像 ID 为 `sha256:5c4783a8cc3f0074912164f94dfa1be4e043438f0f707cf968d7af9a0d31a2c8`。专属实例限 1 核、512 MiB，数据目录用 256 MiB 临时内存盘。
- `rf_events_test` 由独立迁移角色执行 `migrate apply` 和 `migrate verify`。受限角色可读 10 条账本记录，无 schema 创建权限，按[事件授权](../deployment/strategy.md#启用-gitea-事件与对账)访问三张表。两个角色分别用受限连接文件。
- `go test -mod=readonly -race -count=1 -v ./internal/events` 通过。下列[数据库测试](../../internal/events/store_test.go)均实际执行，无跳过。另有 11 项请求校验与 5 项本地 TLS 替身测试通过。

## 隔离库结果

| 测试 | 实际结果 |
| --- | --- |
| `TestEventQueuePostgres` | 投递冲突、并发去重、租约接管、迟到写回拒绝、有界重试和保留上次成功观测均通过 |
| `TestRescanAtAttemptLimitPostgres/upstream_http_404` | 第四次领取期间确认新投递，注入读取失败后只产生一项新工作，旧任务保留读取失败原因 |
| `TestRescanAtAttemptLimitPostgres/lease_expired` | 同一时点确认新投递后令租约到期，新工作可领取，旧任务保留租约到期原因 |

两条恢复路径都拒绝了旧领取者的成功写回。重查期间，状态同时显示带完成时间的旧失败任务和带租约的新运行任务。新任务首次尝试成功后，当前错误与活动租约清空，观测更新。新旧任务 ID 均未变化，旧任务仍为四次尝试，原完成时间与失败原因保留。恢复期间重放同一投递，完成后没有额外任务可领取。

## 上游证据与边界

[12 月 7 日](2026-12-07-m1-gitea-event-reconciliation.md)实测原生推送、漏投补查及独立只读身份撤权与恢复。[12 月 21 日](2026-12-21-m1-event-review.md)覆盖 Gitea 28.2.0 原生投递、错误签名、事务提交后应答、乱序、重复、冲突及处理中断后的租约接管。结合本次隔离库结果，单分支对账任务可按 EVENT-01 判定完成。

本次没有运行 Gitea 或 Runner。两种末次失败与新投递叠加的情形仅在自有库注入。构建、发布和部署各自验证终态，M1 晋级另评。

## 清理

测试结束后独立读回三张事件表均为零行。与[授权停用回归](2026-12-30-m1-access-review.md)共用本轮专属实例，按库和角色隔离。核对实例 ID 与标签后停止并自动移除容器，临时内存盘随之释放，未创建持久卷或专用网络。回环端口 32768 拒绝连接，连接文件已清理，保留原有镜像。
