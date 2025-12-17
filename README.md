# db 包

一个基于 GORM 的智能数据库连接工具，支持自动识别多种数据库类型，提供简单统一的连接接口。

## 功能特性

- 🎯 **自动识别**：根据 DSN 字符串自动检测数据库类型
- 📦 **多库支持**：支持 MySQL、PostgreSQL、SQLite 和 SQL Server
- 🤝 **GORM 集成**：完全兼容 GORM 库，可直接使用所有 GORM 功能
- 🔧 **简单接口**：提供简洁的 API，减少配置复杂度
- 🔌 **可扩展驱动**：支持自定义数据库驱动注册和优先级设置
- 🌊 **连接池控制**：提供连接池配置选项，优化数据库连接管理
- 📝 **清晰文档**：详细的使用说明和示例代码

## 支持的数据库

| 数据库类型 | 识别模式 | 示例 DSN |
|----------|---------|---------|
| MySQL    | 包含 @tcp()、mysql:// 前缀或 :3306/ 端口 | `user:password@tcp(localhost:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local` |
| PostgreSQL | 包含 postgres:// 前缀或同时包含 host= 和 dbname= | `postgres://user:password@localhost:5432/dbname` |
| SQLite | 无 @ 符号且以 .db 结尾、file::memory: 或 file: 前缀 | `file::memory:` 或 `data.db` |
| SQL Server | 包含 sqlserver:// 前缀、localhost:1433 或 sqlserver. | `sqlserver://user:password@localhost:1433?database=dbname` |

## 安装

```bash
go get github.com/liu-dc/bright/packages/db
```

## 使用示例

### 基本用法

```go
import (
    "github.com/liu-dc/bright/packages/db"
    "gorm.io/gorm"
)

func main() {
    // 连接 MySQL
    mysqlDB, err := db.Now("user:password@tcp(localhost:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local", gorm.Config{})
    if err != nil {
        panic(err)
    }

    // 连接 PostgreSQL
    postgresDB, err := db.Now("postgres://user:password@localhost:5432/dbname", gorm.Config{})
    if err != nil {
        panic(err)
    }

    // 连接 SQLite (内存模式)
    sqliteDB, err := db.Now("file::memory:", gorm.Config{})
    if err != nil {
        panic(err)
    }

    // 连接 SQLite (文件模式)
    sqliteFileDB, err := db.Now("data.db", gorm.Config{})
    if err != nil {
        panic(err)
    }

    // 连接 SQL Server
    sqlserverDB, err := db.Now("sqlserver://user:password@localhost:1433?database=dbname", gorm.Config{})
    if err != nil {
        panic(err)
    }
}
```

### 结合 GORM 使用

```go
import (
    "github.com/liu-dc/bright/packages/db"
    "gorm.io/gorm"
)

// 定义模型
type User struct {
    gorm.Model
    Name  string
    Email string
}

func main() {
    // 连接数据库
    dbConn, err := db.Now("user:password@tcp(localhost:3306)/test_db?charset=utf8mb4&parseTime=True&loc=Local", gorm.Config{})
    if err != nil {
        panic(err)
    }

    // 自动迁移模型
    dbConn.AutoMigrate(&User{})

    // 创建记录
    user := User{Name: "Alice", Email: "alice@example.com"}
    dbConn.Create(&user)

    // 查询记录
    var result User
    dbConn.First(&result, user.ID)
}
```

## API 文档

### `Now(dsn string, config gorm.Config) (*gorm.DB, error)`

创建并返回一个新的数据库连接实例。

- **参数**：
  - `dsn`: 数据库连接字符串
  - `config`: GORM 配置选项
- **返回值**：
  - `*gorm.DB`: 数据库连接实例
  - `error`: 连接错误

### `NowWithPool(dsn string, config gorm.Config, poolConfig *PoolConfig) (*gorm.DB, error)`

创建并返回一个带有自定义连接池配置的数据库连接实例。

- **参数**：
  - `dsn`: 数据库连接字符串
  - `config`: GORM 配置选项
  - `poolConfig`: 连接池配置选项
- **返回值**：
  - `*gorm.DB`: 带有连接池配置的数据库连接实例
  - `error`: 连接错误

### `RegisterDriver(driver Driver, priority int)`

