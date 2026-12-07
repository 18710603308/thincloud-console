# 轻量工具链与 MySQL GUI 调研（受限信创云桌面）

## 1. 背景与约束

- 目标环境：性能较差的信创云桌面，本次确认目标为 **Windows x64**。
- 目标语言：Java、JavaScript/TypeScript、Python。
- 数据源：MySQL（含兼容 MariaDB / 国内国产库的后续扩展）。
- 选型标准：启动快、常驻内存低、安装包小、不捆绑重型运行时（JRE / Chromium / PHP），可在受限网络下安装或离线落地。

## 2. 代码编辑器对比

| 工具 | 形态 | 技术栈 | 常驻内存（参考） | 协议 | 适用场景 | 短板 |
| --- | --- | --- | --- | --- | --- | --- |
| Neovim | 终端 | C + Lua | 裸装 ~20MB；全插件 170–250MB | ISC | 键盘流、SSH/远程、深度定制 | modal 编辑学习曲线陡，需自行组装 LSP |
| Helix | 终端 | Rust + tree-sitter | 低（无 Electron/JS 运行时） | MPL-2.0 | 开箱即用的 modal 编辑，内置 LSP | 插件生态小于 Neovim |
| Sublime Text | GUI | C++ 自研工具包 | 50–80MB | 付费许可 | 启动 <500ms，大文件不卡 | 闭源、付费 |
| VSCodium / VS Code | GUI | Electron | 基础 ~300MB；Java 语言服务器另需 1–4GB 堆 | MIT / 源码 MIT | 生态最全、扩展成熟 | Electron 开销大，扩展越多越慢 |
| Lapce / Zed | GUI 原生 | Rust | 低 | 开源 / 部分闭源 | 新锐高性能原生编辑器 | 平台与生态尚不成熟 |

**结论**：受限桌面首选终端系 **Neovim / Helix**；需要 GUI 时用 **Sublime Text**；VS Code 仅在可接受 Electron 开销时使用，并应关闭不必要扩展、限制 Java 语言服务器堆内存。

## 3. 分语言工具链建议

### 3.1 Java

