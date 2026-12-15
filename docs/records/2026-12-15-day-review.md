# 2026-12-15 提交回顾与收工交接

按北京时间核对当天所有可见 Git 引用。收工文档前共有一笔主线合并和五笔功能提交。主线基线为 `848964d`，本地 dev 的功能基线为 `3196b89`。五笔功能提交没有进入 PR #3 的托管检查。

## 当天提交

| 提交 | 代码与实际证据 |
| --- | --- |
| `848964d` | [PR #3](https://github.com/laugh0608/RadishForge/pull/3) 合入 master，两个父提交为 `dd88e4b` 和 `eb26128`。合并文件树与原 dev 一致。四项托管检查及汇总通过，合并后已快进回流并推送 dev。 [主线基线](2026-12-15-m2-issue-state.md#主线基线) |
| `163d2a5` | 拆分 OpenAPI 路径并保留统一生成入口。关闭与重开按稳定 Issue ID 和明确状态执行，已有目标状态跳过写入，失败后只读核对。M2-01 范围通过。 [状态与开工评估](2026-12-15-m2-issue-state.md) |
| `3e6aa23` | 标签与负责人按目录和已读修订单项增删，写后比较整个集合。覆盖改名、候选失效、并发、降权和响应丢失。 [标签](2026-12-15-m2-issue-labels.md) · [负责人](2026-12-15-m2-issue-assignees.md) |
| `511a1c0` | 里程碑支持开放和已关闭条目，分配、更换与明确清空。分页后重读原关联，校验并发变化。详情的清空请求传 null，服务向 Gitea 发送整数 0。 [里程碑](2026-12-15-m2-issue-milestones.md) |
| `c2c2d0f` | 关键词与状态、标签、负责人和里程碑组合筛选。按稳定 ID 解析候选，明确排除 PR，检查相邻页重叠，详情返回保留条件。 [筛选](2026-12-15-m2-issue-filters.md) |
| `3196b89` | 个人仓库创建时可预设三类关联。提交前核实实际角色，分别记录创建与分类回读结果。第 10 条迁移保留旧回执。工作台发出 19 次创建 POST，对应 19 条 Issue，另有一条原生读者对照。 [预设、升级与故障恢复](2026-12-15-m2-issue-presets.md) |

## 代码与文档复核

- 逐笔展开 [OpenAPI](../../api/openapi.json) 路径，按 HTTP 方法和 URL 对照[组件路由](../../internal/projects/http.go)。从合并基线到最后一笔功能提交，组件 Issue 操作数依次为 12、13、17、19、20、20。创建预设扩展现有请求与回执。最终契约共 41 条路径、46 个操作，均能对应到本地生成的 TypeScript 客户端。归属身份模块的 Issue 写授权端点另计。 [生成配置](../../apps/web/openapi-ts.config.ts)
- 对照[编辑锁与结果判定](../../internal/identity/issue_edit.go)、[列表读取](../../internal/identity/repository_issues.go)和[写入回执](../../internal/projects/issue_write.go)，校正[工作台契约](../architecture/workbench-and-issues.md)、[领域模型](../architecture/domain-model.md#issue-写入回执)与 [ADR 0004](../adr/0004-issue-validation-and-reconciliation.md)。已有 Issue 的修改使用事务锁，创建和评论使用 UUID 回执。创建预设只发一次创建请求，分类不符时在原 Issue 上调整。
- 对照[任务](../planning/tasks.md)和[验收矩阵](../planning/acceptance.md)，更新产品规划、路线图及[架构与进度图](../architecture/architecture-map.html)。图中保留交付主路径，补充预设依赖的候选目录和授权、回执依赖的自有库及页面交互待验范围。

## 验证与接续

功能批次已完成 Go 全量测试、五组 PostgreSQL 用例、身份和项目包竞态检查、Go 静态分析及 Web 构建。固定版 Gitea 和独立 Chrome 的分项实测见上表。浏览器自动化与人工交互分开记录，创建预设批次使用合成工作台会话和绑定，未重跑外部 OIDC 登录。组织自定义单元权限仍未覆盖。

收工只做静态核对、仓库治理、84 项 Python 回归及架构图数据、链接和脚本语法检查。没有重建隔离环境、重新派发 CI 或启动 Runner。五笔功能提交和本次文档提交保存在本地 dev，收工未推送。

**下次从 [M2-02 接续事项](../status/current.md#m2-02-接续事项)开始。** 同一候选版本的 ISSUE-01、UI-01 连续验收尚未执行。M3-01 仍待核对目标工作流、运行关联、普通用户 Actions 权限、撤权处理和隔离 Runner 准入。M0 出口与 M1 晋级分别评审。 [M3-01 开工评估](2026-12-15-m2-issue-state.md#m3-01-开工评估)
