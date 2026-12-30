---
maintenance: frozen
---

# 2026-12-30 · Web 读取状态测试与构建失败验证

**仓库、PR 和 Issue 共 13 项测试已进入本地 Web 构建。** [Web Build](../../.github/workflows/pr-checks.yml) 继续调用同一条 `npm run build`。本轮未运行托管 CI，未对 GitHub 普通角色或真实上游权限作新判定。

## 候选与方法

- 在 `dev` 的 `92e5570` 上仅叠加 [package.json](../../apps/web/package.json) 和[测试入口](../../apps/web/tests/readState.mjs)，得到 Git 树 `7ac72e68c9943502273309310074ea20352abed5`。工作流、依赖、锁文件和原有测试断言未变。
- 本地 Node.js 24.16.0、npm 11.13.0。用独立临时目录复制候选源码，起始无生成客户端和 `dist`。单测副本不带 `node_modules`，检查与构建副本离线复用本机已有依赖。
- 本机对空目录执行 `node --test "tests/*.test.mjs"` 返回 0。传入多个文件时，已存在的测试通过也可能掩盖其中一个路径缺失。改用单一入口显式导入三组测试，缺文件时模块加载失败。

## 结果

| 输入 | 检查结果 |
| --- | --- |
| 原始候选 | `npm test`、`npm run check`、`npm run build` 均返回 0。逐个测试名核对[仓库 4 项](../../apps/web/tests/repositoryReadState.test.mjs)、[PR 3 项](../../apps/web/tests/pullReadState.test.mjs)、[Issue 6 项](../../apps/web/tests/issueReadState.test.mjs)，各执行一次，零跳过。仅构建产生 `dist/index.html` |
| 仅在副本中把 PR 失权后的期望页码从 1 改为 999 | 三条命令均返回 1，报告 `ERR_ASSERTION`。构建停在测试，未运行 Vite，未生成 `dist` |
| 逐个移走一组测试文件 | 三次 `npm test` 均返回 1，报告 `ERR_MODULE_NOT_FOUND`。另在缺少 Issue 测试的副本执行构建，同样返回 1，无 `dist` |

临时副本、生成产物和本轮临时 npm 缓存均已清理。后续新增测试文件按[验证步骤](../development/validation.md#工程身份与项目)登记。真实撤权与页面行为仍需独立验收。
