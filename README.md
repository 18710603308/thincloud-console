# thincloud-console

面向**性能受限的信创云桌面 / 瘦终端**的轻量开发工具包与本地 MySQL 控制台：
为 Java、JavaScript/TypeScript、Python 开发挑选低内存工具链，并提供一个无 Electron、无 PHP、无 JRE 捆绑的本地 Web 数据源控制台；数据源以适配器模式组织，可横向扩展到其他数据库。

## 为什么有这个项目

低性能云桌面上，IntelliJ / Eclipse / VS Code 与 DBeaver、Electron 型数据库客户端往往卡顿明显。本仓库先调研现成开源方案（见 [`docs/toolchain-survey.md`](docs/toolchain-survey.md)），再提供一个可离线落地的自研兜底：

- **后端**：Python 标准库 `http.server` + 内联 PyMySQL（纯 Python 驱动，已 vendor，无需 pip），无 Web 框架、无构建步骤。
- **前端**：单文件原生 JS / CSS，无框架、无 CDN 依赖，离线可开。
- **会话**：本地回环 `127.0.0.1`，按会话持有连接，只读查询默认开启。
- **扩展**：新增数据源只需实现 `DBDriver` 接口并注册，HTTP 层与前端不动。

## 功能

- 连接配置本地保存（`~/.thincloud/profiles.json`，权限收敛 0600，密码脱敏回显）
- 数据库 / 表 / 字段按需浏览
- 只读 SQL 查询、结果分页、历史记录（浏览器本地存储）
- 结果导出 CSV（带 BOM，Excel 可直接打开）
- 环境检测脚本与配置管理 CLI
- 完整的适配器扩展指南与单元 / 冒烟测试

## 快速开始

### 方式 A：源码运行（已有 Python 3.8+）

无需 pip 安装，数据库驱动已内联在 `console/vendor`：

```bash
python3 -m console
# 浏览器打开 http://127.0.0.1:8765
```

自定义绑定：

```bash
python3 -m console --host 127.0.0.1 --port 8765
```

### 方式 B：跨平台免安装离线包

提供 Windows x86_64、Linux x86_64/aarch64、macOS x86_64/aarch64 五种离线包，解压即用：

- Windows：解压 `.zip` 后双击 `run.bat`。
- Linux / macOS：解压 `.tar.gz` 后执行 `./run.sh`。

包内捆绑可重定位 CPython 3.12：**不装 Python、不联网、不 pip、不写系统目录**。重新打包方式见 [`docs/offline-build.md`](docs/offline-build.md)。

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
├── console/                  # 后端：HTTP 服务、配置、驱动适配器
│   ├── server.py
│   ├── config.py
│   ├── __main__.py
│   ├── vendor/pymysql/       # 内联纯 Python 驱动（离线，无需 pip）
│   └── drivers/
│       ├── base.py            # DBDriver 接口契约
│       ├── registry.py       # 驱动注册表
│       └── mysql.py          # MySQL / MariaDB 适配器
├── web/index.html            # 单页前端
├── skill/thincloud-devkit/   # 可横向扩展的 Skill 封装
│   ├── SKILL.md
│   ├── scripts/              # 环境检测 / 配置 CLI
│   └── references/           # 工具链选型与扩展指南
├── docs/                     # 调研、架构、离线打包、扩展文档
├── examples/                 # 连接配置示例
├── scripts/
│   ├── run-console.sh         # Linux/mac 启动脚本
│   ├── build-offline-bundle.sh # Windows 离线包构建脚本
│   └── bundle/                # 离线包启动器 / 批处理 / 说明
└── tests/                    # 单元测试 + HTTP 冒烟测试
```

## 现成方案 vs 自研兜底

调研结论摘要（详见 [`docs/toolchain-survey.md`](docs/toolchain-survey.md)）：

- **可优先实测**：[dbx](https://github.com/t8y2/dbx)（Tauri 2 + Rust，约 25MB 单二进制，Apache-2.0，覆盖 MySQL 与多种国产库）。
- **有 PHP 环境时**：[Adminer](https://www.adminer.org/) 单文件 Web 管理。
- **命令行补充**：mycli。
- **排除**：DBeaver（Java 堆占用）、MySQL Workbench（重）、Beekeeper / DbGate（Electron 开销）。
- **自研兜底**：本仓库 `console/`，用于外部二进制无法安装、且无 PHP 的受限环境。

## 安全说明

- 服务仅绑定 `127.0.0.1`，不要改绑对外网卡。
- 配置文件不提交仓库；示例中的密码均为占位符。
- 查询默认只读，写操作 / DDL 被拒绝；放开写操作前必须评估风险。
- 本工具是本地开发控制台，不提供多用户鉴权；团队共享需另加网关与认证。

## 测试

```bash
python3 -m unittest discover -s tests -v
```

## 路线图

- [ ] PostgreSQL / SQLite 适配器
- [ ] 国产库（达梦、金仓、openGauss、GoldenDB）适配器
- [ ] 查询收藏与多标签页
- [ ] 结果集 JSON 导出与简单字段过滤

## 许可证

[Apache-2.0](LICENSE)
