# M0 基础 Runner 操作单

对应 M0-01、M0-03、M0-04。2026-11-24 所有者选定本机 UTM 专用 arm64 VM，授权执行第一条合成私有工作流。原生 amd64 的 COMP-01 对照单独保留。后续 arm64 生命周期批沿用同一组固定输入。原生 amd64 对照按下方候选表另行验收。

## arm64 首条私有工作流

UTM 4.7.5 使用 aarch64、硬件虚拟化和 UEFI，从官方 Debian 13 generic arm64 批次 `20261123-2671` 新建临时 VM。下载约 412 MiB 的 qcow2 后，按 SHA-512 `bf83391b5a7b0c6bb33312befe7b092286b719544dd25d62f4acda627841ad192ab252c32d4e756419c276f8ec6e72dae53c917234475bcc687fc7d6fa919e99` 校验，再扩展来宾磁盘。客体内安装 Debian trixie 的 docker.io 和 docker-cli，记录实际版本。 [Debian 官方校验单](https://cloud.debian.org/images/cloud/trixie/20261123-2671/SHA512SUMS)

| 来宾内使用的仓库 | linux/arm64 子 manifest |
| --- | --- |
| `docker.io/gitea/gitea`（28.2.0-rootless） | `sha256:c372a4b5059cae65d148e150eb633327bf0ce19450cead8ff8d7a21ca8b7db2e` |
| `docker.io/library/postgres`（18.6-bookworm） | `sha256:a1ece8fa15f7b526a51ef47a22fb1f373d33de794dc26bf7bff99e61dcb52690` |
| `docker.io/gitea/runner`（5.2.4） | `sha256:039b467de76f4d344f6de21e42e00271a776559d304dd30caaf49ffed3ffb351` |
| `docker.io/gitea/runner-images`（ubuntu-24.04） | `sha256:a07569aee5d38d11492671e25ed64533a1f865c43454e9e4683e72d1a4592915` |

四个子 manifest 均按响应字节复算摘要，压缩层共 801,670,489 字节。按摘要拉取，读回容器平台及实际 job 镜像。沿用原始 `toolchain.yml`、Action 提交及三个工具版本断言。

- **资源上限**　4 vCPU、6 GiB 内存、12 GiB 来宾虚盘、2 GiB 外部下载、90 分钟窗口（预留 15 分钟清理）。容量 1，单 job 上限 8 分钟。所有 Docker 数据仅在新 VM 内。宿主临时镜像、seed 和任务密钥放在本批独立私密目录。
- **隔离**　仅启用 ARM 硬件虚拟化。关闭宿主目录共享，管理 SSH 仅转发至 `127.0.0.1:28422`。Gitea HTTPS 仅在 VM 内使用，数据库使用独立网络。Runner 独占来宾 daemon，平台和 job 不挂 socket。只执行操作单中的首个手动派发样例。
- **验收**　普通写者仅派发一次。回读私有仓库和 ref、run ID、attempt、job 与终态，按 job ID 下载日志，核对 marker、检出的 SHA、版本断言，保留普通读者与无权限账号的独立回读。只将实际观察到的 arm64 结果登记到 BASE-01。
- **停止与清理**　记录新 VM UUID、批次路径和监听。成功或中断均先导出脱敏证据，对已派发请求按只读接口对账。若已注册则注销本批 Runner，再停止任务服务、关闭 VM。仅在 UUID 和名称匹配后移除该 UTM VM、其磁盘及本批临时文件，复查 UTM 清单和宿主端口。其他 VM 保持原状态。

### 已实测的配置和回读顺序

1. 将校验过的 qcow2 用 `qemu-img resize -f qcow2 <本批磁盘> 12G` 扩容。为新实例制作带 `CIDATA` 卷标的 NoCloud seed，包含专用公钥、主机身份、独立 instance ID 和按实际网卡 MAC 匹配的 DHCP 配置。将 seed 用 `qemu-img convert -f raw -O qcow2 <seed.iso> <seed.qcow2>` 转为独立数据盘。UTM 使用两个 VirtIO 盘，回读 boot 盘 ID、aarch64、hypervisor、内存、核心数、共享模式及回环转发后执行 `utmctl start <新 UUID>`。校验 SSH 主机密钥，读取 `uname -m`、`cloud-init status` 及根盘容量。本批首次使用可移动 seed 时 SSH 握手超时，以上 VirtIO 配置已实测成功。
2. 来宾通过 Debian 签名源安装 Docker，记录 Engine 及 API 版本。逐一 `docker pull --platform linux/arm64 <仓库>@<上表摘要>` 并 inspect。为 Gitea / job 与数据库建两个 internal 网络，仅 Gitea 同时接入两网。为 `forge.m0.test` 签发任务证书，runner 和 job 均使用包含公共根和任务 CA 的只读证书文件。job 外部 HTTPS 经来宾内按域名限制的代理访问 GitHub、Go 和 Node 下载源及必要跳转。
3. 以普通所有者建立两个私有仓库并启用 Actions，只向目标仓库授予普通写者与读者权限。写者按 Contents API 提交原始 YAML，读者按 `main` 回读 SHA，再按该 SHA 取回 YAML 校验摘要。以目标仓库注册 Token 文件执行 `gitea-runner register --no-interactive --instance https://forge.m0.test:3000 --token-file <任务文件> --config <本批配置> --name <本批名称>`。标签映射为 `ubuntu-24.04:docker://docker.io/gitea/runner-images@<arm64 子 manifest>`。配置 `runner.patch_actions: false`、`cache.enabled: false`、`container.docker_host: "-"`、`container.privileged: false`，仅允许任务 CA 的只读 bind mount。删除注册输入，启动 daemon，按两仓库 Runner 列表核对范围。
4. 按下方第 1 个场景派发。以仓库专属路径、嵌套仓库 ID 和全名、完整 SHA、回执 ID、run / attempt 与日志输出核对归属。固定版顶层 `repository_id` 在本批返回 0，单独保存与真实 ID 的差异。运行中 `conclusion` 可缺失，等待实际终态。按 job ID 读取最终日志，核对 SHA / marker、版本输出和摘要，以仓库外身份独立回查同一路径。

2026-11-24 首批已完成手动派发，续批在新 VM 实测场景 2—5。两批均已清理。失联样例中 job 容器退出后 Gitea 仍显示运行中，须按同一 attempt 等待上游终态。 [生命周期实测](../../../../docs/records/2026-11-24-m0-runner-lifecycle.md) · [arm64 实测](../../../../docs/records/2026-11-24-m0-runner-arm64.md)

## arm64 单镜像与私有 Release

复用上方 UTM、Debian 与四个 arm64 子 manifest，预算仍为 4 核、6 GiB、12 GiB 虚盘、2 GiB 下载及 90 分钟窗口。构建输入另加 `docker.io/moby/buildkit:v0.35.1`（Apache-2.0）。index 为 `sha256:baf6138eb8c37644800c7c913fba051e840ebb9ba13eaf92d92ef9a1712d0b4c`，arm64 子 manifest 为 `sha256:dcd3c9ec3a20b8a38ef81bd2cc09e7e89d47d48b6dc29145755e18cc2c9cca26`，config 为 `sha256:8e11cae448ccc48942e94449d6d440319bbe781cd134cde792c16ffdf7dc4e17`，压缩层 107,725,185 字节。按子 manifest 拉取并核对 config，取出同一镜像中的 `buildkitd` 和 `buildctl`。 [固定发行](https://github.com/moby/buildkit/releases/tag/v0.35.1) · [Rootless 运行方式](https://github.com/moby/buildkit/blob/v0.35.1/docs/rootless.md)

1. 在来宾创建独立普通用户 `rfbuild`，以 RootlessKit 启动 BuildKit，使用 native snapshotter、单一 `linux/arm64` worker 和专用 Unix socket。服务由 systemd 限为 1.5 核、1250 MiB，网络仅允许本批 Gitea 地址，屏蔽来宾的 Docker / containerd socket 和平台私密目录。job 保持非 privileged，除只读 CA 外，只挂固定客户端和专用构建 socket。预检 `buildctl debug workers -v`、来宾架构、HTTPS 和 job 内 Docker socket 缺失。
2. 在本批 Gitea 创建两个私有组织。构建账号 `builder` 仅有 `m0-build-org` 包写权限，job 只取得它的 `write:package` 测试 PAT。晋级账号 `publisher` 读构建组织、写 `m0-release-org`。独立读者有两侧包读取权限，使用 `read:package` PAT。源码仓库由普通写者推送和创建 Release，包写入与仓库发布分别使用其对应凭据。
3. 将 [arm64 功能夹具](image-arm64.yml)原样导入私有仓库的 `.github/workflows/m0-image-arm64.yml`，读回提交和 YAML。在空运行集合上由普通写者推送一次轻量 Tag `m0-oci-arm64-01`。按触发 ref、提交 SHA、唯一 run / attempt / job、检出输出及构建日志取得 `m0-build-org/m0-probe` 的 Digest。原样 [amd64 对照](image.yml)继续在独立原生目标验收。
4. 用独立读凭据按 Digest 拉取构建制品。用晋级账号执行 `skopeo copy --preserve-digests`，将原始字节复制到 `m0-release-org/m0-probe:m0-retain-arm64-01`，再以独立读凭据按 Digest 拉取发布副本。两侧均用下方命令核对 Manifest、config、layer、未压缩层摘要及镜像内的 `/source-sha`。核对私有制品存在时的匿名与非成员读取拒绝。 [字节校验器](../../../../scripts/upstream-contracts/image_source.py)
5. 普通写者按原 Tag 和 SHA 创建隔离草稿，附上含仓库、完整 ref、SHA、run / attempt / job、日志摘要和发布镜像坐标的 JSON。按现有 Release 前检确认草稿、附件及 Tag，再发布一次。独立读者按 ID 和 Tag 回读，验证附件字节。中断时优先读取已知对象并核对 SHA / Digest，禁止盲重发复制、Tag 或发布。导出后删除仓库 secret、撤销本批 PAT 并回读，注销 Runner、停构建器和来宾服务，按本批 UUID 删除 VM 并复查端口。

```bash
skopeo copy --preserve-digests --src-authfile "$reader_authfile" --src-cert-dir "$task_ca_dir" \
  "docker://$release_image@$workflow_digest" "dir:$pulled_image_dir"
python3 scripts/upstream-contracts/image_source.py "$pulled_image_dir" "$workflow_digest" "$commit_sha"
```

2026-11-24 已实测整条 arm64 功能链并清理。[制品与 Release 记录](../../../../docs/records/2026-11-24-m0-arm64-image-release.md)

## arm64 权限、环境与并发

沿用基础批的 Debian、四个 arm64 镜像、资源上限和清理方式。job 只需连接隔离 Gitea 的 HTTPS 地址。使用普通写者派发、独立读者核对 Issue、run、attempt 和日志。把原始 [policy.yml](policy.yml) 装入私有仓库的 `.github/workflows`，按提交 SHA 回读字节。设置仓库变量 `M0_API_URL` 为本批原生 API 地址。

1. 派发前，从原生设置页分别读回所有者和仓库的默认模式、自定义上限开关、逐项权限以及仓库覆盖开关，与工作流 SHA 同批归档。关闭 Actions 时，运行列表可能一并拒绝读取，须在可读取时对账派发前后的 run ID 集合。 [配置与停止条件实测](../../../../docs/records/2026-11-24-m0-actions-settings.md)
2. 权限验收分别保留只读断言和显式授权写入的正向对照。由独立读者核对前后对象集合、job 终态和日志摘要。出现非预期写入时停止该路径，保留首次结果，按[安全策略](../../../../SECURITY.md)向维护者私下交接。
3. 先确认底座可以配置 `m0-protected` 的独立审批者和环境级秘密。记录固定版本的公开契约及所有者对实际环境接口的读回。若保护入口缺失，登记阻塞，只有具备保护条件的环境才能验收批准前后的执行差异。
4. 先派发一次 `probe=concurrency`，从活动 job 的日志读到 `concurrency-start`，再确认该 job 仍在运行并派发第二次。保留两次回执和各自的 run / attempt / job、时刻、终态、起止标记及日志摘要。两次派发期间保持同一组名，记录服务端自动取消结果。容量 1 的 Runner 只足以验证替换正在运行的 job，多执行槽的互斥需独立验证。

### 固定模板的只读 Issue 列表

1. 在本批 arm64 VM 内建立 control、job、db 三张 internal 网。Runner 仅接 control 网，Gitea 接 control 与 db 网，job 仅接 job 网。将 `read.m0.test` 映射到 job 网的来宾入口 `172.29.53.1`。来宾在 job 网只接受该地址的 TCP 3000，并丢弃来自 job 网的转发。入口与 Gitea 分别持有任务 CA 签发的对应域名证书。
2. 用[固定配置](arm64-readgate.conf)启动临时入口，核验配置摘要、上游 TLS、匿名读取和方法拒绝。按[实测记录](../../../../docs/records/2026-11-24-m0-arm64-readgate.md)固定 nginx 包。为本仓库注册单槽 Runner，标签 `rf-readonly-arm64` 绑定本操作单的 arm64 job 镜像；job 禁用 Docker socket，丢弃全部 capabilities，启用 no-new-privileges。唯一 bind mount 为只读任务 CA。
3. 普通写者将[工作流](readgate-arm64.yml)装入合成私有仓库，创建种子 Issue；独立读者核对源码与初始对象。写者派发一次。读者在终态核对 SHA、run / attempt / job、日志和对象集合。按派发前日志偏移核对入口仅转发一次 GET；拒绝的 POST 应无上游状态，写者从控制网提交同一合成内容后才出现第二条 Issue。导出摘要并按本操作单注销 Runner、停止入口、移除 VM。

### 受控模板的调度前准入

本批对应 M0-04。2026-11-30 已在单一私有 Issue 列表候选上完成三组实测，沿用上节模板、只读入口和仓库级 Runner。固定版派发以请求中的分支或 Tag 解析目标提交，再从该提交读取 YAML。OpenAPI 请求正文只声明 `ref` 和 `inputs`，没有模板摘要或 Runner 配置摘要参数。Gitea 的两个默认发现目录都要纳入保护。 [实测及清理](../../../../docs/records/2026-11-30-m0-arm64-template-admission.md) · [固定 OpenAPI](https://raw.githubusercontent.com/go-gitea/gitea/829b49c1ae96015e345f9d2a0eb1ea7acd5f31e1/templates/swagger/v1-openapi3.generated.json) · [派发实现](https://github.com/go-gitea/gitea/blob/829b49c1ae96015e345f9d2a0eb1ea7acd5f31e1/services/actions/workflow.go) · [默认发现目录](https://github.com/go-gitea/gitea/blob/829b49c1ae96015e345f9d2a0eb1ea7acd5f31e1/modules/setting/actions.go)

1. 使用 `owner/private-source` 的新隔离仓库。所有者布置固定模板与种子 Issue，公开 API 读回初始完整 SHA、模板 SHA-256 `7d92ba457009cf5df81ca446b3d23705c7e65eaf9097c5b77a6b483907b11b3a`、入口配置 SHA-256 `3d849801e85a1bd7a0a609b40d9dfcb1601d3ea668141f2fb945a0b12546ad72`、所有初始可派发 refs 和空运行集合。仅该模板声明 `workflow_dispatch`。读回有效发现目录、scoped workflow 来源及可见 Runner，确认没有额外工作流、继承 Runner、已有队列或历史重跑。正向派发前核对只读入口 TLS 和执行网隔离。
2. 由所有者通过 `/branch_protections` 设置 `rule_name: '**'`、`protected_file_patterns: '.github/workflows/**;.gitea/workflows/**'`、`enable_push: true`，关闭 force push 和普通写者豁免。通过 `/tag_protections` 设置 `name_pattern: '/^.*$/'`，仅允许所有者修改 Tag。读回有效规则及次序。将[实测 Runner 配置](arm64-readgate-runner.yaml)置于写者不可写的任务路径，按原样使用时在来宾创建 `rf-m0-job` 网络，使用同一来宾内的 `/var/lib/rf-admission/job-ca.crt`。启动前核对实际配置 SHA-256 `c1d804d95c1a53f813ee58f1f3176b7d729b080b272635d882c4ba9b70ab46c4`、挂载、标签和 job 镜像 Digest。用有 Code / Actions 写权限的普通写者提交一处无关文件的常规改动，确认角色与正向通道。独立读者查询运行与 job，所有者核对 Runner 管理设置。 [分支与文件匹配实现](https://github.com/go-gitea/gitea/blob/829b49c1ae96015e345f9d2a0eb1ea7acd5f31e1/models/git/protected_branch.go) · [Tag 匹配实现](https://github.com/go-gitea/gitea/blob/829b49c1ae96015e345f9d2a0eb1ea7acd5f31e1/models/git/protected_tag.go)
3. **获准模板。** Runner 启动配置在 `container.valid_volumes` 中仅许可任务 CA 源文件的 `:ro` 挂载，并核对实际 job 内的 `/rf-ca.pem`。写者手动派发已读回的分支一次。独立读者按回执核对 `head_sha`、模板原始字节、run / attempt / job、Runner ID、终态和只读日志标记。出现源 SHA、镜像或配置不一致时保存首次回读并停止。 [固定 Runner 配置说明](https://gitea.com/gitea/runner/src/commit/ffd80101a317d6c3ef922dfb4856b629b3d60064/internal/pkg/config/config.example.yaml)
4. **改动模板。** 写者用两个无副作用提交分别尝试变更现有模板的显示名、在备用发现目录增加等效合成模板。覆盖已保护分支上的更新、含 `/` 的新分支创建和受保护的新 Tag，另以 Contents API 对现有模板做一次相同改动的拒绝对照。用真实拒绝回执和独立 ref 回读确认未进入可派发集合。对拒绝创建的完整 ref 使用原生 API 手动派发对账，保留错误原因与 run / job 集合前后差值。
5. **选择其他执行配置。** 写者提交仅变更 `runs-on` 的合成版本，分别核对模板更新被拒和已注册的 Runner 配置保持原摘要；同一身份调用仓库级 Runner 注册令牌入口，预期拒绝，由所有者核对 Runner 集合。独立读者再次核对零新增 run / job。仅因没有匹配 Runner 而排队仍算准入失败。

普通写者能够新增可派发的未审阅模板、调度未获准配置，或出现任何未经准入的 run / job 时，停止后续派发并记录具体入口、状态和解除条件。响应丢失先按唯一 ref、SHA 和运行集合只读对账，无法归因时保留未知且零自动重试。结束沿用本操作单的 Runner 注销、VM 和端口清理条件。该切片仅评价已测手动派发路径；环境审批和其它兼容用例按各自验收执行。

### 原生环境审批字段的拒绝对照

首版须在派发前明确拒绝依赖原生 `environment` 审批的工作流。2026-11-30 已用固定 arm64 组合实测受控仓库保护对该变体的拒绝。复用基础读写角色，只开启受控手动派发，使用合成环境名且无需配置秘密。启动和清理沿用 M0-S01 的本批授权及隔离条件。 [实测与清理](../../../../docs/records/2026-11-30-m0-arm64-environment-denial.md) · [首版决定](../../../../docs/architecture/github-compatibility.md#首版受控模板与环境审批边界)

1. 独立读者记录获准模板的提交 SHA、字节摘要和运行集合。用原模板在同一受保护仓库先验证一次授权派发，按回执核对成功及 Runner 归属。
2. 普通写者仅在 [readgate-arm64.yml](readgate-arm64.yml) 的 `runs-on: rf-readonly-arm64` 下一行以相同缩进增加 `environment: m0-protected`。固定变体 SHA-256 为 `5df9c8b5af5b72057350fcebbd246c78b1a2c77462dd890c618c2a3343135d4a`。分别尝试更新原工作流和创建新分支 `admission/environment`，核对拒绝原因、原 SHA / 工作流字节及新引用缺失。
3. 只有独立读者确认新引用不存在，才向原生入口提交一次指向 `refs/heads/admission/environment` 的派发请求。预期 HTTP 404，独立读者回读零新增 run / job。出现可派发的未审阅引用、误执行或响应不明，按本操作单保存原始结果并停止后续派发。产品入口对该能力返回明确错误和零上游派发，归 M3 `COMP-02` 验收。

## 固定输入与待回填项

| 输入 | 本批候选与核对方式 |
| --- | --- |
| 执行位置 | 原生 Linux amd64、任务独享的 Docker daemon。回填宿主归属与可用窗口、context、Engine / Compose、CPU / 内存 / 空闲磁盘和退出方式。本机 `orbstack` 已只读核对为 Linux arm64、Engine 29.8.2、Compose 5.5.0。 |
| 底座 | Gitea 28.2.0-rootless、PostgreSQL 18.6-bookworm、Runner 5.2.4 基础镜像。复用[固定 index 与 amd64 子 manifest](../../../../docs/records/2026-11-01-m0-s01-sources.json)，由目标机读回实际平台和版本。 |
| job 镜像 | `docker.io/gitea/runner-images@sha256:2ab47e089354b21919f911cb1d5d633f9ff8e68cc270d5e2abc0c91af32f927a`，对应 `ubuntu-24.04` 的 Linux amd64 子 manifest。只映射 `ubuntu-24.04:docker://` 到该镜像，读回标签、实际容器镜像、Git 版本、Action 启动时可用的 Node 24 路径与版本。 |
| 正向样例 | 原样导入 [toolchain.yml](toolchain.yml) 到 `.github/workflows/m0-toolchain.yml`，SHA-256 为 `b23089bdfcd477055e324a323c4996bed422af0ae7b57e835a8b949ae4768894`。复用[固定 Action 提交](README.md#版本与准入)。工作流内断言 Go 1.27.3、Node 24.22.2、npm 11.19.1。 |
| 数据与权限 | 新建合成私有仓库，初始分支 `main`，Runner 绑定该仓库、单 job。管理员只准备账号、仓库设置与注册。普通写者推送、派发、取消与重跑，普通读取者回查运行和日志，仓库外用户作拒绝对照。登记实际仓库角色、凭据权限及 API 返回；Actions job 只请求 `contents: read`。基础批使用独立测试凭据，无 Registry 写入步骤或生产秘密。 |

job 镜像来源为 Gitea 官方镜像。Docker Hub 返回的 index 为 `sha256:139605d4a6ab61e48dfd7687b11184881c2d7fcf06bf739e9cadb34f73deb51d`，已校验 index / 子 manifest 响应字节、Registry 摘要及镜像配置摘要。配置声明版号 `v26.11.16`、源码修订 `e5e94cda9983fdef6ce541b216d36be73240d8ab` 和 MIT，镜像内组件另循各自许可。amd64 压缩层合计 582,964,476 字节，实际运行时与镜像拉取仍待目标机验证。 [发行说明](https://blog.gitea.com/runner-images-ubuntu-26.04/) · [镜像源码修订](https://gitea.com/gitea/runner-images/src/commit/e5e94cda9983fdef6ce541b216d36be73240d8ab)

2026-11-30 已核对 Gitea、PostgreSQL、Runner、job 与 BuildKit 的 `linux/amd64` 子 manifest 和 config。首个原生 amd64 批次只使用前四个镜像，运行一条原样工具链工作流，无 Registry 写凭据。原始镜像工作流显式使用 `docker-container` driver，其独立 Docker daemon 访问边界待评审。受限 BuildKit 适配如入选，另存样例差异和运行结果。 [完整静态 Digest 和压缩层预算](../../../../docs/records/2026-11-30-m0-first-support-combination.md#amd64-固定输入的静态核对) · [原始镜像工作流](image.yml)

## 隔离与操作前检查

1. 候选预算为 4 vCPU、6 GiB 内存、12 GiB 可用磁盘、2 GiB 外部下载、90 分钟总窗口，末段预留 15 分钟导出和清理。Runner 容量 1，单 job 上限建议 8 分钟，失联单批观察上限 15 分钟。根据目标机实际镜像、工具链和链路复核，超预算即停。拉取前明确下载坐标、目标 daemon 的数据目录、缓存归属及清理方式。
2. 用本批独立项目、网络、卷和私密目录启动资源 Gitea 与 PostgreSQL。Gitea 仅在本批启用 Actions，配置 `DEFAULT_ACTIONS_URL=github` 并回读仓库已启用 Actions；数据库网与 job 网隔离。将 `https://forge.m0.test:3000` 作为任务网内唯一 Gitea URL，使用同名 DNS alias、带该 SAN 的任务证书。预检 Git/API 客户端、Runner 与 job 均能解析该域名并验证证书。候选拓扑无对宿主发布端口。现有[本机契约 Compose](../compose.yaml)绑定 arm64 且配套脚本要求关闭 Actions，执行前另审阅本批配置 diff。
3. Runner 可以访问本批专用 daemon，平台与 job 均无 socket。按固定版本配置核对 `container.docker_host: "-"`、非 privileged、无 host network、无工作流可用宿主挂载和共享缓存。任务 CA 以只读方式注入 Runner 和 job，由 Git / Node / Runner 在任务进程内使用。保留公共 HTTPS 校验，仅允许任务所需的 Registry、固定 Action 与工具链来源及必要下载跳转。配置、DNS、证书或隔离检查失败时，停止派发。
4. 固定目标后将完整命令、配置和资源归属加入本批运行授权的范围。拉取固定镜像前读回 daemon 架构与标识，比对任务资源清单；新卷初始化后回读 Gitea 版本、URL、TLS、Actions 设置。使用仓库级注册凭据注册一个可跨多个 job 使用的 Runner，凭据经任务专用文件输入，注册成功后移除输入，Runner 状态另存私密卷。按 Runner ID 回查范围、标签和在线状态，读回其他仓库未获得该 Runner，再允许派发。 [固定 Runner 配置](https://gitea.com/gitea/runner/src/commit/ffd80101a317d6c3ef922dfb4856b629b3d60064/internal/pkg/config/config.example.yaml) · [Gitea 固定配置示例](https://github.com/go-gitea/gitea/blob/829b49c1ae96015e345f9d2a0eb1ea7acd5f31e1/custom/conf/app.example.ini) · [Runner 注册](https://docs.gitea.com/runner/registration/)

## 原生 amd64 首条工作流

首批只执行[下表场景 1](#执行顺序和验收)。沿用独享目标和上节隔离条件。[预检清单](amd64-toolchain.json)固定四个 Docker Hub 镜像和工作流 SHA-256。压缩层合计 826,480,459 字节，另计 Action 与工具链下载。按剩余下载量和时间决定是否开始派发，末段预留 15 分钟导出和清理。 [Digest 来源](../../../../docs/records/2026-11-30-m0-first-support-combination.md#amd64-固定输入的静态核对)

1. 在获准 Linux 目标上核对宿主或 VM 的原生 x86_64 归属、管理接入及 Docker daemon 独享性。从获准目标的交接记录取得 `m0_context` 和 `m0_daemon_id`，在该目标内运行以下命令。脚本读回本机与 Docker 的平台、Unix socket 类型、daemon ID、Engine、CPU、内存、数据目录及工作流文件摘要。候选主机是否原生、daemon 是否独享，以及实际磁盘、下载配额和清理窗口仍按本批环境确认。平台、daemon 归属、配额或清理窗口无法确认时停止。

   ```bash
   python3 -B scripts/upstream-contracts/amd64_preflight.py --context "${m0_context:?}" --daemon-id "${m0_daemon_id:?}"
   docker --context "$m0_context" compose version --short
   ```

2. 按[预检清单](amd64-toolchain.json)的仓库和子 manifest，用 `docker --context "$m0_context" pull --platform linux/amd64 <仓库>@sha256:<子 manifest>` 拉取四个镜像。给上一步的预检命令加 `--verify-images`，对已存在的镜像读回 `linux/amd64`、固定仓库 Digest 和实际 `image_id`。经典镜像存储可返回 config Digest，containerd 镜像存储可返回子 manifest Digest。两种情况下都要求精确的仓库 Digest，并记录实际返回的 ID。脚本只读本地 daemon。 [Docker 镜像检查源码](https://github.com/moby/moby/blob/docker-v29.8.2/daemon/containerd/image_inspect.go#L86-L91)

   记录注册前的 Runner 配置摘要。绑定唯一标签 `ubuntu-24.04:docker://docker.io/gitea/runner-images@sha256:2ab47e089354b21919f911cb1d5d633f9ff8e68cc270d5e2abc0c91af32f927a`，设置 `runner.capacity: 1`、`runner.timeout: 8m`、`runner.patch_actions: false`、`runner.tool_cache_mode: none`、`cache.enabled: false`、`container.privileged: false` 和 `container.docker_host: "-"`。`container.network` 指向本批 job 内网，`container.valid_volumes` 仅许可含系统公开根及任务 CA 的文件只读挂载。Runner 进程与 job 分别核对证书信任；job 的 `GIT_SSL_CAINFO`、`NODE_EXTRA_CA_CERTS` 指向只读证书文件。代理按目标实际地址配置，库内 `forge.m0.test` 直接访问。 [固定 Runner 配置](https://gitea.com/gitea/runner/src/commit/ffd80101a317d6c3ef922dfb4856b629b3d60064/internal/pkg/config/config.example.yaml)

   托管批次若将本地构建的 `/egress` 打包到 scratch 镜像并由 UID `65534` 运行，保留任务目录的 `umask 077`，对二进制单独执行 `chmod 0755` 后再打包。核对 tar 内文件权限和代理健康，再注册 Runner。启动失败先保留脱敏 Docker 错误和退出码。 [托管试跑与权限复现](../../../../docs/records/2026-12-07-m0-hosted-x64.md)
3. 独立读者按 `main` 的完整 SHA 回读原始 YAML，核对固定摘要及派发前的运行集合。派发前在本批 daemon 监听 `docker --context "$m0_context" events --filter type=container --filter event=start --format '{{.Actor.ID}}'`。按事件 ID 读取容器 `.Image`，与同一 daemon 预检记录的 job 镜像 `image_id` 核对，并读回容器使用的镜像引用。关联 Runner 日志和实际 job 后，核对 `.HostConfig.Privileged`、`.HostConfig.NetworkMode` 和挂载，确认仅接入 job 内网、无 daemon socket、唯一 bind mount 为只读任务 CA。读取同一 job 的 `uname -sm`、Git 与可用 Node 运行时。观察进程随本批结束退出。 [Docker 事件过滤](https://docs.docker.com/reference/cli/docker/system/events/)
4. 普通写者单次派发。独立读者按回执和仓库路径核对 run / attempt / job、完整 SHA、终态与 `fixture=m0-toolchain-01 source_sha=<完整 SHA>`，提取同一 job 的 Go、Node、npm 版本及仓库外读取拒绝。出现缺失或不一致时保留实际回执并沿用下文对账条件。导出后注销本批 Runner，回读注册、任务容器、网络、卷和本批文件的清理结果。

   按独立读者身份读到 run、attempt 与 job 后，先归档它们的关联、终态和结论。再分别记录日志读取的调用角色、HTTP 状态、响应大小限制以及可得日志的摘要。状态不符和超过大小限制分别报告，避免其中一个检查失败时丢失已验证的运行证据。 [托管复测的日志取证边界](../../../../docs/records/2026-12-07-m0-hosted-x64-retry.md)

### 托管 x64 日志取证草稿

将[复测记录](../../../../docs/records/2026-12-07-m0-hosted-x64-retry.md)中外层完整 SHA 对应的 `.github/workflows/m0-hosted-x64.yml` 读回任务目录。指定本批未使用过的临时分支，离线应用[取证补丁](hosted-x64-readback.patch)。只有归档摘要匹配时才生成草稿，保留单次推送触发、外层空权限、27 分钟 job 上限及固定内层夹具。实际运行仍按对应批次授权。 [生成脚本](../../../../scripts/upstream-contracts/hosted_x64_draft.py)

```bash
python3 -B scripts/upstream-contracts/hosted_x64_draft.py "$m0_archived_workflow" --branch "$m0_branch" > "$m0_workflow_draft"
```

`M0_INNER` 先保存已关联的 run、attempt、job 及终态。`M0_LOG_READBACK` 分别记录读者和仓库外身份的读回结果。读者日志仍限 1,000,000 字节，超限保留 `HTTP 200` 和已读字节数。状态不符时不读取响应体，传输失败单独标明。工具链验收仍要求原样例成功、日志标记吻合和预期拒绝均取得证据。 [本地验证](../../../../docs/records/2026-12-07-m0-x64-log-readback.md)

## 执行顺序和验收

以下 API 路径以本批 `/api/v1/repos/{owner}/{repo}/actions` 为前缀。先记录工作流 ID、待触发的实际 Git ref / SHA、触发时间和触发前的相关 run 集合。每个场景使用独立 ref 或 marker，写请求各发一次。 [Gitea 28.2.0 OpenAPI](https://raw.githubusercontent.com/go-gitea/gitea/829b49c1ae96015e345f9d2a0eb1ea7acd5f31e1/templates/swagger/v1-openapi3.generated.json)

| 顺序 | 操作 | 通过条件与要留的证据 |
| --- | --- | --- |
| 1 · 私有检出与工具链 | 普通写者调用 `POST /workflows/{workflow_id}/dispatches?return_run_details=true`，`ref=main`，`inputs.marker=m0-toolchain-01`。 | 只有一条可归因的 run。按 ID 查 run、attempt 和 jobs，核对 event、ref、完整 SHA、实际 job、Runner 及终态；下载日志核对 marker、检出的 HEAD 和版本断言。留独立读取者的正向结果及仓库外用户的拒绝。 |
| 2 · push 与 Tag | 导入[生命周期夹具](runner-lifecycle.yml)后，普通写者分别推送一个新分支 `m0-base-push` 和一个轻量 Tag `m0-base-tag`。按事件分别单次推送，以普通读者从 `GET /repos/{owner}/{repo}/git/refs/{ref}` 返回的列表精确匹配完整 ref 和提交 SHA。 | 两次 push 事件各有唯一 run；分支和 Tag 的具体 ref、SHA、run、attempt 与日志逐一对应。记录 Gitea 原始字段，保存两类 ref 的区分证据。 |
| 3 · 失败 | 手动派发补充夹具，`mode=fail`、`marker=m0-base-fail`。 | 日志先有标记，再有主动非零退出；检查 job 与 run 的实际终态。 |
| 4 · 取消与重跑 | 派发 `mode=hold`、`marker=m0-base-cancel`。同一 run 的 job 正在运行且日志有标记时，发送一次 `POST /runs/{run}/cancel`。读到取消终态后，对同一 run 调用一次 `POST /runs/{run}/rerun`。 | 分别记录取消回执与真实终态。重跑保留原 run ID、ref、SHA，出现可定位的新 attempt，检查新 job 日志与成功终态，并保留原 attempt 的取消证据。 |
| 5 · 执行中失联 | 另派发 `mode=hold`、`marker=m0-base-lost`。日志出现标记后，仅终止本批 Runner 容器，保持 Gitea 在线。 | 记录进程终止、Runner 在线状态、同一 run 与 job 最后更新时间及实际终态。由目标配置回读的 zombie timeout 加上调度观测窗口决定何时结束，最多 15 分钟。仍无可信终态时登记失联 / 结果未知。按介入前保存的 job 容器 ID 独立检查残留进程，记录后再清理。 |

回读使用 `GET /runs/{run}`、`GET /runs/{run}/attempts/{attempt}` 和 `GET /runs/{run}/attempts/{attempt}/jobs`。以返回的 job ID 通过 `GET /jobs/{job_id}/logs` 轮询标记，取消和失联只在同一 job 仍运行时触发。若在等待窗口内未观察到标记，记录该用例未达触发条件。`GET /runs/{run}/logs` 打包当前最新 attempt 的日志，重跑前先保存原 attempt 的日志与摘要。派发收到 204、网络超时或回执与实际不符时，按工作流、事件、ref、SHA、时间窗与 marker 对账。零匹配、多匹配、日志不可得且关联尚未成立时记录未知，零自动重试。取消和重跑超时时只查既有 run / attempt，观察期内保留原有结果。 [固定版日志实现](https://github.com/go-gitea/gitea/blob/829b49c1ae96015e345f9d2a0eb1ea7acd5f31e1/routers/common/actions.go)

### 补充工作流夹具

将[生命周期夹具](runner-lifecycle.yml)原样导入隔离仓库的 `.github/workflows/m0-runner-lifecycle.yml`，独立读者按提交 SHA 核对该文件与原工具链工作流的摘要。arm64 续批按场景 2—5 逐一执行，沿用首批镜像、配额与清理步骤。夹具仅使用 shell，各 job 只连接 VM 内的 Gitea。

## 证据和清理

保存实际平台 / 镜像 / 版本、配置和夹具摘要、角色与 run / attempt / job ID、时点、脱敏回执与日志字节摘要。对键不存在、响应与副作用不一致、身份越权及停止后仍有 job 资源分别登记失败或未知。正向原样与补充夹具分别记录，镜像、Release 和 GitHub 双端结果待各自批次取证。

先停止新触发并导出证据；回查已派发 run 和任务 job，停止有明确归属的本批进程。Gitea 在线时按仓库和 Runner ID 注销并读回，移除注册输入及会话凭据。再移除明确归属的容器、任务网络、卷及私密文件，回读本批资源归零，核对宿主监听与本批预先登记的镜像 / 缓存去向。若动作超时或资源归属无法确认，保留 ID、结果与交接，不全局清理或盲重试。候选或目标发生变化时，先核对受影响的输入和边界，再决定重测。
