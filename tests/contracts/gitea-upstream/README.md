# Gitea 上游契约本机验证

这是 Gitea / PostgreSQL 的隔离验证环境，不是 RadishForge 业务应用或发行部署配置。当前平台为 macOS / arm64 + OrbStack 的 Linux arm64 daemon；使用已核对的镜像 Digest，不升级本机 Docker / Compose。方案与边界见[M0-S01](../../../docs/planning/m0-s01-baseline.md)。

本页提供环境边界与各模式入口命令；授权组合、生命周期、Issue、OCI 及完整清理与未覆盖边界详单见[协议模式与故障注入详单](protocol-runbook.md)。私有工作流、单镜像构建与 Release 附件的 arm64 实测使用独立 UTM 来宾，资源上限和清理步骤见 [Runner 操作单](compat/runner-runbook.md)。M0-S04 首批 REST、GitHub CLI 与工作流的对照范围见 [GitHub 对照样例](compat/README.md)。

## 资源与授权

仅在已授权的本机 Docker 上使用。默认显式 context `orbstack`，随机 Compose 项目名 `rf-m0-local-<8 hex>`；工具不会切换全局 context。运行三个服务：PostgreSQL、资源 Gitea、独立测试 IdP Gitea。无 Runner / Actions、Docker socket、privileged 或 host network。

入口仅绑定 `127.0.0.1:18443/19443`，数据库只接 internal 网络。服务合计内存限额 2.75 GiB；首次网络 / 磁盘影响以实际镜像为准，下载前说明范围。初始六个卷与网络均归本批 Compose 项目，既有容器 / 卷 / 缓存不得清理。

运行目录是仓库忽略的 `.local/m0`：目录 0700、文件 0600，包含两天有效的测试 CA、私钥、随机密码、Token 与任务归属。`.gitignore` 不代替秘密审查。客户端仅显式信任该 CA，不修改系统 / 钥匙串 / 浏览器配置，不关闭 TLS 验证。两个 HTTPS origin 全程固定。

## 执行

依赖：已有 Docker / Compose、Python 3.9+、OpenSSL（支持命令中的证书扩展参数）。本批在 Python 3.14.5 / OpenSSL 4.0.3 验证；其他版本未外推。没有第三方 Python 包安装。

```bash
python3 scripts/upstream-contracts/local.py prepare --context orbstack --auth-profile
python3 scripts/upstream-contracts/local.py pull
python3 scripts/upstream-contracts/local.py up
python3 -u -B scripts/upstream-contracts/contracts.py --mode profiles
python3 scripts/upstream-contracts/local.py status
python3 scripts/upstream-contracts/local.py cleanup
```

`prepare` / `up` 拒绝复用已有运行目录、容器或卷，不覆盖既有数据；配置初始化使用一次性无网络 seed 容器，仅写本批卷，退出即删除。Gitea rootless 配置归 UID 1000，固定 PostgreSQL Debian 镜像的专用秘密归 UID 999；更换镜像须重新核对身份与目录。

协议探针创建本批普通账号、私有仓库、Issue 和 OAuth 客户端，通过公开 API 与原生登录 / 同意表单进行真实调用；不读写 Gitea 业务数据库。授权组合单一配置为 [gitea-auth-profile.json](gitea-auth-profile.json)，OCI Registry 单一配置为 [gitea-registry-profile.json](gitea-registry-profile.json)。授权组合、`--mode lifecycle`、`--mode issues` 与 `--mode oci` 的完整步骤、超时注入和清理边界见[协议模式与故障注入详单](protocol-runbook.md)。

### Release 契约与附件

新批次 `prepare --auth-profile` / `up` 后执行：

```bash
python3 -u -B scripts/upstream-contracts/contracts.py --mode releases
```

