# 本地控制台：架构说明

## 1. 设计目标

- **轻量**：不捆绑 JRE / Chromium / PHP / Python 运行时；后端是单个纯 Go 静态二进制，前端是编译后的静态 JS/CSS，内嵌在二进制里。
- **高效**：本地回环通信、结果分页、按需加载库表结构；常驻进程只有一个 Relay 进程。
- **可扩展**：数据源通过适配器接口隔离，新增数据库类型不改 HTTP 层与前端。
- **可落地**：纯离线、免安装、跨平台交叉编译；配置文件本地保存、权限收敛。

## 2. 分层

```
web/static/index.html      前端页面：配置管理 / 库表树 / SQL 编辑器 / 结果网格 / 导出
web/src/main.ts            前端 TypeScript 源码（tsc 编译为 static/main.js）
        │  HTTP + JSON（仅 127.0.0.1）
internal/server            路由、会话管理、请求校验、CSV 导出、静态资源托管
        │  依赖抽象接口
internal/driver            Driver 适配器契约 + QueryResult 归一化结果
        │
internal/driver/mysql       MySQL / MariaDB 适配器（go-sql-driver/mysql，纯 Go）
internal/registry          驱动注册表（新增数据源在此登记）
internal/config            连接配置本地存储（~/.thincloud/profiles.json）
```

## 3. HTTP API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/health` | 健康检查 |
| GET | `/api/profiles` | 列出配置（密码已脱敏） |
| PUT | `/api/profiles/<name>` | 保存 / 更新配置 |
| DELETE | `/api/profiles/<name>` | 删除配置 |
| POST | `/api/sessions` | 按配置名或内联配置建立会话 |
| DELETE | `/api/sessions/<sid>` | 断开会话并释放连接 |
| GET | `/api/sessions/<sid>/databases` | 列出数据库 |
| GET | `/api/sessions/<sid>/tables?schema=` | 列出库内表 / 视图 |
| GET | `/api/sessions/<sid>/columns?schema=&table=` | 表字段描述 |
| POST | `/api/sessions/<sid>/query` | 执行只读查询，返回分页结果 |
| GET | `/api/sessions/<sid>/export?sql=` | 结果导出 CSV（带 BOM，Excel 可直接打开） |

## 4. 会话与并发模型

- 每个会话持有一个驱动实例（即一条底层连接）。
- 会话级锁保证同一连接串行使用，避免连接被并发请求破坏。
- 进程内会话表随进程退出释放；不做连接池（本地单人控制台，保持简单）。

## 5. 安全边界

- 服务只绑定 `127.0.0.1`，不要改绑到 `0.0.0.0` 或网卡地址。
- 配置文件写入后收敛为属主读写（POSIX 0600）；密码不进入前端日志、不提交仓库。
- 查询接口默认 **只读模式**：仅放行 `SELECT / SHOW / DESCRIBE / EXPLAIN / WITH`，写操作与 DDL 被拒绝。
- 本工具是本地开发控制台，不提供多用户鉴权；如需团队共享，应另加网关与认证，不要直接暴露。

## 6. 性能取舍

- 结果集在服务端分页切片；单查询最多拉取 `maxRows`（5000）行进内存，超出置 `truncated`。
- 表结构按需懒加载（点库才查表，点表才查列）。
- 前端无框架、无 CDN 依赖；TS 在构建期编译为单个静态 JS，目标机不需要 Node。
- 不做 ORM、不做查询计划可视化、不做 AI 助手，控制功能面以保轻量。

## 7. 目录结构

```
thincloud-console/
├── main.go                       # 入口：解析参数、内嵌静态资源、启动 HTTP 服务
├── internal/
│   ├── config/                   # 配置存储与脱敏
│   ├── driver/                   # Driver 接口、Table/Column/QueryResult 类型
│   ├── driver/mysql/             # MySQL 适配器
│   ├── registry/                 # 驱动注册表
│   └── server/                   # HTTP 路由与会话
├── web/
│   ├── src/main.ts               # 前端 TS 源码
│   ├── static/                   # 编译产物：index.html / app.css / main.js
│   └── tsconfig.json
├── legacy/python-console/        # 早期 Python 实现（归档参考，不参与构建）
├── scripts/                      # 打包 / 启动脚本
├── skill/thincloud-devkit/       # 可横向扩展的 Skill 封装
├── docs/                          # 调研、架构、扩展文档
└── examples/                     # 配置示例
```