注册一个新的数据库驱动程序，支持自定义数据库类型检测和连接创建。

- **参数**：
  - `driver`: 实现了 Driver 接口的数据库驱动程序
  - `priority`: 驱动程序优先级（数值越高，在检测 DSN 格式时被优先检查）

### `PoolConfig` 结构体

连接池配置选项，用于优化数据库连接管理。

- **字段**：
  - `MaxIdleConns`: 空闲连接池的最大连接数
  - `MaxOpenConns`: 数据库的最大打开连接数
  - `ConnMaxLifetime`: 连接可重用的最大时间
  - `ConnMaxIdleTime`: 连接可空闲的最大时间

### `Driver` 接口

数据库驱动程序接口，用于实现自定义数据库支持。

```go
type Driver interface {
    // Detect 检查驱动程序是否可以处理给定的 DSN
    Detect(dsn string) bool
    // Open 为给定的 DSN 创建一个新的 GORM 方言
    Open(dsn string) gorm.Dialector
}
```

## 配置说明

可以通过 GORM 配置选项自定义连接行为，也可以使用连接池配置优化数据库连接管理：

### GORM 配置

```go
import (
    "github.com/liu-dc/bright/packages/db"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

func main() {
    // 自定义 GORM 配置
    config := gorm.Config{
        Logger: logger.Default.LogMode(logger.Info),
        // 其他配置选项...
    }

    // 连接数据库
    dbConn, err := db.Now("user:password@tcp(localhost:3306)/dbname", config)
    if err != nil {
        panic(err)
    }
}
```

### 连接池配置

```go
import (
    "time"
    "github.com/liu-dc/bright/packages/db"
    "gorm.io/gorm"
)

func main() {
    // 连接池配置
    poolConfig := &db.PoolConfig{
        MaxIdleConns:    10,              // 最大空闲连接数
        MaxOpenConns:    100,             // 最大打开连接数
        ConnMaxLifetime: 1 * time.Hour,   // 连接可重用的最大时间
        ConnMaxIdleTime: 30 * time.Minute, // 连接可空闲的最大时间
    }

    // 连接数据库并应用连接池配置
    dbConn, err := db.NowWithPool(
        "user:password@tcp(localhost:3306)/dbname",
        gorm.Config{},
        poolConfig,
    )
    if err != nil {
        panic(err)
    }
}
```

### 自定义驱动注册

```go
import (
    "strings"
    "github.com/liu-dc/bright/packages/db"
    "gorm.io/gorm"
    "gorm.io/driver/mysql" // 使用MySQL驱动作为示例
)

// 自定义驱动实现
type customDriver struct{}

func (d customDriver) Detect(dsn string) bool {
    // 检测自定义DSN格式，例如以"custom:"开头
    return strings.HasPrefix(dsn, "custom:")
}

func (d customDriver) Open(dsn string) gorm.Dialector {
    // 将自定义DSN转换为标准MySQL DSN
    // 例如: custom:user:password@localhost:3306/dbname -> user:password@tcp(localhost:3306)/dbname
    standardDSN := strings.Replace(dsn, "custom:", "", 1)
    standardDSN = strings.Replace(standardDSN, "@", "@tcp(", 1)
    standardDSN = strings.Replace(standardDSN, ":", "):", 1)
    return mysql.Open(standardDSN)
}

func main() {
    // 注册自定义驱动，设置较高优先级
    db.RegisterDriver(customDriver{}, 200)

    // 使用自定义DSN连接数据库
    dbConn, err := db.Now("custom:user:password@localhost:3306/dbname", gorm.Config{})
    if err != nil {
        panic(err)
    }

    // 使用数据库连接
    // ...
}
```

## 版本历史

### v1.0.0 (2025-12-17)
- 初始版本发布
- 支持 MySQL、PostgreSQL、SQLite 和 SQL Server
- 实现自动数据库类型识别
- 提供简单统一的连接接口
- 新增驱动程序注册机制，支持自定义数据库驱动
- 添加连接池配置选项，优化数据库连接管理
- 增强DSN自动识别功能，提高数据库类型检测准确率

## 开发与贡献

欢迎提交 Issue 和 Pull Request 来改进这个包！

## 许可证

MIT License

## 联系信息

如有问题或建议，请通过 GitHub Issues 反馈。
