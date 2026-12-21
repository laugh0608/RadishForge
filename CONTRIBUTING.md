# 协作入口

先读 [AGENTS.md](AGENTS.md) 和[当前状态](docs/status/current.md)，再按任务阅读最近的专题。默认中文讨论与文档，代码和协议标识保留原文。

## 工作方式

- 清楚区分规划、实现、验证与发布；文档中存在功能不表示它已实现。
- 已明确授权且范围未变的工作直接推进；外部发布、跨项目写入等动作按实际授权执行。
- 先看[当前状态](docs/status/current.md)确认已有能力。Go 服务在 `cmd/radishforge` 与 `internal/`，Web 工作台在 `apps/web/`。安装依赖、启动服务和容器前核对本次授权。
- 日常开发在 dev，稳定晋级到 master；具体规则见[仓库治理](docs/governance/repository-governance.md)。
- 修复和功能提交说明最终行为、实际验证、未验证项及风险，不用占位测试或默认成功结果冒充验收。
- 不向公开 Issue、日志、示例和提交中写入真实 token、客户数据、私有源码或生产配置。
- 提交贡献前确认自己有权提交。引用上游或第三方材料时记录来源、版本、许可与归属。

## 文档职责

长期规则进入 governance，产品与系统设计进入 product-plan / architecture，任务状态由 [tasks](docs/planning/tasks.md) 维护，通过标准归 [acceptance](docs/planning/acceptance.md)，当前重点与停止线归 [current](docs/status/current.md)，验证结果归 records。按[分级同步](docs/STANDARDS.md)更新变化的内容和[架构与进度图](docs/governance/documentation.md#架构与进度图同步)。

## 检查与提交

按改动选用[本地检查](scripts/README.md)与[验证分层](docs/development/validation.md)。

- 文档和治理运行 `python3 -B scripts/check-repo.py`，检查器及探针逻辑运行 `python3 -B -m unittest discover -s scripts/tests -v`。
- Go 运行 `go test -mod=readonly ./...`。Web 在 `apps/web` 使用 Node 24.16.0 或更高版本，获准安装时按锁文件执行 `npm ci --no-audit --no-fund`，再执行 `npm run build`。
- [PR Checks](.github/workflows/pr-checks.yml) 将上述四项汇总到 `Candidate Quality`。数据库、真实上游和浏览器验收须单列证据。

提交使用 Conventional Commits，例如 `docs(governance): 明确主线保护启用顺序`；类型、真实 merge 例外和精确暂存要求见[仓库治理](docs/governance/repository-governance.md)。普通贡献指向 dev，阶段晋级或 hotfix 指向 master；允许 merge / rebase、禁用 squash，合入主线后先回流 dev。

使用仓库内 PR / Issue 模板，明确实际问题、证据和边界。提交的贡献按[根 LICENSE](LICENSE)第 4 节授权，另有书面约定的除外。

遵守[行为约定](CODE_OF_CONDUCT.md)，安全问题按 [SECURITY.md](SECURITY.md) 私下处理。公开贡献入口启用前必须落实本项目自己的安全报告渠道。
