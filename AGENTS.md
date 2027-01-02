# RadishForge 协作约定

本文件与 [RadishIntelligence/.github `agent-policy/v1`](https://github.com/RadishIntelligence/.github/tree/main/agent-policy/v1) 对齐，且**单仓完全自包含**（单仓会话启动时无需跨仓读取外部文件）。本文仅保留启动即生效的长期边界与路由，详细执行矩阵见[协作](docs/governance/collaboration.md)，阶段状态与专题细节按路由读取。

## 称呼、语言与基本原则

- 对话开场与结束总结称呼项目所有者为 `萝卜SAMA`。
- 默认使用简体中文讨论与撰写文档；代码、命令、路径、配置键、类型名、协议字段与外部项目名保留原文，新增文件名与稳定标识优先英文。
- `docs/` 是正式文档源，当前阶段、下一步与停止线以 [current](docs/status/current.md) 为准。
- 只读当前任务所需最小文档链，不默认展开 `docs/records/` 或无关兄弟项目；兄弟项目默认只读。
- 严格区分静态检查、本地测试、真实上游集成与目标平台验收；文档、实现与自动检查不一致时先判断过期方并统一修正，不靠放宽检查或增加兜底掩盖漂移。
- 以当前任务明确要求为准；触及架构、安全、依赖或运行时边界时，仍须先说明影响并确认范围。

## 任务文档路由

| 任务 | 优先读取 |
| --- | --- |
| 当前阶段、下一步 | [current](docs/status/current.md) |
| 产品范围 | [产品规划](docs/product-plan.md) |
| 架构与数据 | [总体架构](docs/architecture/overview.md)、[领域模型](docs/architecture/domain-model.md) |
| OIDC 与权限 | [身份与访问](docs/architecture/identity-access.md) |
| Issue 与页面 | [工作台](docs/architecture/workbench-and-issues.md) |
| Actions / API 兼容 | [GitHub 兼容](docs/architecture/github-compatibility.md) |
| 镜像、发布、部署 | [交付链路](docs/architecture/delivery-flow.md)、[部署](docs/deployment/strategy.md) |
| 开发与验证 | [原则](docs/development/principles.md)、[验证](docs/development/validation.md) |
| 授权、工作区与交接 | [协作](docs/governance/collaboration.md) |
| Git、PR、Rulesets 与 CI | [仓库治理](docs/governance/repository-governance.md)、[Rulesets](docs/governance/rulesets.md)、[本地检查](scripts/README.md) |
| 安全报告与协作行为 | [安全策略](SECURITY.md)、[行为约定](CODE_OF_CONDUCT.md) |
| 文档分层与入口维护 | [文档治理](docs/governance/documentation.md) |
| 文档编写标准、元数据与 A/B/C 同步 | [文档编写标准](docs/STANDARDS.md) |
| 上游、许可、版本 | [上游](docs/governance/upstream-and-licensing.md)、[版本](docs/governance/versioning.md) |
| 任务与验收 | [任务](docs/planning/tasks.md)、[验收](docs/planning/acceptance.md) |

## 协作与推进规则

- 开工前检查 `git status`、暂存区与未跟踪文件，区分本轮改动、用户改动与并行改动，不用 `reset` / 清理制造干净起点。
- **项目生命周期口径**：以 [current](docs/status/current.md) frontmatter 的 `projectLifecycle` 为准（`active` 持续迭代、`maintenance` 观察维护且不停止迭代、`paused` 外部阻塞暂缓、`frozen` 整仓只读）。**仅 `frozen` 锁定整仓只读**；`maintenance` / `paused` 期间仓库治理、文档维护、缺陷修复与所有者安排的新功能照常推进，且**不得因发布正式版或阶段收口自行切换生命周期**。
- 两级方案确认：需求明确且不触及架构、契约、安全、依赖或硬件/许可边界时直接实施。
- 仅在只读任务、存在实质歧义或触及高风险边界时，先完成独立只读查证，再一次性集中列出方案与待确认项。
- 遇到无法确定、需要项目所有者决策的事项时，提出问题的同时须附带推荐方案或建议及简短理由。
- 优先根因修复，不做无关重构；自建后台资源须记录 PID、端口与停止方式，并在任务结束前清理。
- 未要求提交时只交付本地差异与验证结果，不自动 commit；用户可一次授权整条“精确提交 → 推 `dev` → PR → 合入 `master` → 快进回流 `dev`”原子流。
- 默认不把 push、PR 或部署作为下一步建议，也不反复追问。

## 子代理调度

- 默认由主代理独立完成任务；仅当存在边界清晰、低耦合、可并行或适合独立验证的子问题时，才派发子代理。任务难度本身不是增派子代理的理由，难而耦合紧密的工作由主代理亲自推进。
- 每个子代理只承担一个明确的交付物，派发时说明目标、范围、输出格式和停止条件；需要写文件时，各子代理的写入范围不得重叠。
- 控制规模：简单任务不派；一般任务允许派 1～2 个；确有多个独立子问题时再并行派发 3～4 个，单轮任务最大并发不超过 5 个，如需更大并发可向用户申请增派；非用户明确要求不做多层嵌套。
- 子代理只回传结论、关键证据（文件路径与行号、命令或测试结果）、不确定性和未完成项；不回传原始日志、大段代码和探路过程。
- 主代理负责汇总、决策、写回和最终验收；子代理的结论须核对关键证据后方可采信。

## 操作与授权边界

### 可直接执行

- 任务范围内的文件读写、只读 Git 检查与代码检索。
- 无外网依赖的本地治理检查、离线单元测试、构建与静态分析。

### 须事前说明并取得当次授权

历史执行记录不延续授权，以下操作均须获得当前任务明确许可：

- 安装、升级或移除依赖、变更 lockfile，以及下载镜像或大文件。
- 启动长驻服务、Docker、VM 或交互进程，以及跨项目写入与破坏性操作。
- Git 初始化、远端创建、push、PR、合并、tag、Release、发布、部署及修改远端 Rulesets / 设置 / Secrets。

### P0 不可逾越红线

- 严禁修改全局 Git、系统、证书或密钥链配置来规避项目问题。
- 严禁对仓库根、用户目录或宽泛 glob 执行递归删除，只清理本任务明确路径。
- 严禁凭据、私钥、恢复码与真实客户数据进入命令、日志、截图、源码或提交；验证一律使用合成或隔离数据。
- 严禁未经当次授权自动 `git commit`、推远端，或对共享历史执行 `reset` / `rebase` / `force push`。

## 本项目长期边界与领域红线

- **技术形态与底座**：采用 Go + TypeScript + React，先模块化单体按需扩展；Gitea 为独立底座，不直接读写其数据库，不依赖内部 Go 包或私有前端接口。
- **权威数据边界**：Git、Issue、PR、Actions、Packages、Release 的权威数据归底座；自有数据库仅保存业务关联与明确自有事实。
- **身份与授权隔离**：OIDC 身份认证与资源授权分离，不按同名或同邮箱自动合并账号；上游权限撤销不能被服务账号绕过。
- **GitHub 兼容口径**：按精确版本与真实行为验收，不把静默忽略的权限、环境或输入字段当成兼容成功。
- **事件与幂等语义**：事件与命令显式处理重复、乱序、丢失、超时与未知结果，不盲重试写操作，不返回假成功。
- **交付建模**：发布、部署与数据库迁移分别建模；固定源码 SHA 与制品 Digest，失败停止线必须可观察。
- **代码与测试边界**：遵循[原则](docs/development/principles.md)与[验证](docs/development/validation.md)，拒绝占位实现与吞错，不靠删断言或放宽门槛通过检查。

## Git、验证与高频命令

- `dev` 是日常开发与集成分支，串行任务直接在 `dev` 开发与提交，不自动创建临时分支或 worktree；确需隔离或并行时统一使用 `agent/<topic>`。
- `master` 仅经 PR 合入（允许 merge / rebase，禁用 squash），合入后须先回流 `dev`。
- 遵循 Conventional Commits，使用当前用户 Git 身份（不附 AI 署名）；自有文本编码/换行（UTF-8 无 BOM / LF / 末尾换行）、链接、根入口预算与本地 Rulesets 模板状态由 `python3 scripts/check-repo.py` 校验（远端 Rulesets 生效状态以实测为准），单文件篇幅与代码规范见[原则](docs/development/principles.md)。
- 模块、上下游、阶段或验收证据变化时同批更新[架构与进度图](docs/architecture/architecture-map.html)，每周收工按[同步约定](docs/governance/documentation.md#架构与进度图同步)复核。
- 单文件源码与文档体量由共享门禁 `.radish-size/check.sh`（`.radish-size/policy.tsv`）在 Git 钩子与 CI 强制约束（行数、UTF-8 字节数、最长单行与非空行平均字节数四维硬上限；存量超标文件只许缩小或持平，禁止压成长行规避）；目录结构与命名约定由 `.radish-layout/check.sh`（`.radish-layout/policy.tsv`）同步校验。

```bash
python3 scripts/check-repo.py                        # 仓库治理、链接与架构图检查
python3 -B -m unittest discover -s scripts/tests -v  # 治理与 M0 离线契约单测
go test -mod=readonly ./...                          # Go 服务端测试
npm --prefix apps/web run build                      # Web 类型检查与构建
```

## 入口文件维护

- 仅收录跨任务、跨阶段且须读取专题前生效的长期约束；阶段状态、命令清单与历史证据归 `docs/`。
- `CLAUDE.md` 固定为指向本文件的精确 3 行 `@AGENTS.md` 指针，更新入口时只编辑 `AGENTS.md`。
- 本文件硬上限为 **300 行 / 20 KB**；改动后须运行 `python3 scripts/check-repo.py` 复核。
