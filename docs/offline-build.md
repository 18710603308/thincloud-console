# 纯离线免安装包构建说明

## 两种离线形态

| 形态 | 前提 | 适用 |
| --- | --- | --- |
| 源码离线版 | 目标机已有 Python 3.8+ | 开发机本来就装了 Python；驱动已内联，无需 pip |
| Windows x64 免安装包 | 无 | 目标机未装 Python / 禁止安装软件；解压即用 |

## 1. 依赖内联策略

- **后端运行时**：仅 Python 标准库（`http.server`、`json`、`pathlib`、`csv`、`sqlite3` 未使用等）。
- **数据库驱动**：PyMySQL 2.2.8 为纯 Python 实现，已复制到 `console/vendor/pymysql/`；`console/drivers/mysql.py` 启动时把 vendor 目录插入 `sys.path` 首位，优先使用内联副本。
- **前端**：`web/index.html` 单文件，原生 JS/CSS，无框架、无 CDN、无构建产物。
- **无安装步骤**：不写注册表、不创建开始菜单、不依赖系统 `site-packages`。

## 2. 构建 Windows x64 离线包

构建机需要 `bash`、`curl`、`unzip`、`zip`（Linux/macOS/WSL 均可）：

```bash
bash scripts/build-offline-bundle.sh
```

产物：

```
dist/
├── thincloud-console-windows-x64/thincloud-console/
│   ├── app/
│   │   ├── console/        # 后端 + vendor/pymysql
│   │   ├── web/           # 单页前端
│   │   └── launcher.py     # 离线启动入口
│   ├── runtime/            # 捆绑 embeddable Python 3.12.10 amd64
│   ├── run.bat
│   └── README-OFFLINE.md
└── thincloud-console-windows-x64.zip
```

### 包内运行时说明

- `runtime/` 来自 python.org 官方 `python-3.12.10-embed-amd64.zip`，仅含运行所需解释器与标准库压缩包，不含 pip。
- `launcher.py` 显式把 `app/` 加入 `sys.path`，不依赖 `PYTHONPATH` 或 `site-packages`。
- 目标机需有 Windows 通用 VC 运行时（Windows 10/11 通常已自带）。

## 3. 目标机使用

1. 解压 zip，保持 `app/`、`runtime/`、`run.bat` 同级。
2. 双击 `run.bat`；命令行可传参：`run.bat --port 8766`。
3. 浏览器访问 `http://127.0.0.1:8765`。
4. 连接配置保存在 `%USERPROFILE%\.thincloud\profiles.json`。

## 4. 校验清单

- [ ] 隔离模式启动：`python3 -I app/launcher.py` 能返回 `/api/health`。
- [ ] 包内不出现 `pip`、`site-packages` 第三方目录、CDN 链接。
- [ ] 离线断网状态下可打开前端并完成本地连接（数据库可达前提下）。
- [ ] 压缩包可重复解压，目录层级不被破坏。

## 5. 更换 Python 版本 / 架构

编辑 `scripts/build-offline-bundle.sh` 顶部的 `EMBED_URL` 与 `EMBED` 文件名：

- 换版本：替换为对应 `python-3.12.x-embed-amd64.zip`。
- 换架构：改用 `embed-arm64.zip`（需目标 Windows ARM 环境验证）。
- Linux 免安装包：可改用静态打包的 Python 发行版，或直接分发源码离线版（前提是目标机已有 Python）。

## 6. 安全边界

- 离线包不内置任何数据库账号密码；配置首次使用时在页面内填写。
- 服务只监听 `127.0.0.1`，不要把 `runtime/python.exe` 或端口暴露到外网。
- 分发前核对 `runtime/` 来源为 python.org 官方包，校验压缩包完整性。
