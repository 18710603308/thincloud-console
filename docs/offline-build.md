# 纯离线免安装包构建说明（跨平台）

## 两种离线形态

| 形态 | 前提 | 适用 |
| --- | --- | --- |
| 源码离线版 | 目标机已有 Python 3.8+ | 开发机本来就装了 Python；驱动已内联，无需 pip |
| 跨平台免安装包 | 无 | 目标机未装 Python / 禁止安装软件；解压即用，捆绑可重定位 CPython 3.12 |

## 1. 依赖内联策略

- **后端运行时**：仅 Python 标准库（`http.server`、`json`、`pathlib`、`csv` 等）。
- **数据库驱动**：PyMySQL 2.2.8 为纯 Python 实现，已复制到 `console/vendor/pymysql/`；`console/drivers/mysql.py` 启动时把 vendor 目录插入 `sys.path` 首位，优先使用内联副本。
- **前端**：`web/index.html` 单文件，原生 JS/CSS，无框架、无 CDN、无构建产物。
- **无安装步骤**：不写注册表、不创建开始菜单、不依赖系统 `site-packages`。

## 2. 支持的目标平台

| 目标包 | 系统 / 架构 | target triple | 归档 | 启动 |
| --- | --- | --- | --- | --- |
| `thincloud-console-windows-x86_64` | Windows x86_64 | `x86_64-pc-windows-msvc` | `.zip` | `run.bat` |
| `thincloud-console-linux-x86_64` | Linux x86_64（glibc） | `x86_64-unknown-linux-gnu` | `.tar.gz` | `./run.sh` |
| `thincloud-console-linux-aarch64` | Linux ARM64（glibc） | `aarch64-unknown-linux-gnu` | `.tar.gz` | `./run.sh` |
| `thincloud-console-macos-x86_64` | macOS Intel | `x86_64-apple-darwin` | `.tar.gz` | `./run.sh` |
| `thincloud-console-macos-aarch64` | macOS Apple Silicon | `aarch64-apple-darwin` | `.tar.gz` | `./run.sh` |

运行时来自 [python-build-standalone](https://github.com/astral-sh/python-build-standalone) 发布 `20261201` 的 CPython `3.12.16` `install_only` 可重定位包；许可证沿用 CPython 的 PSF-2.0 / Apache-2.0，包内自带许可文本。

## 3. 构建

构建机需要 `bash`、`curl`、`tar`，Windows 包还需要 `zip`（Linux/macOS/WSL 均可构建）。

```bash
# 构建全部目标
bash scripts/build-offline-bundle.sh

# 只构建指定目标（可多个）
bash scripts/build-offline-bundle.sh linux-x86_64 macos-aarch64
```

产物落在 `dist/`：

```
dist/
├── <target>/thincloud-console/
│   ├── app/
│   │   ├── console/        # 后端 + vendor/pymysql
│   │   ├── web/            # 单页前端
│   │   └── launcher.py     # 离线启动入口
│   ├── runtime/            # 捆绑的可重定位 CPython 3.12
│   ├── run.bat / run.sh    # 启动脚本（按平台二选一）
│   └── README-OFFLINE.md
└── thincloud-console-<target>.<zip|tar.gz>
```

### 启动器约定

- Unix：`runtime/bin/python3 app/launcher.py`。
- Windows：`runtime\python.exe app\launcher.py`。
- `launcher.py` 显式把 `app/` 加入 `sys.path`，不依赖 `PYTHONPATH` 或 `site-packages`。

## 4. 目标机使用

1. 解压对应平台的压缩包，保持 `app/`、`runtime/`、启动脚本同级。
2. 启动：Windows 双击 `run.bat`；Linux/macOS 执行 `./run.sh`。可传参换端口：`--port 8766`。
3. 浏览器访问 `http://127.0.0.1:8765`。
4. 连接配置保存在用户目录：Linux/macOS `~/.thincloud/profiles.json`，Windows `%USERPROFILE%\.thincloud\profiles.json`。

## 5. 校验清单

- [ ] 本机可执行目标：用捆绑 `runtime` 解释器启动 `app/launcher.py`，`/api/health` 返回 `{"ok": true}`，首页 200。
- [ ] 包内不出现第三方 `site-packages` 目录、CDN 链接；驱动来自 `app/console/vendor`。
- [ ] 离线断网状态下可打开前端并完成本地连接（数据库可达前提下）。
- [ ] 压缩包可重复解压，目录层级不被破坏。
- [ ] 非本机架构包：至少校验归档完整性、二进制路径与启动脚本引用一致；首次在目标真机冒烟。

## 6. 平台注意事项

- **Linux glibc**：默认构建基于 `unknown-linux-gnu`（glibc）；Alpine 等 musl 发行版需改用 `unknown-linux-musl` 资产，在脚本 `triple_for` 中调整。
- **macOS 隔离属性**：解压后若被 Gatekeeper 拦截，到「隐私与安全性」允许，或 `chmod +x run.sh` 后在终端运行。
- **Windows VC 运行时**：Windows 10/11 通常已自带通用 VC 运行库。

## 7. 新增目标架构

1. 在 `scripts/build-offline-bundle.sh` 的 `triple_for` 增加 `target -> triple` 映射。
2. 确认 python-build-standalone 对应资产存在于同版本发布页。
3. 如需 musl / armv7 / riscv64 / s390x 等，按同一流程追加。

## 8. 安全边界

- 离线包不内置任何数据库账号密码；配置首次使用时在页面内填写。
- 服务只监听 `127.0.0.1`，不要把运行时解释器或端口暴露到外网。
- 分发前核对 `runtime/` 来源为官方发布包，校验归档完整性。
