---
name: thincloud-devkit
description: 在性能受限的信创云桌面（瘦终端 / 低内存 / 受限网络）上，为 Java、JavaScript/TypeScript、Python 开发选择轻量工具链，并通过本地轻量控制台连接 MySQL 数据源；支持按适配器模式横向扩展到其他语言工具链与其他数据源。当用户抱怨云桌面卡顿、想替换重型 IDE/Electron 数据库客户端、需要轻量 MySQL 客户端，或要把同一套流程复制到新数据源/新语言时使用。
---

# thincloud-devkit

## 何时使用

- 云桌面 / 瘦终端性能差，IntelliJ、Eclipse、VS Code、DBeaver、Electron 型数据库客户端卡顿。
- 需要在受限环境完成 Java / JS / Python 开发，并连接 MySQL 执行查询、浏览库表。
- 需要把这套“环境检测 → 工具链选型 → 数据源接入 → 排障”的流程复制到新机器、新数据源或新语言。

## 前置条件

- 源码运行需要 Go 1.23+；离线免安装包不捆绑任何语言运行时，目标机无需安装 Go/Python/Node/JRE。
- 可联网时优先下载现成轻量客户端实测；离线/受限网络下使用本仓库自研兜底。
- 不要把控制台服务绑定到对外网卡地址；它只面向本机开发。

## 工作流

### 1. 检测环境

运行环境检测脚本，获取系统、架构、内存与可用运行时（Go / Java / Node / Python）：

```bash
python3 skill/thincloud-devkit/scripts/detect-env.py          # 人类可读
python3 skill/thincloud-devkit/scripts/detect-env.py --json   # 结构化输出
```

按检测结果判断：能否安装外部二进制（Tauri/Rust 客户端）、是否已有 Go 工具链用于源码构建。

### 2. 选择轻量工具链

分语言选型见 `references/toolchain.md`。核心原则：

- 编辑器优先终端系（Neovim / Helix），GUI 备选 Sublime Text；避免在低内存桌面堆重型 IDE 索引。
- Java 走 JDK + Maven/Gradle CLI；JS 走 Node LTS + pnpm；Python 走 CPython + venv + ruff。
- 拒绝在常驻内存里捆绑 JRE / Chromium / PHP 的方案，除非实测可接受。

### 3. 启动本地 MySQL 兜底控制台

后端是纯 Go 静态二进制，前端由 TypeScript 编译为静态 JS 并内嵌；**无需 pip、无需联网、无需语言运行时**。

源码运行（构建机已有 Go 1.23+）：

```bash
# 首次先编译前端
( cd web && tsc -p tsconfig.json )

# 启动，默认 127.0.0.1:8765
go run .

# 自定义端口 / 绑定地址
go run . --host 127.0.0.1 --port 8765
```

目标机未装 Go 或禁止安装时，使用跨平台免安装离线包（Windows x86_64 / Linux x86_64·aarch64 / macOS x86_64·aarch64）：Windows 双击包根目录的 `thincloud-console.exe`，Linux/macOS 执行 `./run.sh`。打包方式见仓库内 `docs/offline-build.md`。

浏览器打开 `http://127.0.0.1:8765`，在页面内保存连接配置、连接、浏览库表、执行只读查询、导出 CSV。

### 4. 管理连接配置

配置默认存放在 `~/.thincloud/profiles.json`（可用环境变量 `THINCLOUD_CONFIG_DIR` 改路径）。CLI 直接读写该 JSON，不依赖后端进程：

```bash
# 列出配置（密码脱敏）
python3 skill/thincloud-devkit/scripts/profile.py list

# 新增 / 更新配置
python3 skill/thincloud-devkit/scripts/profile.py add \
  --name dev-mysql --kind mysql --host 127.0.0.1 --port 3306 \
  --user dev --password '********' --database app

# 删除配置
python3 skill/thincloud-devkit/scripts/profile.py remove --name dev-mysql
```

### 5. 横向扩展到新数据源

新增数据库类型不改 HTTP 层与前端，只加 Go 适配器。步骤与接口契约见 `references/extending-datasource.md`：

1. 在 `internal/driver/<kind>/` 实现 `driver.Driver` 与 `New` 构造函数；
2. 在 `internal/registry/registry.go` 登记构造函数；
3. 补配置示例与 Go 测试；
4. 在数据源登记表登记状态与依赖。

### 6. 排障

| 现象 | 排查方向 |
| --- | --- |
| 连接失败 | 检查 host/port/账号/密码、网络可达性、防火墙；`connect_timeout` 适当调大 |
| 只读语句被拒 | 兜底控制台默认只读，写操作/DDL 会被拒绝；确认语句以 SELECT/SHOW/DESCRIBE/EXPLAIN/WITH 开头 |
| 结果集过大卡顿 | 调小每页行数；先 WHERE 过滤；导出 CSV 用分页结果 |
| 前端打开空白 | 确认控制台进程仍在、端口未被占用；浏览器访问的是 127.0.0.1 而非对外地址 |
| 中文乱码 | 连接 `charset` 设为 `utf8mb4`；CSV 导出带 BOM，Excel 可直接打开 |

## 目录索引

- `references/toolchain.md`：Java / JS / Python 轻量工具链选型明细。
- `references/extending-datasource.md`：新增数据源适配器的接口契约与检查清单。
- `../../docs/toolchain-survey.md`：现成开源方案调研与决策记录。
- `../../docs/architecture.md`：兜底控制台架构与安全边界。

## 约束

- 不在仓库、日志、前端响应中保存或回显明文密码。
- 只读模式默认开启；放开写操作前必须明确评估风险。
- 新增适配器必须保证驱动可在目标环境离线构建，并补测试。
