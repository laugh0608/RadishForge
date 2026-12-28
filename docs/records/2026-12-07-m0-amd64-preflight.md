# 2026-12-07 M0 原生 amd64 工具链预检

任务 M0-01 / M0-S01，基于 `e5344e9` 后的本地工作区。新增只读预检和首批固定输入，供已获准的 Linux x86_64 独享目标使用。预检核对工作流 SHA-256、本地 Unix socket、Docker 平台与已登记的 daemon ID，可继续核对已存在的四个镜像。Docker 的实际镜像 ID 可能指向 config 或子 manifest。两种镜像存储都须精确匹配平台与仓库 Digest，再用同一 daemon 返回的 ID 关联 job 容器。 [固定输入](../../tests/contracts/gitea-upstream/compat/amd64-toolchain.json) · [操作单](../../tests/contracts/gitea-upstream/compat/runner-runbook.md#原生-amd64-首条工作流)

- 静态核对四组子 manifest 与 config Digest，均与 11 月 30 日归档一致。`m0-toolchain.yml` 的实际 SHA-256 与固定值一致。 [来源记录](2026-11-30-m0-first-support-combination.md#amd64-固定输入的静态核对)
- 四项本地回归通过，覆盖错误宿主、工作流变更、非本地 context、错误 daemon 或镜像平台、仓库 Digest 与镜像 ID 不符，以及两种镜像存储的正向结果。正向 Docker 响应为测试夹具。
- 本机 `Darwin arm64` 调用预检得到退出码 1。只读查询另确认当前 OrbStack daemon 为 `linux/arm64`、Engine `29.8.2`。本批未拉镜像、创建容器或触发工作流。

原生 amd64 的正向预检和真实工作流继续等待获准独享目标。GitHub 普通角色对照继续等待获准仓库与独立测试身份。 [当前进度](../status/current.md#下一步) · [M0 出口](../planning/acceptance.md#m0-exit)
