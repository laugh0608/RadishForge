# 2026-12-07 M0 托管 x64 代理修正复测

任务 M0-01 / M0-03，基线 `188ee1a`。从首轮外层提交按完整 SHA 读回工作流并核对原始摘要。修改代理归档权限和健康检查，保持四个固定镜像、Gitea 原样工具链 YAML 和隔离拓扑。 [首轮实测](2026-12-07-m0-hosted-x64.md)

## 本地权限验证

任务目录保持 `umask 077`，只给归档中的代理二进制设为 `0755`。使用本机 OrbStack 的 `linux/amd64` 容器，以 UID `65534`、`--network none`、只读根文件系统及全部 capability 移除做运行对照。`0700` 版本启动返回 `permission denied`。`0755` 版本启动并监听 `:8080`，容器仍在运行。回读确认两个测试容器及导入的镜像均已移除。本批未拉取本地测试镜像或发布宿主端口。

## 单次托管运行

私有 `laugh0608/RadishForge-Test` 仅推送临时分支 `codex/m0-x64-20261207-e8523f36` 一次。外层提交 `db806e948f69adda1b56a3325f33df9e20185873`，工作流 SHA-256 `3a3f23ea4fb7f20ecc1c59263c608099e02ff5fe5f0a67758a3362ce8085642f`。外层保持 `ubuntu-24.04`、`permissions: {}` 和 27 分钟 job 超时。 [托管运行](https://github.com/laugh0608/RadishForge-Test/actions/runs/47829557367)

| 范围 | 实测结果 |
| --- | --- |
| 托管作业 | 唯一 run `47829557367`、attempt `1`、job `146664550432`。UTC 13:20:53 至 13:22:50，117 秒，终态 `failure` |
| 固定环境 | 托管 Linux amd64、镜像 `20261129.29.1`、Engine `28.0.4`、Compose `2.38.2`、2 vCPU。四个镜像的平台、子 manifest、config ID 均匹配固定输入。PostgreSQL `18.6`、Gitea `28.2.0`、Runner `5.2.4` |
| 出站与 Runner | `/egress` 以 `0755` 归档，代理返回健康检查预期的 403。仓库级 Runner 已启动，另一测试仓库读回可用 Runner 数为零 |
| 内层派发与容器 | 普通写者派发一次，回执及唯一 run ID 为 `1`，源码 SHA 为 `3b94076bd2400a09491776cda2efff209e88604b`。实际 job 容器为 `Linux x86_64`，Git `2.56.1`、Action 启动前 Node `24.22.3`，镜像 ID 匹配，位于独立 job 网络，非 privileged，任务 CA 只读，Docker socket 缺失 |
| 日志验收 | 内层 run 已读取到终态，attempt `1` 与唯一 job `1` 通过关联检查。日志检查记录 `HTTP 200` 后中断，内层结论、工具链标记和完整仓库外拒绝证据未归档 |

本地用合成响应验证，原检查将日志超过 1,000,000 字节与 HTTP 状态不符合并成同一错误，并遗漏调用角色。两类失败都可能记录 `HTTP 200`。现有证据无法定性这次日志失败，也无法登记内层工具链通过。后续先按角色记录 HTTP 状态、大小检查和可得日志摘要，单独保留内层终态及 job 结论。 [操作单](../../tests/contracts/gitea-upstream/compat/runner-runbook.md#原生-amd64-首条工作流)

## 清理

VM 日志记录 Runner 已注销及夹具清理成功。GitHub 固定 REST `2026-03-10` 读回临时分支消失、Actions `enabled=false`、`sha_pinning_required=false`。测试仓原 `main` 和 `m0-fixture-pr` 的完整 SHA 与测试前一致。新分支与完整 SHA 只对应一次运行，未重跑。分支删除后按外层 SHA 读回的工作流文件仍与推送前相同。外层脱敏文本日志 SHA-256 `b9a7741341083d6097ad8760ac4cafc6b43ed5ceafa5c7a512cdf6c8d72eb8ba`。本机任务临时目录已清理。
