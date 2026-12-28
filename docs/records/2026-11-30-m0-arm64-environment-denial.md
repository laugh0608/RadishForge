# 2026-11-30 M0 arm64 原生环境审批字段拒绝实测

单一私有 Issue 列表模板的手动派发对照通过。普通写者只给 `jobs.read-list` 增加 `environment: m0-protected`，受控仓库拒绝写入模板和创建变更分支。原生派发该分支返回 404。独立读者逐项确认零新增 run / job。 [操作单](../../tests/contracts/gitea-upstream/compat/runner-runbook.md#原生环境审批字段的拒绝对照) · [脱敏结果](2026-11-30-m0-arm64-environment-denial-results.json)

## 执行输入

沿用 Gitea 28.2.0、PostgreSQL 18.6、Runner 5.2.4、固定 arm64 job 镜像以及 `owner/private-source` 合成仓库。独立 UTM 4.7.5 来宾使用 Debian 13、4 核、6 GiB 内存和 12 GiB 根盘，宿主 SSH 仅绑定 `127.0.0.1:28422`。三张 Docker internal 网络关闭 IPv6，唯一 job bind mount 为只读任务 CA，运行时直连 Gitea 后端返回 `ENETUNREACH`。下载使用的临时 SSH 反向转发和来宾代理在测试前均已移除。 [Runner 配置](../../tests/contracts/gitea-upstream/compat/arm64-readgate-runner.yaml) · [镜像与环境读回](2026-11-30-m0-arm64-environment-denial-results.json)

所有者安装固定模板并读回覆盖两处工作流目录的分支规则及 Tag 规则。普通写者有仓库及 Actions 写权限，独立读者核对 `main` 为 `93b5e61def8ab0f0d152ad109c7db2aa31abbc30`，原模板字节与入档摘要一致。Runner 配置复算 SHA-256 为 `c1d804d95c1a53f813ee58f1f3176b7d729b080b272635d882c4ba9b70ab46c4`。单字段变体 SHA-256 为 `5df9c8b5af5b72057350fcebbd246c78b1a2c77462dd890c618c2a3343135d4a`。

## 正向对照和拒绝

| 场景 | 实测与独立读回 |
| --- | --- |
| 获准模板 | 普通写者派发 HTTP 200。对同一 SHA 按回执读取 run 1 / attempt 1 / job 1，Runner ID 1，终态 `success`。日志包含只读标记。入口 GET 为 200 且上游为 200，POST 在入口返回 403 且未转发，Issue 集合只含种子对象。 |
| 单字段变体更新原工作流 | Contents API 返回 403，原因是模板路径受保护。`main` 仍为原 SHA，工作流原始字节一致。 |
| 单字段变体创建分支 | Git 拒绝创建 `refs/heads/admission/environment`，指出工作流路径受保护。独立读者查询该分支为 404。 |
| 向原生入口派发该分支 | 确认分支缺失后，仅请求一次。服务端返回 404，原因是引用不存在。独立读者回读引用仍缺失，`main` 和运行集合均与正向对照结束时一致。 |

三项负例的 run / attempt / job 集合均只有正向对照的一组。该证据归属 M0-04 的受控仓库准入。Gitea 的拒绝来自工作流保护与不可派发引用。产品兼容入口对环境审批能力返回明确的不支持错误并保持零上游派发，仍归 M3 `COMP-02` 验收。生产部署的授权与凭据隔离按 M5 验收。 [首版边界](../architecture/github-compatibility.md#首版受控模板与环境审批边界)

## 清理

Runner 停止后注销返回 204，按 ID 回读 404，仓库 Runner 集合为空。来宾容器、镜像、卷与任务网络均回读为空。按 UUID `CE0777AE-F866-425E-9BA4-96E91A13BE69` 删除该 VM 及虚盘，UTM 清单与启动前一致，`127.0.0.1:28422` 可重新绑定。宿主任务目录、下载副本和 SSH 密钥均已移除。Debian、nginx 文件及来宾接收字节合计约 1.25 GiB。 [清理数据](2026-11-30-m0-arm64-environment-denial-results.json)