使用独立 `release_write` 用途覆盖草稿 / 分页、编辑 / 发布、Tag SHA、raw / multipart 附件与字节摘要、角色 / 越权 / 撤权 / 删除及重复请求。所有 Release / Tag / 附件只在本机隔离 Gitea，绝不写当前 GitHub 仓库。共用附件上传入口接受 `m0-*.bin` 和 `m0-*.json` 合成名，下载前按客户端 HTTPS origin 核验附件 UUID 路径或仓库 Release 下载路径；独立读者在 UTM 批次用同一下载函数核对 `m0-provenance.json` 原始字节。详细故障注入与边界见[详单](protocol-runbook.md#release-契约与附件详单)。 [附件边界实现](../../../scripts/upstream-contracts/releases.py) · [arm64 来源附件实测](../../../docs/records/2026-11-24-m0-arm64-image-release.md) · [Release 证据](../../../docs/records/2026-11-04-m0-release-validation.md) · [ADR 0005](../../../docs/adr/0005-release-authorization-and-reconciliation.md)

### G06 原生自助撤销重启补证

在已授权的空批次执行 `prepare --auth-profile` 与 `up` 后运行：

```bash
python3 -u -B scripts/upstream-contracts/contracts.py --mode consent-restart
```

探针使用普通账号、共享应用和独立应用验证正常自助撤销，仅重启本批资源 Gitea，回读新会话授权列表、原 access token 和独立授权。先导出脱敏结果，再清理本批资源。 [G06 重启实测](../../../docs/records/2026-11-17-m0-oauth-restart-validation.md)

### M0-S04 同源 REST 对照

使用新隔离批次 `prepare --auth-profile` / `up` 后执行：

```bash
python3 -u -B scripts/upstream-contracts/contracts.py --mode rest
```

探针校验空私有仓库、同源夹具摘要和三个 refs，通过本机 HTTPS 一次原子推送，再独立读回 Git / REST。夹具安装凭据只由任务内的 Git askpass 从私密运行目录读取，Git 与 REST 均校验任务 CA。仓库读取、Issue 分页及写入、Release 草稿权限与字段语义使用独立普通用户和既定用途。G19 / G20 的原生差异在结果中保留并退出 2。结束按现有命令读回状态、归档脱敏结果并清理。 [双端手册](compat/rest-runbook.md) · [本批结果](../../../docs/records/2026-11-09-m0-gitea-rest-comparison.md)

### G19 组织仓库 Release 草稿权限

在已授权的空批次执行 `prepare --auth-profile` 与 `up` 后运行：

```bash
python3 -u -B scripts/upstream-contracts/contracts.py --mode release-org
```

以固定私有组织、仓库及两支普通 team 为夹具，用原有效凭据核对写者降权与移出 team 前后，草稿及已发布 Release 的详情和附件。保留独立读 team 及固定 Tag / SHA 的对照。仍使用任务 CA，Runner / Actions 暂停。先导出脱敏 `.local/m0/results.json`，再按详单清理。 [组织仓库实测](../../../docs/records/2026-11-17-m0-release-org-role-transitions.md)

### G20 Release 草稿 PATCH 字段

在已授权的空批次执行 `prepare --auth-profile` 与 `up` 后运行：

```bash
python3 -u -B scripts/upstream-contracts/contracts.py --mode release-edit
```

探针对比省略字段、空值与非空字段混合更新、字符串契约之外的 `null`，每次编辑后由另一普通用户按同一 ID 回读。最后复核草稿状态、附件字节与 Tag / SHA。固定版复现 G20 差异时完成并退出 2。先导出脱敏结果，再清理本批资源。 [G20 实测](../../../docs/records/2026-11-17-m0-release-edit-fields.md)

### G22 Release 发布与超时回读

在获准的本机隔离环境用 `prepare --context orbstack --auth-profile` 准备独立批次。固定镜像均已缓存时，准备后直接运行 `up`。启动前确认 18443 / 19443 / 18543 回环端口空闲。

```bash
python3 -u -B scripts/upstream-contracts/contracts.py --mode release-publication
```

普通写者在已有 Tag 和明确允许新建 Tag 的两条路径各发布一个合成草稿。按原 Release ID、Tag 名与完整 SHA 做写前及写后回读。新建 Tag 的路径在 PATCH 前另按完整 SHA 读取提交并核对返回 SHA。另用两个独立草稿验证已提交响应丢失与未转发两种真实超时，各用一次合成 PATCH，超时后仅按原 ID 与 Tag 发 GET。先导出脱敏结果，再清理本批。 [G22 隔离实测](../../../docs/records/2026-11-17-m0-release-publication-readback.md#固定版-gitea-隔离实测) · [G23 隔离复测](../../../docs/records/2026-11-17-m0-release-target-preflight.md#固定版-gitea-隔离复测)

### G23 目标提交缺失

固定镜像已缓存时，在新的本机隔离批次执行 `prepare --context orbstack --auth-profile` 和 `up`，然后运行：

```bash
python3 -u -B scripts/upstream-contracts/contracts.py --mode release-missing-target
```

普通写者用同一凭据先读取已知提交，再创建指向缺失完整 SHA 的草稿，调用允许新建 Tag 的发布前检。预期顺序为原草稿 200、原 Tag 404、目标提交 404，三次 GET 后停止。普通所有者用独立凭据读取原草稿和 Tag，核对草稿字段及 Tag 缺失。导出脱敏结果后执行 `cleanup`。 [G23 拒绝实测](../../../docs/records/2026-11-24-m0-runner-platform-and-g23.md#g23-目标提交缺失)

## 清理与未覆盖

无论探针成功、发现缺口或中断，交接前执行 `python3 scripts/upstream-contracts/local.py cleanup`，按归属删除本批容器 / 网络 / 六个卷和 `.local/m0` 凭据，不触碰其他项目资源；下载镜像保留在共享缓存，不全局 prune。完整未覆盖面与历史实测索引见[协议模式与故障注入详单](protocol-runbook.md#清理与未覆盖)。
