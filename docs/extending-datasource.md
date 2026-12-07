# 新增数据源适配器指南

后端以 `driver.Driver` 接口隔离不同数据库。新增一种数据源（PostgreSQL、SQLite、Oracle、达梦、金仓……）只需实现接口并注册，**不需要改动 `internal/server` 与前端**。

## 1. 实现步骤

1. 在 `internal/driver/` 新建适配器包，例如 `internal/driver/postgres`。
2. 实现 `driver.Driver` 全部方法，构造函数签名为 `func New(p config.Profile) (driver.Driver, error)`。
3. 在 `internal/registry/registry.go` 的 `registry` 表登记构造函数。
4. 在 `examples/profiles.example.json` 补充配置示例。
5. 补 Go 单元测试；驱动依赖写入 `go.mod` 并随 `go mod vendor` 内联。

## 2. 接口契约

```go
package postgres

import (
    "github.com/18710603308/thincloud-console/internal/config"
    "github.com/18710603308/thincloud-console/internal/driver"
)

type Driver struct{ /* 底层连接 */ }

func New(p config.Profile) (driver.Driver, error) { /* 建立连接并 Ping */ }

func (d *Driver) Kind() string                                  { return "postgres" }
func (d *Driver) Close() error                                   { ... }
func (d *Driver) Ping() error                                    { ... }
func (d *Driver) Databases() ([]string, error)                  { ... }
func (d *Driver) Tables(schema string) ([]driver.Table, error)    { ... }
func (d *Driver) Columns(schema, table string) ([]driver.Column, error) { ... }
func (d *Driver) Query(sql string, page, pageSize int, readonly bool) (*driver.QueryResult, error) { ... }
```

### 方法约定

- `New(profile)`：从配置取 `host / port / user / password / database / ...`，建立底层连接并完成存活探测；失败返回错误。
- `Close()`：幂等关闭，吞掉关闭期异常。
- `Ping()`：连接存活探测。
- `Databases()`：返回可访问库 / schema 名称列表；系统库可在驱动侧过滤。
- `Tables(schema)`：返回 `[]driver.Table{Name, Type}`，`Type` 如 `BASE TABLE` / `VIEW`。
- `Columns(schema, table)`：返回 `[]driver.Column`，字段对齐 MySQL 适配器：`Name / Type / Nullable / DefaultValue / Comment / Key`。
- `Query(...)`：返回归一化 `*driver.QueryResult`；`readonly=true` 时必须拒绝写操作与 DDL。

### 结果归一化要求

- 列名来自结果集元数据；行以 `map[string]any` 返回，键为列名。
- 日期时间、Decimal、字节、UUID 等类型需转成 JSON 安全值（参考 `mysql.normalize`）。
- 分页在驱动侧切片；`Total` 为未分页前的总行数，`Truncated` 表示是否触及内存上限。

## 3. 注册示例

```go
// internal/registry/registry.go
import (
    "github.com/.../internal/driver/mysql"
    "github.com/.../internal/driver/postgres"
)

var registry = map[string]driver.Constructor{
    "mysql":   mysql.New,
    "postgres": postgres.New,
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

- [ ] 驱动可在离线环境构建（纯 Go 或提供目标架构静态库），随 `go mod vendor` 内联。
- [ ] 只读模式正确拦截写语句。
- [ ] 特殊类型已序列化，前端网格不会渲染 `[object Object]`。
- [ ] 错误信息可读懂，不把连接串 / 密码回显给前端。
- [ ] 测试覆盖：注册成功、未知类型报错、类型序列化、健康检查。

## 6. 已登记数据源

| kind | 适配器 | 驱动依赖 | 状态 |
| --- | --- | --- | --- |
| `mysql` | `internal/driver/mysql` | go-sql-driver/mysql（纯 Go） | 已实现 |
| `postgres` | — | pgx / lib/pq | 规划中 |
| `sqlite` | — | 纯 Go SQLite 驱动 | 规划中 |
| `dm`（达梦） | — | 达梦官方 Go 驱动 | 规划中 |