- 运行时：本地 JDK 11 / 17（按项目要求），避免在桌面端跑重型 IDE 索引。
- 构建：Maven / Gradle 走命令行；单文件脚本可用 [jbang](https://www.jbang.dev/)。
- 调试：`jdb` 或编辑器内调试插件；不在低性能桌面启动 IntelliJ/Eclipse 全量索引。
- 重型 IDE 占用参考：IntelliJ IDEA 典型活跃项目 4–8GB 内存、冷启动 30–60s；Eclipse 500MB–2GB；VS Code Java 扩展基于 Eclipse JDT Language Server，大项目建议通过 `java.jdt.ls.vmargs` 限制堆内存并排除 `node_modules`、构建输出目录索引。

### 3.2 JavaScript / TypeScript

- 运行时：Node.js LTS；包管理优先 pnpm（磁盘与安装速度优于 npm）。
- 质量工具：ESLint、Prettier、`tsc` 全部走 CLI；构建用 Vite / esbuild 等轻量工具链。
- 不在桌面端运行 Electron 型重型桌面应用做日常开发。

### 3.3 Python

- 运行时：CPython + 独立 venv（或 uv 管理虚拟环境），避免全局环境污染。
- 质量工具：ruff（lint + format）；类型检查可选 pyright。
- 依赖尽量选纯 Python 实现或提供 manylinux/win 离线 wheel 的包。

## 4. MySQL GUI 候选对比

| 工具 | 形态 | 技术栈 / 依赖 | 体积 / 内存 | 协议 | 平台 | 结论 |
| --- | --- | --- | --- | --- | --- | --- |
| DBeaver Community | 桌面 | Java + JDT | 重，堆占用大 | Apache-2.0 | 全平台 | 排除：JRE 开销与本场景冲突 |
| MySQL Workbench | 桌面 | C++ | 重 | GPL | Win / Linux | 排除：体积与资源占用高 |
| Beekeeper Studio | 桌面 | Electron + Vue | Electron 常驻开销 | MIT（社区版） | 全平台 | 次选：界面现代，但 Chromium 开销在薄桌面不友好 |
| DbGate | 桌面 / Web / Docker | Electron + Svelte | Electron 常驻开销 | GPL-3.0 | 全平台 | 次选：数据源覆盖广，功能多但单屏信息密度高 |
| Adminer | Web | 单 PHP 文件（约 500KB） | 运行时轻 | Apache / GPL | 需 PHP 运行时 | 现成首选（前提：环境已有 PHP）；无 PHP 则不落地 |
| mycli | CLI | Python | 低 | BSD | 全平台 | 命令行补充，非 GUI |
| dbx (`t8y2/dbx`) | 桌面 / Docker / Web / CLI | Tauri 2 + Rust + Vue 3 | 约 25MB 单二进制，不捆绑 Chromium/JRE | Apache-2.0 | Win / macOS / Linux | **Windows x64 首选实测候选**；需核对预编译包架构与运行依赖，项目较新需实测稳定性 |
| 自研兜底（本仓库 `internal/`） | 本地 Web | 纯 Go 静态二进制（`net/http` + go-sql-driver/mysql）+ TypeScript 编译的静态 JS | 单二进制品 6MB 级，无 Electron/PHP/JRE/Python/Node 捆绑 | Apache-2.0 | 跨平台 | 现成方案安装受限或不满足时启用 |

### 4.1 关键取舍说明

- **Electron 系（Beekeeper / DbGate）**：功能与体验好，但每个实例都携带 Chromium 渲染进程，薄桌面常驻内存与启动速度都不占优。
- **Adminer**：单文件、极轻，但强依赖 PHP 运行时与会话扩展；信创桌面若未装 PHP，落地成本反而高。
- **dbx**：Tauri 方案用系统 WebView + Rust 后端，二进制小、无捆绑运行时，并覆盖 MySQL / PostgreSQL / SQLite / Redis / MongoDB 及达梦、金仓、openGauss、GoldenDB 等国产库；Windows x64 可直接取 release 包实测。风险点：预编译包是否覆盖目标架构、Linux 下 webkit2gtk 依赖、项目成熟度需在真实环境验证。
- **自研兜底**：当外部二进制无法安装、又没有 PHP 时，本地起一个纯 Go 静态二进制 Relay；前端由 TypeScript 在构建期编译为静态 JS 并内嵌，目标机无需任何语言运行时。

## 5. 决策记录（ADR）

1. Windows x64 环境先下载 **dbx** release 实测：连接速度、常驻内存、SQL 编辑与结果浏览是否满足日常开发。
2. 若 dbx 安装受限、稳定性不足，或环境无 PHP 导致 Adminer 不可用，启用本仓库自研兜底 `internal/`。
3. 自研边界：库表浏览、只读 SQL 查询、结果分页、CSV 导出；**不**做 ER 图、数据建模、AI 助手、可视化图表。
4. 横向扩展：后端走驱动适配器接口，新增数据源只需实现接口并注册；前端与 HTTP 层不随数据源改动。

## 6. 参考来源

- DbGate 官网：https://www.dbgate.io/ ；社区版协议与功能：https://dbgate.org/
- 2025 免费 MySQL 客户端对比（DbGate）：https://www.dbgate.io/zh/news/2025-02-23-free-mysql-clients/
- Beekeeper Studio：MySQL Workbench 替代品对比：https://www.beekeeperstudio.io/blog/mysql-workbench-alternatives-free
- Adminer 官网（单文件、依赖、体积）：https://www.adminer.org/en/ ；与 phpMyAdmin 对比：https://www.adminer.org/en/phpmyadmin/
- Adminer 局限（需 PHP、无内置 SSH 隧道）：https://dbeverywhere.com/blog/mysql-workbench-alternatives
- dbx 仓库（Tauri 2 / Rust / Apache-2.0 / 覆盖数据源）：https://github.com/t8y2/dbx
- Helix 官网（Rust、无 Electron、终端编辑器）：https://helix-editor.com/
- VS Code 替代品对比（Neovim / Sublime / VSCodium 等）：https://whennotesfly.com/technology/tools-software/alternative-code-editors-to-vscode
- 轻量 IDE 与 Neovim 内存占用参考：https://www.codetalenthub.io/5-best-lightweight-ides-in-2025/
- IntelliJ vs VS Code 内存与启动对比：https://thesoftwarescout.com/intellij-idea-vs-vs-code-2026-which-ide-should-you-choose/
- VS Code Java 语言服务器堆内存调优参考：https://juejin.cn/post/7664503298515337243
