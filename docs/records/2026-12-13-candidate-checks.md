# 2026-12-13 候选工作流本地验证

基于 `d62c3c3` 的工作区修改。[PR Checks](../../.github/workflows/pr-checks.yml) 保留 `Candidate Quality` 名称，新增 Go 测试与 Web 构建两项依赖。此前[托管验收](2026-11-24-candidate-quality.md)只对应当时的工作流。

- macOS arm64，Go 1.26.3、Node 24.16.0、npm 11.13。临时源码副本使用独立的 Go 与 npm 缓存。按 `go.sum` 下载并校验模块，在 `apps/web` 按现有锁文件执行 `npm ci --no-audit --no-fund`。`go test -mod=readonly ./...` 与 `npm run build` 均通过。
- 分别给 `cmd/radishforge` 增加类型错误的测试文件，给 `apps/web/src` 增加赋值类型错误。前者编译失败，后者报 `TS2322`。移除故障文件后两项复跑通过。模块与 Web 清单、锁文件逐字节不变。
- 本地治理和 83 项 Python 测试通过。解析 YAML 并单独执行聚合步骤。四项全成功放行，逐项替换为失败、取消、跳过或空结果的 16 个用例均拒绝。
- 没有触发 GitHub Actions、修改 Ruleset、提供真实上游凭据或配置测试数据库。尚待托管环境确认新增任务及聚合结果。浏览器、数据库和真实上游证据另按[验证分层](../development/validation.md)核对。
