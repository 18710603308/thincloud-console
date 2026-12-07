# 纯离线免安装包构建说明（跨平台）

## 1. 形态

单个纯 Go 静态二进制内嵌编译后的前端（HTML/CSS/JS）与 MySQL 驱动：

- **无运行时依赖**：不捆绑 JRE、Python、Node、PHP、Chromium。
- **纯离线**：运行时不联网；Go 依赖在构建期 `go mod vendor` 内联。
- **免安装**：解压即用，不写注册表 / 系统目录。
- **跨平台**：`CGO_ENABLED=0` 交叉编译，一套源码出五个目标包。

## 2. 构建机前提

| 工具 | 用途 |
| --- | --- |
| Go 1.23+ | 后端编译与交叉编译 |
| Node + `tsc` 6.x | 前端 TypeScript 编译为静态 JS（仅构建期需要，目标机不需要） |
| `bash` / `tar` | 打包脚本与 Unix 归档 |
| `zip` | Windows 包归档（Linux/macOS/WSL 均可构建） |

## 3. 支持的目标平台

| 目标包 | GOOS / GOARCH | 归档 | 启动 |
| --- | --- | --- | --- |
| `thincloud-console-windows-x86_64` | `windows/amd64` | `.zip` | 双击 `thincloud-console.exe` |
| `thincloud-console-linux-x86_64` | `linux/amd64` | `.tar.gz` | `./run.sh` |
| `thincloud-console-linux-aarch64` | `linux/arm64` | `.tar.gz` | `./run.sh` |
| `thincloud-console-macos-x86_64` | `darwin/amd64` | `.tar.gz` | `./run.sh` |
| `thincloud-console-macos-aarch64` | `darwin/arm64` | `.tar.gz` | `./run.sh` |

## 4. 构建

```bash
# 构建全部目标
bash scripts/build-offline-bundle.sh

# 只构建指定目标（可多个）
bash scripts/build-offline-bundle.sh linux-x86_64 macos-aarch64
```

脚本流程：

1. `tsc -p web/tsconfig.json`：把 `web/src/main.ts` 编译到 `web/static/main.js`。
2. `go mod vendor`：内联 Go 依赖（go-sql-driver/mysql 及其传递依赖）。
3. 逐目标 `GOOS/GOARCH` 交叉编译，`CGO_ENABLED=0`，`-ldflags "-s -w"` 去符号表与调试信息，`-trimpath` 去除构建机路径。
4. 组装 bundle 并归档到 `dist/`。

产物布局：

```
dist/
├── <target>/thincloud-console/
│   ├── thincloud-console.exe # Windows 静态二进制（包根目录，双击运行）
│   ├── bin/console           # Linux / macOS 静态二进制
│   ├── run.sh                # Linux / macOS 启动脚本
│   └── README-OFFLINE.md
└── thincloud-console-<target>.<zip|tar.gz>
```

## 5. 目标机使用

1. 解压对应平台的压缩包；Windows 包根目录即为可执行 `thincloud-console.exe`，Unix 包保持 `bin/` 与 `run.sh` 同级。
2. 启动：Windows 双击 `thincloud-console.exe`；Linux/macOS 执行 `./run.sh`。可传参换端口：`--port 8766`，或设环境变量 `THINCLOUD_PORT`。
3. 启动后自动打开浏览器 `http://127.0.0.1:8765`；未自动打开时手动访问。
4. 连接配置保存在用户目录：Linux/macOS `~/.thincloud/profiles.json`，Windows `%USERPROFILE%\.thincloud\profiles.json`，可用 `THINCLOUD_CONFIG_DIR` 改路径。

## 6. 校验清单

- [ ] 本机可执行目标：启动二进制，`/api/health` 返回 `{"ok": true}`，首页 / `main.js` / `app.css` 均 200。
- [ ] 包内不出现 Node_modules、Python site-packages、CDN 链接；Go 依赖来自 `vendor/`。
- [ ] 离线断网状态下可打开前端并完成本地连接（数据库可达前提下）。
- [ ] 压缩包可重复解压，目录层级不被破坏。
- [ ] 非本机架构包：至少校验归档完整性、二进制架构（`file`）与启动脚本引用一致；首次在目标真机冒烟。

## 7. 平台注意事项

- **Linux**：纯 Go 静态链接，不依赖 glibc 版本；Alpine 等 musl 发行版同样可运行。
- **macOS 隔离属性**：解压后若被 Gatekeeper 拦截，到「隐私与安全性」允许，或 `chmod +x run.sh` 后在终端运行。
- **Windows**：PE 二进制无需额外 VC 运行库；SmartScreen 首次拦截可选择仍要运行。

## 8. 新增目标架构

1. 在 `scripts/build-offline-bundle.sh` 的 `build_target` 分支增加 `GOOS/GOARCH` 映射。
2. 确认 Go 标准库支持该目标（`go tool dist list`）。
3. 如需 armv7 / riscv64 / s390x 等，按同一流程追加并在真机冒烟。

## 9. 安全边界

- 离线包不内置任何数据库账号密码；配置首次使用时在页面内填写。
- 服务只监听 `127.0.0.1`，不要把二进制或端口暴露到外网。
- 分发前核对归档完整性与二进制架构。
