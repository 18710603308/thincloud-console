# thincloud-console 离线包（跨平台）

## 特性

- **免安装**：解压即用，不写注册表 / 系统目录，不装 JRE、Python、Node。
- **纯离线**：运行时不需要联网；前端已编译内嵌，MySQL 驱动为纯 Go 静态链接。
- **零额外依赖**：单个静态二进制，CGO 关闭，跨平台交叉编译。

## 支持的平台

| 包 | 系统 / 架构 | 启动方式 |
| --- | --- | --- |
| `thincloud-console-windows-x86_64.zip` | Windows x86_64 | 双击包根目录的 `thincloud-console.exe` |
| `thincloud-console-linux-x86_64.tar.gz` | Linux x86_64（glibc） | 执行 `./run.sh` |
| `thincloud-console-linux-aarch64.tar.gz` | Linux ARM64（glibc） | 执行 `./run.sh` |
| `thincloud-console-macos-x86_64.tar.gz` | macOS Intel | 执行 `./run.sh` |
| `thincloud-console-macos-aarch64.tar.gz` | macOS Apple Silicon | 执行 `./run.sh` |

## 使用

### Windows

1. 解压 zip，保持目录结构不变。
2. **双击 `thincloud-console.exe`**：启动本地服务并自动打开浏览器 `http://127.0.0.1:8765`。
3. 弹出的黑色控制台窗口显示监听地址；**关闭该窗口即停止服务**。
4. 需要换端口时，在 cmd 中运行 `thincloud-console.exe --port 8766`，或设环境变量 `THINCLOUD_PORT`。

### Linux / macOS

1. 解压压缩包，保持 `bin/` 与 `run.sh` 同级。
2. 执行 `./run.sh`（可传参：`./run.sh --port 8765`）。
3. 浏览器访问 `http://127.0.0.1:8765`。

在页面内新建连接配置，或使用配置 CLI（见仓库 Skill）。

## 目录

```
thincloud-console/
├─ thincloud-console.exe   # Windows 静态二进制（包根目录，双击运行）
├─ bin/console            # Linux / macOS 静态二进制
├─ run.sh                 # Linux / macOS 启动脚本
└─ README-OFFLINE.md
```

## 排障

| 现象 | 处理 |
| --- | --- |
| 双击 exe 后窗口一闪而过 | 在 cmd 中进入目录运行 `thincloud-console.exe`，查看报错信息 |
| SmartScreen 提示无法打开 | 选择「仍要运行」；或右键 exe → 属性 → 解除锁定 |
| 端口被占用 | 加 `--port 8766` 换端口，或设环境变量 `THINCLOUD_PORT` |
| Linux 提示 glibc 不兼容 | 纯 Go 静态链接，通常不依赖 glibc；如仍报错，在匹配发行版运行 |
| macOS 提示无法打开 | 系统设置 → 隐私与安全性 → 允许已识别开发者；或 `chmod +x run.sh` |
| 连不上数据库 | 核对 host/port/账号/密码与网络可达性；只读模式仅放行 SELECT/SHOW/DESCRIBE/EXPLAIN |
| 中文乱码 | 连接 `charset` 保持 `utf8mb4`；CSV 导出带 BOM，Excel 可直接打开 |

## 安全说明

服务只监听 `127.0.0.1`，不要把目录或端口暴露到外网。本工具是本地开发控制台，不含多用户鉴权。
