# 本地治理检查

本目录包含仓库维护及 M0 上游验证工具，不是业务服务。Python 工具使用标准库，无第三方包依赖；产品技术栈仍为 Go + TypeScript + React。下列治理检查不安装包、不联网、不启动服务、不写 Git；M0 工具的 Docker / 网络副作用单列说明。

```bash
python3 scripts/check-repo.py
python3 -B -m unittest discover -s scripts/tests -v
```

Windows 可用 `py -3` 替代 `python3`，不额外维护仅转发命令的 shell / PowerShell wrapper。

## 检查范围

- 必需治理文件、UTF-8 无 BOM、LF、末尾换行与尾随空白（Markdown 两空格换行允许）。
- JSON 解析、CLAUDE.md 精确三行 `@AGENTS.md` 指针、根入口 300 行 / 20 KB 上限。检查 Markdown 行内链接的本地目标，包括同页、跨页和图中指向 Markdown 的片段。按仓内 ATX 标题与显式锚点做静态匹配，并保护关键[规划入口](../docs/planning/topics.md#workbench-slices)。
- 对 docs 中可识别的前置字段校验 `maintenance`、`status`、`authority` 和 `statusNote`。`partial` / `blocked` 要有非空备注。允许无前置区的存量正文，新写或实质改写时按[编写标准](../docs/STANDARDS.md)人工核对必填字段与豁免。
- 按[规划表约定](../docs/governance/documentation.md#规划表与记录索引)检查产品、专题、任务和验收的映射、重复 ID、任务状态、证据链接和记录导航。允许不同任务共用标准、多个节点引用同一任务。
- [架构与进度图](../docs/architecture/architecture-map.html)的内嵌数据、节点归属树、上下游引用与环路、来源文件、专题和任务编号覆盖；阶段与证据的含义在[每周及当批复核](../docs/governance/documentation.md#架构与进度图同步)中核对。
- 仓库设置、基础 / CI Ruleset 的目标分支、合并、审批、bypass、disabled 模板状态及阶段差异。
- 已初始化 Git 时，检查工作树 / 暂存区的 diff 空白；文件清单含已跟踪与未忽略的未跟踪文件。
- 无 Git 时遍历源码目录并排除明确的本地产物目录，显式输出 Git 检查未运行，不声称工作树干净。

已有 Git 后可使用 `python3 scripts/check-repo.py --base-ref <ancestor-sha>` 检查指定祖先到 HEAD 的 diff 空白与提交标题。PR 使用实际 merge base；分叉的原始 base tip、缺失历史、无 Git、无提交或非法 ref 必须失败，不自动换成空范围。真实多父 merge 允许 Git 生成标题，不放行伪造 Merge 标题的单父提交。

离线单测还包括治理故障样本、钩子的合成输入、M0 契约和 [OpenAPI 本地引用](tests/test_openapi.py)。后者解析本仓 JSON 引用，核对路径操作和 `operationId` 唯一性。生成客户端、构建与服务行为另验。

非零退出表示失败，脚本不自动重写文件。链接检查跳过代码块、行内代码和注释，未实现完整 Markdown 渲染、引用式链接和远端 URL 检测。规划表检查不判断业务承诺是否完整、引用内容能否证明结论或真实权限是否成立。完整 YAML / API schema、秘密泄漏和业务功能另行复核。

## 本地钩子

- [commit-msg](../.githooks/commit-msg) 取第一行非空文本，调用 `python3 -B scripts/check-repo.py --check-title` 从标准输入验证标题，与 PR 共用类型、scope 和摘要规则。标题前不要放 `#` 注释。只有当前工作树存在非空 `MERGE_HEAD` 时才传 `--merge-pending` 预检合并标题，PR 仍按实际父提交判断。署名限制另检。
- [pre-push](../.githooks/pre-push) 拒绝直推或删除 `master` / `main`。拒绝删除 `dev`、非快进更新及本机缺失远端提交而无法核对的更新。保留主线回流提醒，并联动运行资产（`.radish-assets/check.sh`）、体量（`.radish-size/check.sh`）与目录结构（`.radish-layout/check.sh`）门禁。环境变量不能授权直推。
- [钩子单测](tests/test_git_hooks.py) 需要 POSIX 环境、sh 与 Bash，使用临时消息、模拟 Git 和模拟资产检查，其他环境显式跳过。脚本入库和离线测试均不会配置 Git 钩子或操作远端。

## 维护方式

新增真实约束时同步治理专题与检查器，补充能揭露错误放行的负例。[PR Checks](../.github/workflows/pr-checks.yml) 复用本页两条检查命令，另跑 [Go 测试和 Web 构建](../docs/development/validation.md)，四项由 `Candidate Quality` 汇总。

## M0 本机验证工具

[upstream-contracts/local.py](upstream-contracts/local.py)管理明确归属的本机 Docker 验证批次，[upstream-contracts/contracts.py](upstream-contracts/contracts.py)验证真实 Gitea 的 OIDC / OAuth、普通用户权限、Issue、Release、OCI 与同源 REST 对照。这些探针按需运行。配置、命令、资源、退出码、秘密和清理边界见[M0 契约说明](../tests/contracts/gitea-upstream/README.md)。

[upstream-contracts/amd64_preflight.py](upstream-contracts/amd64_preflight.py)在获准的 Linux x86_64 目标核对 Docker daemon 和原样工作流摘要。使用 `--verify-images` 时一并核对本地四个镜像的固定仓库 Digest、平台与实际镜像 ID，失败以非零退出。预检不拉镜像、不启动容器。原生性、资源归属及真实工作流仍由操作单验收。 [原生 amd64 首条操作单](../tests/contracts/gitea-upstream/compat/runner-runbook.md#原生-amd64-首条工作流)

[upstream-contracts/hosted_x64_draft.py](upstream-contracts/hosted_x64_draft.py)从固定的托管工作流归档离线生成修正草稿。它将已核对的内层运行证据提前输出，并通过 [upstream-contracts/runner_log_readback.py](upstream-contracts/runner_log_readback.py) 单独检查各角色的状态和日志大小。生成过程只写标准输出，不触发工作流。 [草稿生成与取证](../tests/contracts/gitea-upstream/compat/runner-runbook.md#托管-x64-日志取证草稿)

`prepare` 生成本批私密文件，`pull` 下载固定镜像，`up` 初始化新卷并启动三个平台服务，协议探针写入合成账号 / 仓库 / Issue / OAuth 授权，`cleanup` 删除本批测试资源。仅在对应授权下执行，不因本地治理通过自动启动；当前配置没有 Runner，也不挂 Docker socket。

授权组合配置位于 [gitea-auth-profile.json](../tests/contracts/gitea-upstream/gitea-auth-profile.json)，[upstream-contracts/scope.py](upstream-contracts/scope.py)校验完整用途组合与 issuer；对应纯本地负例测试包含在现有 unittest 入口内。真实组合验证使用 `prepare --auth-profile` 和探针 `--mode profiles`；原始上游差异只能通过显式 `--mode discovery` 复现，不能以组合验证取代原始兼容结论。

[upstream-contracts/oauth.py](upstream-contracts/oauth.py)由既有探针提取，统一 HTTP / 浏览器会话分离、授权码 / PKCE、凭据 metadata 与在线账号复核；[upstream-contracts/lifecycle.py](upstream-contracts/lifecycle.py)使用同一实现验证生命周期，没有新增产品会话或第二套 scope 规则。纯本地凭据拒绝测试也在 unittest 入口内，覆盖 HTML / 非对象 metadata、401 原因未归属、主体不符、账号拒绝、网络未知及不重试；不替代真实上游证据。

`--mode lifecycle` 使用受控配置，含真实一小时 refresh token 到期和一次原生页面单用户撤销，需要单独预算长时窗口。`consent-ready` / `consent-revoked` 仅协调页面点击前后的取证时点，真实失效仍由 API 断言验证。历史两项差异使用新隔离批次 `prepare --auth-profile --legacy-query-auth` 与 `--mode lifecycle-baseline` 复现。步骤、浏览器秘密边界和清理要求见[M0 契约说明](../tests/contracts/gitea-upstream/README.md)。

`--mode issues` 调用 [upstream-contracts/issues.py](upstream-contracts/issues.py) 验证 Issue 列表 / 筛选 / 分页、正文版本与状态、元数据 / 分配、真实权限、非法输入和删除。[upstream-contracts/response_loss.py](upstream-contracts/response_loss.py)由原 Issue 注入模块提取，供 Issue / Release / OCI 共用；仅在超时用例中临时监听回环 18543，按明确操作固定合成路径 / 凭据 / 请求体，不是通用代理或产品服务。共享 HTTP 默认超时仍为 15 秒，故障用例单次显式 1 秒；网络错误记录 unknown，不自动重试。新增纯本地前检、分页、对账和传输负例同样从 unittest 入口运行；不启动 Docker 或监听端口。

`--mode releases` 调用 [upstream-contracts/releases.py](upstream-contracts/releases.py)，使用第四种独立 `release_write` 用途，覆盖草稿 / 分页、编辑 / 发布、Tag SHA、raw / multipart 附件与字节摘要、角色 / 越权 / 撤权 / 删除及重复请求。字节响应为显式 `BinaryBody`，不经文本解码，最大读取 2 MB，附件用例限 64 KiB；只暴露白名单响应头。响应丢失测试包含 Release 创建、发布 PATCH、附件 POST 和真实半包断开，未知结果不重放。其余用途及默认 JSON / form 行为保持原边界；具体命令、资源及证据见契约入口。

`--mode oci --regctl <task-binary>` 调用 [upstream-contracts/oci.py](upstream-contracts/oci.py)、[upstream-contracts/registry.py](upstream-contracts/registry.py) 与 [upstream-contracts/oci_client.py](upstream-contracts/oci_client.py)。独立 Registry 契约限定 package PAT、同源 challenge / Location、原始 Blob / Manifest bytes 和客户端资产摘要；原四种 OAuth 组合不变。私有组织 / team 与仓库关联权限分开验收，未知写入只读回查；共用故障监听新增固定 namespace 的 POST / PATCH / PUT。真实客户端为 Docker 无网络 scratch 构建、regctl task CA 推拉与 Docker load；Buildx / regctl 状态均在任务目录，不改用户配置或 daemon 信任，不全局 prune。工具不会自动下载 regctl，入口先核对二进制 SHA-256；资源与手工准备见契约说明。

[upstream-contracts/oci_retention.py](upstream-contracts/oci_retention.py) 复用同一本机空批次、Registry 字节校验与 team 夹具，定向验证 G24—G26。执行真实组织权限验证、保存原生清理规则、触发本批清理并恢复合成制品。写入限本机隔离数据，要求本批运行授权。 [执行与清理](../tests/contracts/gitea-upstream/compat/oci-retention-runbook.md)

[upstream-contracts/image_source.py](upstream-contracts/image_source.py) 离线核对 arm64 单层 scratch 夹具。输入为 Skopeo 按 Digest 拉取的 `dir:` 目录、工作流输出的 Manifest Digest 和触发提交的完整 SHA。它验证 Manifest 原始字节、config 和 layer 的大小及摘要、解压层的 diff ID，并核对镜像中唯一文件 `/source-sha` 的内容。构建与发布位置各取一份，由独立读者分别校验。 [完整命令与实测边界](../tests/contracts/gitea-upstream/compat/runner-runbook.md#arm64-单镜像与私有-release)

[upstream-contracts/release_org.py](upstream-contracts/release_org.py) 由 `--mode release-org` 调用，验证私有组织仓库的 Release team 权限变化，使用独立已发布对照及同一有效凭据。 [组织仓库契约](../tests/contracts/gitea-upstream/README.md#g19-组织仓库-release-草稿权限)

[upstream-contracts/release_edit.py](upstream-contracts/release_edit.py) 由 `--mode release-edit` 调用，验证 G20 草稿 PATCH 的省略、空值混合编辑与独立回读。 [Release 字段契约](../tests/contracts/gitea-upstream/README.md#g20-release-草稿-patch-字段)

`--mode release-publication` 验证 G22 单次发布和超时回读，并覆盖 G23 新建 Tag 的正向前检。`--mode release-missing-target` 在独立批次仅验证 G23 目标提交 404 后的零 PATCH 与草稿、Tag 回读。二者共用普通写者和发布前检。 [发布与超时回读入口](../tests/contracts/gitea-upstream/README.md#g22-release-发布与超时回读) · [目标缺失入口](../tests/contracts/gitea-upstream/README.md#g23-目标提交缺失)

[upstream-contracts/consent_restart.py](upstream-contracts/consent_restart.py) 由 `--mode consent-restart` 调用，检查普通用户自助撤销在仅重启本批资源 Gitea 后的持久性及独立授权有效性。 [执行与清理](../tests/contracts/gitea-upstream/README.md#g06-原生自助撤销重启补证)

`--mode rest` 调用 [upstream-contracts/rest.py](upstream-contracts/rest.py)。在新的本机受控批次内核对合成 Git 夹具摘要、空私有仓库和三个 refs，再通过任务 CA 校验的 HTTPS 原子推送并读回。探针按普通角色验证仓库、Issue / PR 和 Release，记录 G19 / G20 差异并退出 2。 [同源 REST 执行入口](../tests/contracts/gitea-upstream/README.md#m0-s04-同源-rest-对照)

[upstream-contracts/github_scope.py](upstream-contracts/github_scope.py) 是独立的 GitHub 所有者只读 PAT 探针，固定目标为获授权的 `RadishForge-Test`。默认模式执行两项带唯一标记的合成写入负例并独立回读。`--preflight`、`--revocation-only` 和 `--check-revoked` 只发 GET。PAT 经交互式终端隐藏输入，删除由操作者在设置页完成。执行范围、回读条件和报告位置见手册。 [GitHub 单账号凭据对照](../tests/contracts/gitea-upstream/compat/rest-runbook.md#github-单账号凭据对照)
