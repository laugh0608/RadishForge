# 2026-11-30 M1-01 Go HTTP 服务基础

以本地 `dev` 的 `9f78402` 为基线。按所有者要求，外部环境补证等待期间先交付 M1-01 独立工程切片。M0 正式晋级仍按原出口审查。 [推进顺序](../planning/roadmap.md#外部取证等待期间的开发) · [阶段出口](../planning/acceptance.md#m0-exit)

首个自有命令为 `radishforge serve`。默认监听 `127.0.0.1:8080`，可通过 `RADISHFORGE_HTTP_ADDR` 提供显式 IP 和端口。错误配置在监听前返回失败。`GET /api/v1/health` 报告 HTTP 进程存活，随服务入口入库的 OpenAPI 描述响应体和缓存语义。模块最低 Go `1.26.0`，本机实测使用 `1.26.3 darwin/arm64`。应用工具链组合仍按 M1 集成验收。 [本地运行](../../README.md#本地运行-go-服务) · [自有 OpenAPI](../../api/openapi.json) · [工具链候选](../planning/m0-s01-baseline.md#首批组合与支持边界)

| 验证 | 实际结果 |
| --- | --- |
| Go 单元与静态检查 | `go test -count=1 ./...`、`go vet ./...` 与格式检查通过。覆盖监听配置、非法命令、健康响应、未知路由与错误方法。 |
| OpenAPI | 按官方 OpenAPI 3.1 元 schema 验证文档，响应 schema 验证通过。实际 `GET` 返回 200、`Content-Type: application/json`、`Cache-Control: no-store`，正文与契约相符。 [官方元 schema](https://spec.openapis.org/oas/3.1/schema/2022-10-07) |
| 本机进程 | 在本批临时回环端口用实际二进制验证 `HEAD` 无响应体、`POST` 返回 405、未知路径返回 404。无效配置和监听冲突均退出 1，正常 `SIGTERM` 退出 0，端口已复查释放。 |
| Linux amd64 构建 | 使用 `GOOS=linux GOARCH=amd64 CGO_ENABLED=0` 交叉编译，产物回读为 x86-64 ELF。本次进程实测平台为 `darwin/arm64`。 |
| 仓库回归 | 仓库治理检查和既有 74 项 Python 测试通过。 |

Go 构建只使用标准库。首次构建生成二进制时，沙盒拒绝写入默认模块统计缓存。将 `GOCACHE` 和 `GOMODCACHE` 指向本批临时目录后离线复跑成功。回环验证结束后，已清理本批构建产物和缓存。

下一批接续自有 PostgreSQL、独立迁移与依赖就绪检查，然后接入由 OpenAPI 生成的 TypeScript 客户端和 React。完整 BASE-02、原生 Gitea amd64 工作流、GitHub 普通角色和 M0 阶段出口各自按原验收条件继续。 [任务清单](../planning/tasks.md) · [验收矩阵](../planning/acceptance.md)
