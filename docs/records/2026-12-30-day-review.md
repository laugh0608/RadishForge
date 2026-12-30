---
maintenance: frozen
---

# 2026-12-30 提交回顾与收工交接

**M0 开发组合、M1 已接入路径、M2 个人私库主路径已分别通过评审。** 组织私库的 PR 和 Issue 单元撤权、继承标签只读仅覆盖已验团队组合。下一批[复跑 M2 同版路径](../status/current.md#m2-regression)，M3 暂不启动。

按北京时间的提交时间核对本地全部可见引用。收工文档提交前共 10 笔，均在 `dev` 的 `6771e03..9636221` 内，净变更 84 个文件。新增组件 PR 读取接口，Web 构建接入离线测试。数据库迁移、Go 与 Web 依赖版本、锁文件及 PR 工作流未变。

## 当天提交

| 提交 | 代码、文档与验收边界 |
| --- | --- |
| `4fec5cb` | [仓库读取](../../internal/identity/repository.go)逐次复核授权，停用后丢弃在途结果。代码页清除旧路径、修订和链接。[权限审阅](2026-12-30-m1-access-review.md)记录受控回归。另以隔离 PostgreSQL 补验[末次失败和租约到期的重查](2026-12-30-m1-event-recovery.md)，沿用原队列实现 |
| `e455582` | [真实私库撤权与排队作业](2026-12-30-m1-permission-validation.md)分别验证工作台用户与独立对账账号。作业失权后保留最后成功观测，恢复后新任务可读新 SHA，已解绑用户仍被拒。M1-02 按已接入范围完成 |
| `49f7db0` | [组件 PR 摘要](2026-12-30-m1-pull-summary.md)按稳定仓库 ID 定位，分页显示三种状态并逐条跳转 Gitea。保留代码读取、失去 PR 单元权限时，[返回前再查 PR 列表](../../internal/identity/repository_pulls.go)，拒绝后清除旧列表与链接 |
| `92e5570` | [首次复核 M0 六项出口与 M1 交接](2026-12-30-m0-exit-m1-handoff.md)。按当时范围第 1、4 项未通过，保留当时依据 |
| `afcf530` | [Web 构建](../../apps/web/package.json)在生成客户端和类型检查后执行读取状态测试。原 13 项通过，另用隔离副本验证断言失败和缺失测试文件均会[阻断构建](2026-12-30-web-state-checks.md) |
| `2f81a06` | [调整后复评](2026-12-30-stage-review.md)确认两套 arm64 开发组合与 M1、M2 范围。独立 GitHub 身份和获准私库只约束[对应兼容声明](../planning/acceptance.md#github-role-evidence)。未验证的角色行为继续保留 |
| `30ee771` | [组织私库 Issue 单元](2026-12-30-m2-issue-unit.md)单独失权时，阻断旧内容、目录和筛选结果泄露。迟到成功不能恢复被拒详情。已发评论恢复权限后按原请求确认，最终候选上游只发一次 |
| `f29406f` | [组织继承标签](2026-12-30-m2-inherited-labels.md)按现有授权只读展示。同名仓库项按 ID 与来源复核，禁止连带替换。11 次上游变更请求中 10 次生效，1 次只读拒绝。新增标签显示回归 |
| `a2c8c07` | [个人私库创建预设](2026-12-30-m2-exclusive-presets.md)拒绝同组多个互斥项并保留草稿。回读才发现冲突时保留已创建对象，标签单列未能确认。最终 13 次创建由所有者读回 13 条 |
| `9636221` | [M2 正式交接](2026-12-30-m2-handoff.md)核对三项补验的源码树。各批计数独立。M3-01 仍缺目标工作流归属、普通用户 Actions 权限、失权处理及隔离 Runner 准入 |

## 收工审阅

- 对照[组件导航](../../apps/web/src/ProjectWorkbench.tsx)、[PR 页](../../apps/web/src/RepositoryPulls.tsx)与[标签操作](../../internal/identity/issue_labels.go)，补齐[使用入口](../../README.md#启用工作台登录)、[部署核权](../deployment/strategy.md#启用个人项目和仓库浏览)和[工作台说明](../architecture/workbench-and-issues.md)。代码读取权限不能代替 PR 或 Issue 单元权限。组织创建预设仍关闭。
- 对照[单元复核](../../internal/identity/repository_issues.go)与[预设回执](../../internal/identity/issue_presets.go)，仅修订 OpenAPI 的 6 处说明，覆盖 403、409 和多选 ID 一致但分组无法确认的情形。逐字段比较未改变接口结构。在两个临时副本中离线生成并构建，16 个客户端文件中仅 `types.gen.ts` 的注释变化，3 个 Web 发布文件逐字节相同。临时副本已清理。
- [架构与进度图](../architecture/architecture-map.html)保留交付主路径，补上 Issue 读取与适配层、授权复核的直接关系，链接四组 Web 回归和当日记录。本期关注为 M2 同版回归。静态核对 96 个节点、171 条直接依赖、136 个来源、33 项任务。
- 本地 `go test -mod=readonly -count=1 -race -v ./...` 五个包通过，含子测试 308 项通过，未配置隔离库的 6 项 PostgreSQL 用例跳过。两次 Web 构建各通过 18 项 Node 测试。仓库治理、98 项 Python 测试及资产、体量、目录门禁通过。本次收工未再运行数据库、真实上游、浏览器或托管 CI。

## 接续

固定实际候选，从个人私库互斥预设被拒开始，修正后创建一次，沿同一 Issue 贯通筛选、编辑、评论、关闭重开、三类分配和失权恢复。独立回读并记录实际写入次数。组织私库只抽查目录在途撤权、同名筛选及继承项保护。按[验证分层](../development/validation.md#issue-验证)区分自动化、代理键鼠和未测范围。发现越权、筛选扩大、误写或对账不清先修复复验。完成后归档，后续阶段另按[开工条件](../status/current.md#m3-01-entry)评审。
