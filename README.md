# thincloud-console

面向**性能受限的信创云桌面 / 瘦终端**的轻量开发工具包与本地 MySQL 控制台：
为 Java、JavaScript/TypeScript、Python 开发挑选低内存工具链，并提供一个无 Electron、无 PHP、无 JRE/Python/Node 捆绑的本地 Web 数据源控制台；数据源以适配器模式组织，可横向扩展到其他数据库。

## 为什么有这个项目

低性能云桌面上，IntelliJ / Eclipse / VS Code 与 DBeaver、Electron 型数据库客户端往往卡顿明显。本仓库先调研现成开源方案（见 [`docs/toolchain-survey.md`](docs/toolchain-survey.md)），再提供一个可离线落地的自研兜底：

- **后端 Relay**：纯 Go 标准库 `net/http` + 纯 Go 的 `go-sql-driver/mysql`；编译为单个静态二进制，内嵌前端。
- **前端**：TypeScript 源码在构建期 `tsc` 编译为单个静态 JS；无框架、无 CDN、无 npm 运行时依赖，离线可开。
- **会话**：本地回环 `127.0.0.1`，按会话持有连接，只读查询默认开启。
- **扩展**：新增数据源只需实现 `driver.Driver` 接口并在注册表登记，HTTP 层与前端不动。

## 功能

- 连接配置本地保存（`~/.thincloud/profiles.json`，权限收敛 0600，密码脱敏回显）
- 数据库 / 表 / 字段按需懒加载浏览，库表名过滤，双击表预览前 100 行
- 只读 SQL 查询、结果分页、当前结果行过滤、列头排序、历史记录（浏览器本地存储）
- 结果导出 CSV（带 BOM，Excel 可直接打开）
- 环境检测脚本与配置管理 CLI
- 完整的适配器扩展指南与单元 / 冒烟测试

## 快速开始

### 方式 A：源码运行（构建机已有 Go 1.23+）

```bash
# 首次先编译前端，再启动后端
( cd web && tsc -p tsconfig.json )
go run .
# 浏览器打开 http://127.0.0.1:8765
```

自定义绑定：

```bash
go run . --host 127.0.0.1 --port 8765
# 或环境变量
THINCLOUD_PORT=8766 go run .
```

### 方式 B：跨平台免安装离线包

提供 Windows x86_64、Linux x86_64/aarch64、macOS x86_64/aarch64 五种离线包，解压即用：

- Windows：解压 `.zip` 后双击包根目录的 `thincloud-console.exe`（无需启动脚本）。
- Linux / macOS：解压 `.tar.gz` 后执行 `./run.sh`。

包内是单个静态二进制：**不装 Go、Python、Node、JRE，不联网、不写系统目录**。重新打包方式见 [`docs/offline-build.md`](docs/offline-build.md)。

### 配置管理 CLI

```bash
# 列出配置（密码脱敏）
python3 skill/thincloud-devkit/scripts/profile.py list

# 新增配置
python3 skill/thincloud-devkit/scripts/profile.py add \
  --name dev-mysql --kind mysql --host 127.0.0.1 --port 3306 \
  --user dev --password '********' --database app

# 删除配置
python3 skill/thincloud-devkit/scripts/profile.py remove --name dev-mysql
```

### 环境检测

```bash
python3 skill/thincloud-devkit/scripts/detect-env.py --json
```

## 仓库结构

```
├── main.go                       # 入口：参数解析、内嵌静态资源、启动服务
├── internal/
│   ├── config/                   # 配置存储与脱敏
│   ├── driver/                   # Driver 接口与归一化结果类型
│   ├── driver/mysql/             # MySQL / MariaDB 适配器
│   ├── registry/                 # 驱动注册表
│   └── server/                   # HTTP 路由、会话、CSV 导出
├── web/
│   ├── src/main.ts               # 前端 TypeScript 源码
│   ├── static/                   # 编译产物：index.html / app.css / main.js
│   └── tsconfig.json
├── legacy/python-console/        # 早期 Python 实现（归档参考，不参与构建）
├── skill/thincloud-devkit/       # 可横向扩展的 Skill 封装
├── docs/                         # 调研、架构、离线打包、扩展文档
├── examples/                     # 连接配置示例
└── scripts/                      # 打包 / 启动脚本
```

## 现成方案 vs 自研兜底

调研结论摘要（详见 [`docs/toolchain-survey.md`](docs/toolchain-survey.md)）：

- **可优先实测**：[dbx](https://github.com/t8y2/dbx)（Tauri 2 + Rust，约 25MB 单二进制，Apache-2.0，覆盖 MySQL 与多种国产库）。
- **有 PHP 环境时**：[Adminer](https://www.adminer.org/) 单文件 Web 管理。
- **命令行补充**：mycli。
- **排除**：DBeaver（Java 堆占用）、MySQL Workbench（重）、Beekeeper / DbGate（Electron 开销）。
- **自研兜底**：本仓库 `internal/`，用于外部二进制无法安装、且无重型运行时的受限环境。

## 安全说明

- 服务仅绑定 `127.0.0.1`，不要改绑对外网卡。
- 配置文件不提交仓库；示例中的密码均为占位符。
- 查询默认只读，写操作 / DDL 被拒绝；放开写操作前必须评估风险。
- 本工具是本地开发控制台，不提供多用户鉴权；团队共享需另加网关与认证。

## 测试

```bash
go test ./...
```

## 路线图

- [ ] PostgreSQL / SQLite 适配器
- [ ] 国产库（达梦、金仓、openGauss、GoldenDB）适配器
- [ ] 查询收藏与多标签页
- [ ] 结果集 JSON 导出、行内数据编辑

## 许可证

[Apache-2.0](LICENSE)
