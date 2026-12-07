# thincloud-console 离线包（跨平台）

## 特性

- **免安装**：解压即用，不写注册表 / 系统目录，不装 Python、不装 pip。
- **纯离线**：运行时不需要联网；数据库驱动（PyMySQL）已内联在 `app/console/vendor`。
- **零额外依赖**：仅使用捆绑的可重定位 CPython 3.12 与标准库。

## 支持的平台

| 包 | 系统 / 架构 | 启动方式 |
| --- | --- | --- |
| `thincloud-console-windows-x86_64.zip` | Windows x86_64 | 双击 `run.bat` |
| `thincloud-console-linux-x86_64.tar.gz` | Linux x86_64（glibc） | 执行 `./run.sh` |
| `thincloud-console-linux-aarch64.tar.gz` | Linux ARM64（glibc） | 执行 `./run.sh` |
| `thincloud-console-macos-x86_64.tar.gz` | macOS Intel | 执行 `./run.sh` |
| `thincloud-console-macos-aarch64.tar.gz` | macOS Apple Silicon | 执行 `./run.sh` |

## 使用

1. 解压对应平台的压缩包，保持 `app/`、`runtime/`、启动脚本在同一层级。
2. 启动：
   - Windows：双击 `run.bat`（命令行可传参：`run.bat --port 8765`）。
   - Linux / macOS：`./run.sh`（可传参：`./run.sh --port 8765`）。
3. 浏览器打开 `http://127.0.0.1:8765`。
4. 在页面内新建连接配置，或使用配置 CLI（见仓库 Skill）。

## 目录

```
thincloud-console/
├─ app/
│  ├─ console/          # 后端 + 内联数据库驱动（vendor/pymysql）
│  ├─ web/              # 单页前端（无 CDN、无构建产物）
│  └─ launcher.py       # 离线启动入口
├─ runtime/             # 捆绑的可重定位 CPython 3.12
├─ run.bat / run.sh     # 启动脚本（按平台二选一）
└─ README-OFFLINE.md
```

## 排障

| 现象 | 处理 |
| --- | --- |
| 双击后窗口一闪而过 | 在终端中运行 `run.bat` / `./run.sh` 查看报错 |
| 端口被占用 | 加 `--port 8766` 换端口 |
| Linux 提示 glibc 不兼容 | 选用 musl 构建或在匹配 glibc 的发行版运行（见 `docs/offline-build.md`） |
| macOS 提示无法打开 | 系统设置 → 隐私与安全性 → 允许已识别开发者；或 `chmod +x run.sh` |
| 连不上数据库 | 核对 host/port/账号/密码与网络可达性；只读模式仅放行 SELECT/SHOW/DESCRIBE/EXPLAIN |
| 中文乱码 | 连接 `charset` 保持 `utf8mb4`；CSV 导出带 BOM，Excel 可直接打开 |

## 安全说明

服务只监听 `127.0.0.1`，不要把目录或端口暴露到外网。本工具是本地开发控制台，不含多用户鉴权。
