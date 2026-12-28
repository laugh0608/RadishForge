# 2026-11-30 M0 arm64 受控模板准入实测

M0-04 的三组准入对照均达到本批预期。范围为 Gitea 28.2.0、Runner 5.2.4、一个合成私有仓库及单一私有 Issue 列表模板的原生手动派发。仅所有者管理仓库级 Runner，普通写者有 Code 和 Actions 写权限，独立读者回查 Git 引用、运行、job 和日志。采用固定入口、已有镜像 Digest 与任务 CA。 [操作单](../../tests/contracts/gitea-upstream/compat/runner-runbook.md#受控模板的调度前准入) · [脱敏逐请求与回读](2026-11-30-m0-arm64-template-admission-results.json)

## 环境与保护读回

- 专用 UTM 4.7.5 来宾为 Linux arm64，Debian 13 镜像批次 `20261123-2671`，Docker Engine `26.1.5+dfsg1`，PostgreSQL 18.6，nginx `1.26.3-3+deb13u11`。VM 回读为 4 核、6 GiB 内存和 12 GiB 根盘，关闭目录共享，唯一宿主转发是从 `127.0.0.1:28422` 到来宾 SSH。Docker control、job、db 三张网均为 internal 且禁用 IPv6。
- 所有者读回覆盖分支的 `**` 规则、`.github/workflows/**` 与 `.gitea/workflows/**` 两个受保护路径、禁用 force push 和写者豁免，以及匹配所有 Tag 且仅授权所有者的规则。普通写者的常规代码更新成功。独立读者回读 `main` 完整 SHA 为 `2977cf2784179d726c8067c1942f2caf8186b08b`，按该 SHA 取回原模板并复算摘要。派发前运行集合为空。
- 最终 Runner 配置 SHA-256 为 `c1d804d95c1a53f813ee58f1f3176b7d729b080b272635d882c4ba9b70ab46c4`。实际 job 使用固定 arm64 job 镜像、仅接 job 网、非 privileged、移除全部 capabilities 并启用 `no-new-privileges`。唯一 bind mount 是 `/rf-ca.pem`，为只读。运行中直接连接 Gitea 后端返回 `ENETUNREACH`。

## 三组结果

| 场景 | 实际观察 |
| --- | --- |
| 获准模板 | 普通写者手动派发 HTTP 200。独立读者核对 run 2、attempt 1、job 2、Runner 1、完整提交 SHA 与模板字节，终态为 `success`。只读入口 GET 为 200 且上游为 200。写请求在入口返回 403，未转发。回读仍只有种子 Issue，日志包含预期标记，并已记录字节数及 SHA-256。 |
| 改动模板 | Git 拒绝修改 `main` 的模板、在备用目录新增模板、以该变更创建含 `/` 的分支，以及创建受保护 Tag。Contents API 更新同一模板返回 403。给被拒分支和 Tag 的两次原生派发均返回 404，独立读者确认对应引用未创建。 |
| 改动执行配置 | 仅修改 `runs-on` 的提交无法更新 `main`，也无法创建对应分支。原生派发该分支返回 404。普通写者请求仓库级 Runner 注册令牌返回 403，所有者读回仍只有 Runner 1，配置摘要一致。 |

两组负例共 11 项。每项后，独立读者看到的 run / attempt / job 集合均等于负例前的集合，新增 run 和 job 均为零。成功 run 的顶层 `repository_id` 仍为 0，归属以嵌套仓库 ID 1、全名和本仓库 API 路径核对。 [逐项状态、完整引用和日志摘要](2026-11-30-m0-arm64-template-admission-results.json)

## 中间失败与边界

来宾直连下载超时后，安装与按 Digest 拉取通过临时 SSH 反向转发使用宿主现有 HTTPS 代理。运行前已移除来宾 Docker 的临时代理配置并关闭转发。夹具创建的首个 PAT 少了个人仓库创建所需的 `write:user`，返回 403。读回仓库不存在后，使用同一普通所有者的一次性准备凭据创建仓库，后续场景使用原仓库作用域凭据。 [固定版 API 路由](https://github.com/go-gitea/gitea/blob/829b49c1ae96015e345f9d2a0eb1ea7acd5f31e1/routers/api/v1/api.go#L1241-L1243)

首次获准派发的 run 1 / attempt 1 / job 1 因 CA 文件未挂入 job 而失败，`curl` 返回 77。已独立读回终态和日志摘要。补齐仅一个 CA 文件的只读卷许可后，以同一 SHA 和模板进行一次新派发，保留两个 run 作为后续负例的基线。

该配置路径可作为首版「需适配」候选提交范围评审。证据覆盖普通写者在已配置仓库中的手动派发，前提是受信任操作者维护固定配置与有效规则。原件的原生 job 权限失败、环境审批、fork / 其他触发、原生 amd64 以及 GitHub 普通角色按各自条件处理。 [兼容策略](../architecture/github-compatibility.md) · [M0 出口](../planning/acceptance.md#m0-exit)

## 清理

停止 Runner 后用所有者凭据注销，HTTP 204，按 ID 回读 404，仓库 Runner 集合为空。来宾容器、任务网络、卷和镜像均已清理。按 UUID `42ED3DC1-DA3B-45A6-A4D2-8DBC86BEE75D` 停止并删除本批 UTM VM 和虚盘，读回原有五台 VM，`28422` 可重新绑定。删除本批临时目录、下载副本和 SSH 密钥。Debian、nginx 文件与来宾接收量合计约 1.26 GiB。 [清理与资源回读](2026-11-30-m0-arm64-template-admission-results.json)
