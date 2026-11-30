# 2026-11-30 M1-01 自有 PostgreSQL 与独立迁移

以本地 `dev` 的 `2fc2914` 为基线。实现 `radishforge migrate apply`、`radishforge migrate verify` 与 `GET /api/v1/ready`。迁移 SQL 和校验和同事务提交，服务端按当前连接和迁移账本只读判断就绪。当前数据库事实仅为迁移账本。 [运行命令](../../README.md#接入自有-postgresql) · [数据库初始化](../deployment/strategy.md#自有数据库初始化) · [自有 OpenAPI](../../api/openapi.json)

Go `1.26.3 darwin/arm64`，驱动 `pgx v5.10.0`。在现有 OrbStack Engine `29.8.2 linux/arm64` 使用已缓存 PostgreSQL `18.6` 镜像，固定 index `sha256:5c4783a8cc3f0074912164f94dfa1be4e043438f0f707cf968d7af9a0d31a2c8`。专用网络和容器，1 核、512 MiB 内存，数据目录为 256 MiB tmpfs，只发布到临时回环端口。使用合成数据库和迁移、API 两个独立角色。 [镜像来源](2026-11-01-m0-s01-sources.json) · [驱动与许可](../governance/upstream-and-licensing.md#许可)

| 验证 | 结果 |
| --- | --- |
| 初始库与角色隔离 | 初始 `migrate verify` 报待迁移，API 启动后存活 200、就绪 503，schema 仍不存在。API 角色执行 `migrate apply` 因缺建 schema 权限而失败。 |
| DDL 失败 | 仅在合成库安装临时事件触发器，在 `CREATE SCHEMA` 之后拦下 `CREATE TABLE`。迁移失败，独立读回 schema 和账本均未出现，移除触发器后继续。 |
| 并发与重复执行 | 观察两个迁移进程同时等待同一 advisory lock。释放后两者成功退出，账本只有一行，重复执行后文件名、摘要及应用时间一致。`0001_schema.sql` 摘要为 `4aac3897353319bda4a5fc2d97cda32fc85560297d2effb7180a4478a3429fea`。 |
| 只读核验与摘要漂移 | API 角色仅获 schema `USAGE` 和账本 `SELECT` 后，`verify` 与就绪探针通过。合成账本摘要改动后，`apply` 和 `verify` 都报校验和不符，就绪返回 503，读取确认错误摘要未被覆盖。用夹具恢复已知原摘要后就绪回到 200。 |
| 断连与清理 | 停止本批 PostgreSQL 后，就绪返回 503，存活保持 200。容器、任务网络、回环端口和合成凭据均已清理并回读。 |

首轮夹具在 `docker stop` 返回后立即检查容器列表，遇到 `--rm` 的异步删除窗口。确认首轮资源已消失后，在新批按容器归属限时读回，完整通过，包括实际断连。Go 单元测试、`go vet`、依赖校验、治理检查与 74 项 Python 测试通过。前端、TLS 配置实连和安装升级仍按对应阶段验收。 [BASE-02](../planning/acceptance.md)
