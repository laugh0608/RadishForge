# 2026-12-07 M0 托管 x64 日志取证实测

任务 M0-01 / M0-03，基线 `a03f602`。按已批准的单次范围临时启用私有 `laugh0608/RadishForge-Test` 的 Actions，只推送一次 `codex/m0-x64-20261207-123fe062`。外层提交 `112ac1499b2578c4dbe6251052da1993f23754a0`，工作流 SHA-256 `c46064d26c05c6ce774e1c97ca4d79ce44de3906426ffc81926ef643cb326af2`。外层保持 `ubuntu-24.04`、`permissions: {}` 和 27 分钟 job 上限。 [托管运行](https://github.com/laugh0608/RadishForge-Test/actions/runs/47833392297) · [取证修正](2026-12-07-m0-x64-log-readback.md)

## 终态与权限证据

| 范围 | 实测结果 |
| --- | --- |
| 外层 | 唯一 run `47833392297`、attempt `1`、job `146677859334`。UTC 13:42:01 至 13:44:22，141 秒，终态 `failure` |
| 平台与固定输入 | 托管 `linux/amd64`，Ubuntu 镜像 `20261129.29.1`，Docker Engine `28.0.4`、Compose `2.38.2`、2 vCPU。四个镜像的实际平台、子 manifest 和 config ID 再次与固定输入匹配 |
| 内层归属 | 代理健康检查通过，仓库级 Runner `1` 使用 Gitea Runner `5.2.4`。普通写者仅派发一次，run / attempt / job 均为 `1`，源码 SHA `c57b968de5cf90e6c4c66cb3392942bd959edef6`。实际 job 为隔离的 Linux x86_64 容器，非 privileged，CA 只读，Docker socket 缺失 |
| 内层终态 | Gitea run、attempt、job 均为 `failure`。`actions/checkout` 和 `actions/setup-go` 成功，`actions/setup-node` `949feb2413d6458794dcd2491c4babbbce0c15c1` 失败，`Check source and versions` 跳过。启动 Action 的 Node `24.22.3` 属于基础镜像，目标 Node 和 npm 的版本断言尚未执行 |
| 独立读者 | job 日志接口返回 `HTTP 200`，读取到 **1,000,001 字节** 时触及有界读回条件，记录为 `body_too_large`。日志摘要和工具链标记保留未知 |
| 仓库外身份 | run、attempt、job 日志三项分别返回预期的 `404` |

修正后的夹具先输出完整关联与终态，再输出各角色独立的日志读回结果。本轮明确定位到 Node 安装步骤，同时明确了本轮读者日志超限。Node 安装的具体错误未在本批归档。既有批次缺少调用角色和响应长度证据，不能据本次回填历史失败原因。

## 清理与接续

外层证据确认内层 Runner 已注销，VM 夹具清理成功。固定 GitHub REST `2026-03-10` 回读确认只产生一次运行、临时分支已删除、Actions `enabled=false`、`sha_pinning_required=false`。原 `main` 仍为 `37aa3d3ca05aa645e8d970a233b95fcebf35452c`，原 `m0-fixture-pr` 仍为 `3527c7d63bebdc0eb5df3405dc23020950df2816`。删除分支后按完整提交 SHA 读回的工作流与推送前一致。外层文本日志 92,916 字节，SHA-256 `6f189200675ef0d6afa9b4ce61d3bcda60ac3a7138894f448d98a5c0c6eb1b83`。本机任务临时目录已清理。

仓库外角色的本批三项拒绝已取得真实证据。amd64 工具链仍待通过。下一次有界取证应优先让独立读者取得脱敏的 `setup-node` 错误段，保留独立的总读取量、输出量和时间上限。按实际失败原因处理下载或执行路径，继续以原工作流、固定 Action 和版本断言验收。 [当前进度](../status/current.md#下一步)
