# 自研兜底控制台：架构说明

## 1. 设计目标

- **轻量**：不捆绑 JRE / Chromium / PHP；后端仅依赖 Python 标准库 + 纯 Python 的 PyMySQL；前端单文件原生 JS，无构建步骤。
- **高效**：本地回环通信、结果分页、按需加载库表结构、常驻进程只有一个 Python 解释器。
- **可扩展**：数据源通过适配器接口隔离，新增数据库类型不改 HTTP 层与前端。
- **可落地**：支持离线安装（PyMySQL 纯 Python wheel），配置文件本地保存、权限收敛。

## 2. 分层

```
web/index.html            单页前端：配置管理 / 库表树 / SQL 编辑器 / 结果网格 / 导出
        │  HTTP + JSON（仅 127.0.0.1）
console/server.py         路由、会话管理、请求校验、CSV 导出、静态页托管
        │  依赖抽象接口
console/drivers/base.py    DBDriver 适配器契约 + QueryResult 归一化结果
        │
console/drivers/mysql.py   MySQL / MariaDB 适配器（PyMySQL）
console/drivers/registry.py 驱动注册表（新增数据源在此登记）
console/config.py          连接配置本地存储（~/.thincloud/profiles.json）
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
- 会话级锁保证同一连接串行使用，避免驱动/连接被并发请求破坏。
- 进程内会话表随进程退出释放；不做连接池（本地单人控制台，保持简单）。

## 5. 安全边界

- 服务只绑定 `127.0.0.1`，不要改绑到 `0.0.0.0` 或网卡地址。
- 配置文件写入后收敛为属主读写（POSIX 0600）；密码不进入前端日志、不提交仓库。
- 查询接口默认 **只读模式**：仅放行 `SELECT / SHOW / DESCRIBE / EXPLAIN / WITH`，写操作与 DDL 被拒绝。
- 本工具是本地开发控制台，不提供多用户鉴权；如需团队共享，应另加网关与认证，不要直接暴露。

## 6. 性能取舍

- 结果集在服务端分页切片，避免大结果集一次性进内存与浏览器。
- 表结构按需懒加载（点库才查表，点表才查列）。
- 前端无框架、无打包、无 CDN 依赖，离线可开。
- 不做 ORM、不做查询计划可视化、不做 AI 助手，控制功能面以保轻量。

## 7. 目录结构

```
thincloud-console/
├── console/              # 后端包
│   ├── server.py
│   ├── config.py
│   ├── __main__.py       # python -m console
│   └── drivers/
│       ├── base.py
│       ├── registry.py
│       └── mysql.py
├── web/index.html        # 单页前端
├── scripts/              # 运维 / 环境检测脚本
├── skill/thincloud-devkit/  # 可横向扩展的 Skill 封装
├── docs/                 # 调研、架构、扩展文档
├── examples/             # 配置示例
└── tests/                # 单元 + HTTP 冒烟测试
```
