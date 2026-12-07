# 新增数据源适配器指南

后端以 `driver.Driver` 接口隔离数据库类型。新增数据源不改 HTTP 层与前端。

## 步骤

1. 在 `internal/driver/<kind>/` 新建适配器包，实现 `driver.Driver`。
2. 实现全部方法；构造函数签名 `func New(p config.Profile) (driver.Driver, error)`。
3. 在 `internal/registry/registry.go` 的 `registry` 表登记构造函数。
4. 在 `examples/profiles.example.json` 补配置示例。
5. 补 Go 测试；驱动依赖写入 `go.mod` 并随 `go mod vendor` 内联。

## 接口契约

```go
package postgres

import (
    "github.com/18710603308/thincloud-console/internal/config"
    "github.com/18710603308/thincloud-console/internal/driver"
)

type Driver struct{ /* 底层连接 */ }

func New(p config.Profile) (driver.Driver, error) { /* 连接 + Ping */ }

func (d *Driver) Kind() string                                  { return "postgres" }
func (d *Driver) Close() error                                   { ... }
func (d *Driver) Ping() error                                    { ... }
func (d *Driver) Databases() ([]string, error)                  { ... }
func (d *Driver) Tables(schema string) ([]driver.Table, error)    { ... }
func (d *Driver) Columns(schema, table string) ([]driver.Column, error) { ... }
func (d *Driver) Query(sql string, page, pageSize int, readonly bool) (*driver.QueryResult, error) { ... }
```

### 约定

- `New(profile)`：重复调用先关闭旧连接；从 profile 取连接参数。
- `Close()`：幂等，关闭异常吞掉。
- `Databases()`：可访问库 / schema；系统库可在驱动侧过滤。
- `Tables()`：`[]driver.Table{Name, Type}`，`Type` 如 `BASE TABLE` / `VIEW`。
- `Columns()`：字段对齐 MySQL 适配器：`Name / Type / Nullable / DefaultValue / Comment / Key`。
- `Query()`：返回归一化 `*driver.QueryResult`；`readonly=true` 必须拒绝写操作与 DDL。

### 结果归一化

- 行以 `map[string]any` 返回，键为列名。
- 日期时间、Decimal、字节、UUID 转 JSON 安全值（参考 `mysql.normalize`）。
- `Total` 为未分页总行数；`Truncated` 表示是否触及内存上限。

## 注册

```go
// internal/registry/registry.go
var registry = map[string]driver.Constructor{
    "mysql":    mysql.New,
    "postgres": postgres.New,
}
```

## 检查清单

- [ ] 驱动可在目标环境离线构建（纯 Go 或静态库），随 `go mod vendor` 内联。
- [ ] 只读模式正确拦截写语句。
- [ ] 特殊类型已序列化，前端不渲染 `[object Object]`。
- [ ] 错误信息不回显连接串 / 密码。
- [ ] 覆盖：注册成功、未知类型报错、类型序列化、健康检查。

## 已登记数据源

| kind | 适配器 | 依赖 | 状态 |
| --- | --- | --- | --- |
| `mysql` | `internal/driver/mysql` | go-sql-driver/mysql（纯 Go） | 已实现 |
| `postgres` | — | pgx / lib/pq | 规划中 |
| `sqlite` | — | 纯 Go SQLite 驱动 | 规划中 |
| `dm`（达梦） | — | 达梦官方 Go 驱动 | 规划中 |
