# 轻量工具链选型明细

适用前提：信创云桌面 / 瘦终端，内存与 CPU 受限，可能受限网络安装。

## 编辑器

| 优先级 | 工具 | 理由 | 注意 |
| --- | --- | --- | --- |
| 1 | Neovim | 裸装内存极低，LSP + 插件生态成熟，可远程/终端运行 | modal 编辑有学习成本，需自行配置 LSP |
| 1 | Helix | Rust + tree-sitter 内置，开箱即用，无 Electron/JS 运行时 | 插件生态小于 Neovim |
| 2 | Sublime Text | C++ 实现，启动 <500ms，50–80MB，大文件稳定 | 闭源付费许可 |
| 3 | VSCodium / VS Code | 生态最全 | Electron 基础 ~300MB；Java 语言服务器另需 1–4GB 堆，需关闭多余扩展 |

避免：在低内存桌面启动 IntelliJ / Eclipse 全量索引。

## Java

- JDK 11 / 17 按项目要求安装；不要在桌面端捆绑多个重型 IDE。
- 构建走命令行：Maven `mvn -q package` / Gradle `./gradlew build`。
- 单文件脚本用 [jbang](https://www.jbang.dev/)：`jbang Hello.java`。
- 调试优先 `jdb` 或编辑器调试插件；确需 GUI IDE 时先评估可用内存。
- 若被迫使用 VS Code Java：通过 `java.jdt.ls.vmargs` 限制堆内存，排除 `node_modules` 与构建输出目录索引。

## JavaScript / TypeScript

- Node.js LTS；包管理用 pnpm：`pnpm i` / `pnpm add <pkg>`。
- 质量工具走 CLI：ESLint、Prettier、`tsc --noEmit`。
- 构建用 Vite / esbuild 等轻量工具链；不在桌面端运行 Electron 重型应用。

## Python

- CPython + 独立虚拟环境：`python -m venv .venv`（或 uv）。
- 依赖优先纯 Python 实现，或提供目标平台 wheel 的包。
-  lint / format 用 ruff；类型检查可选 pyright。
- 兜底控制台：纯 Go 静态二进制 + go-sql-driver/mysql；离线包不捆绑任何语言运行时。

## 选型检查清单

- [ ] 常驻内存是否在可接受范围（编辑器目标 <250MB）。
- [ ] 安装包 / 运行时是否可在受限网络落地。
- [ ] 是否避免捆绑 JRE / Chromium / PHP。
- [ ] 语言服务器 / 索引范围是否可裁剪。
- [ ] 命令行工具链能否脱离 GUI IDE 完成构建与调试。
