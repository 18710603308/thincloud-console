# 新增数据源适配器指南

后端以 `DBDriver` 接口隔离数据库类型。新增数据源不改 HTTP 层与前端。

## 步骤

1. 在 `console/drivers/` 新建适配器模块（如 `postgres.py`），继承 `DBDriver`。
2. 实现全部抽象方法（见下）。
3. 在 `console/drivers/registry.py` 导入并加入 `DRIVERS`。
4. 在 `examples/profiles.example.json` 补配置示例。
5. 补单元测试；额外依赖写入 `requirements.txt` 并注明离线安装方式。

## 接口契约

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

### 约定

- `connect`：重复调用先关闭旧连接；从 profile 取连接参数。
- `close`：幂等，关闭异常吞掉。
- `databases`：可访问库 / schema；系统库可在驱动侧过滤。
- `tables`：`[{"name": ..., "type": "BASE TABLE" | "VIEW"}, ...]`。
- `columns`：字段名对齐 MySQL 适配器：`name / type / nullable / default_value / comment / key`。
- `run_query`：返回归一化 `QueryResult`；`readonly=True` 必须拒绝写操作与 DDL。

### 结果归一化

- 行以字典返回，键为列名。
- 日期时间、Decimal、字节、UUID 转 JSON 安全值（参考 `mysql.json_safe`）。
- `total` 为未分页总行数；`truncated` 表示是否还有更多页。

## 注册

```python
# console/drivers/registry.py
from .mysql import MysqlDriver
from .postgres import PostgresDriver

DRIVERS = {
    MysqlDriver.driver_name: MysqlDriver,
    PostgresDriver.driver_name: PostgresDriver,
}
```

## 检查清单

- [ ] 驱动可在目标环境离线安装。
- [ ] 只读模式正确拦截写语句。
- [ ] 特殊类型已序列化，前端不渲染 `[object Object]`。
- [ ] 错误信息不回显连接串 / 密码。
- [ ] 覆盖：注册成功、未知类型报错、类型序列化、健康检查。

## 已登记数据源

| kind | 适配器 | 依赖 | 状态 |
| --- | --- | --- | --- |
| `mysql` | `console/drivers/mysql.py` | PyMySQL（纯 Python） | 已实现 |
| `postgres` | — | psycopg / psycopg2-binary | 规划中 |
| `sqlite` | — | 标准库 `sqlite3` | 规划中 |
| `dm`（达梦） | — | 达梦官方 Python 驱动 | 规划中 |
