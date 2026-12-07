# 新增数据源适配器指南

后端以 `DBDriver` 接口隔离不同数据库。新增一种数据源（PostgreSQL、SQLite、Oracle、达梦、金仓……）只需实现接口并注册，**不需要改动 `server.py` 与前端**。

## 1. 实现步骤

1. 在 `console/drivers/` 新建适配器模块，例如 `postgres.py`。
2. 继承 `console.drivers.base.DBDriver`，实现全部抽象方法。
3. 在 `console/drivers/registry.py` 导入并加入 `DRIVERS` 注册表。
4. 在 `examples/profiles.example.json` 补充配置示例。
5. 补单元测试；如驱动需要额外依赖，写入 `requirements.txt` 并注明离线 wheel 来源。
6. 在本文档登记该数据源的连接参数与已知限制。

## 2. 接口契约

```python
from console.drivers.base import DBDriver, QueryResult

class PostgresDriver(DBDriver):
    driver_name = "postgres"

    def connect(self, profile: dict) -> None: ...
    def close(self) -> None: ...
    def ping(self) -> bool: ...
    def databases(self) -> list[str]: ...
    def tables(self, schema: str) -> list[dict[str, str]]: ...
    def columns(self, schema: str, table: str) -> list[dict]: ...
    def run_query(self, sql, params=None, page=1, page_size=100, readonly=True) -> QueryResult: ...
```

### 方法约定

- `connect(profile)`：从配置字典取 `host / port / user / password / database / ...`，建立底层连接；重复调用应先关闭旧连接。
- `close()`：幂等关闭，吞掉关闭期异常。
- `ping()`：连接存活探测，允许安全重连。
- `databases()`：返回可访问库 / schema 名称列表；系统库可在驱动侧过滤。
- `tables(schema)`：返回 `[{"name": ..., "type": "BASE TABLE" | "VIEW"}, ...]`。
- `columns(schema, table)`：返回字段描述，字段名建议对齐 MySQL 适配器：`name / type / nullable / default_value / comment / key`。
- `run_query(...)`：返回归一化的 `QueryResult`；`readonly=True` 时必须拒绝写操作与 DDL。

### 结果归一化要求

- 列名来自游标元数据；行以字典返回，键为列名。
- 日期时间、Decimal、字节、UUID 等类型需转成 JSON 安全值（参考 `mysql.json_safe`）。
- 分页在驱动侧切片；`total` 为未分页前的总行数，`truncated` 表示是否存在更多页。

## 3. 注册示例

```python
# console/drivers/registry.py
from .base import DBDriver
from .mysql import MysqlDriver
from .postgres import PostgresDriver

DRIVERS: dict[str, type[DBDriver]] = {
    MysqlDriver.driver_name: MysqlDriver,
    PostgresDriver.driver_name: PostgresDriver,
}
```

## 4. 配置示例

```json
{
  "pg-dev": {
    "kind": "postgres",
    "host": "127.0.0.1",
    "port": 5432,
    "user": "dev",
    "password": "changeme",
    "database": "app"
  }
}
```

## 5. 扩展检查清单

- [ ] 驱动可在离线环境安装（纯 Python 或提供目标架构 wheel / 二进制）。
- [ ] 只读模式正确拦截写语句。
- [ ] 特殊类型已序列化，前端网格不会渲染 `[object Object]`。
- [ ] 错误信息可读懂，不把连接串 / 密码回显给前端。
- [ ] 测试覆盖：注册成功、未知类型报错、类型序列化、健康检查。

## 6. 已登记数据源

| kind | 适配器 | 驱动依赖 | 状态 |
| --- | --- | --- | --- |
| `mysql` | `console/drivers/mysql.py` | PyMySQL（纯 Python） | 已实现 |
| `postgres` | — | psycopg / psycopg2-binary | 规划中 |
| `sqlite` | — | 标准库 `sqlite3` | 规划中 |
| `dm`（达梦） | — | 达梦官方 Python 驱动 | 规划中 |
