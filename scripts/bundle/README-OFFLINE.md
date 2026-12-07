# thincloud-console 离线包（Windows x64）

## 特性

- **免安装**：解压即用，不写注册表，不装 Python、不装 pip。
- **纯离线**：运行时不需要联网；数据库驱动（PyMySQL）已内联在 `app/console/vendor`。
- **零额外依赖**：仅使用捆绑的 embeddable Python 3.12 与标准库。

## 使用

1. 解压整个目录，保持 `app/`、`runtime/`、`run.bat` 在同一层级。
2. 双击 `run.bat`（或在命令行执行，可传端口参数：`run.bat --port 8765`）。
3. 浏览器打开 `http://127.0.0.1:8765`。
4. 在页面内新建连接配置，或用 CLI 管理（见下）。

## 目录

```
thincloud-console/
├─ app/
│  ├─ console/          # 后端 + 内联数据库驱动（vendor/pymysql）
│  ├─ web/              # 单页前端（无 CDN、无构建产物）
│  └─ launcher.py       # 离线启动入口
├─ runtime/             # 捆绑的 embeddable Python 3.12（Windows amd64）
├─ run.bat              # 启动脚本
└─ README-OFFLINE.md
```

## 连接配置

配置保存在本机 `%USERPROFILE%\.thincloud\profiles.json`，密码不落仓库、回显脱敏。
也可以用捆绑 Python 执行配置 CLI：

```bat
runtime\python.exe app\launcher.py --help
```

## 排障

| 现象 | 处理 |
| --- | --- |
| 双击后窗口一闪而过 | 在 `cmd` 中运行 `run.bat` 查看报错 |
| 端口被占用 | `run.bat --port 8766` 换端口 |
| 连不上数据库 | 核对 host/port/账号/密码与网络可达性；只读模式仅放行 SELECT/SHOW/DESCRIBE/EXPLAIN |
| 中文乱码 | 连接 `charset` 保持 `utf8mb4`；CSV 导出带 BOM，Excel 可直接打开 |

## 安全说明

服务只监听 `127.0.0.1`，不要把目录或端口暴露到外网。本工具是本地开发控制台，不含多用户鉴权。
