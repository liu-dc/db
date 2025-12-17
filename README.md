# db 包

一个基于 GORM 的智能数据库连接工具，提供统一的连接接口和强大的模型基础功能，支持自动识别多种数据库类型。

## 核心特性

- 🎯 **自动识别**：根据 DSN 字符串自动检测数据库类型
- 📦 **多库支持**：完美支持 MySQL、PostgreSQL、SQLite 和 SQL Server
- 🤝 **GORM 深度集成**：完全兼容 GORM 库，可直接使用所有 GORM 功能
- 🔧 **简洁 API**：提供简单易用的接口，减少配置复杂度
- 🔌 **可扩展架构**：支持自定义数据库驱动注册和优先级设置
- 🌊 **连接池优化**：灵活的连接池配置，提升数据库连接管理效率
- 🛠️ **强大模型基础**：内置 `Base` 模型提供统一的字段和功能支持
- 🔒 **乐观锁机制**：内置版本控制，支持乐观锁
- 🗑️ **软删除支持**：实现了安全的软删除功能，包含删除者追踪
- ⏰ **自动时间戳**：自动管理创建时间、更新时间
- 👥 **用户追踪**：支持自动记录创建者、更新者和删除者信息

## 支持的数据库

| 数据库类型 | 识别模式 | 示例 DSN |
|----------|---------|---------|
| MySQL    | 包含 `@tcp()`、`mysql://` 前缀或 `:3306/` 端口 | `user:password@tcp(localhost:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local` |
| PostgreSQL | 包含 `postgres://` 前缀或同时包含 `host=` 和 `dbname=` | `postgres://user:password@localhost:5432/dbname` |
| SQLite | 无 `@` 符号且以 `.db` 结尾、`file::memory:` 或 `file:` 前缀 | `file::memory:` 或 `data.db` |
| SQL Server | 包含 `sqlserver://` 前缀、`localhost:1433` 或 `sqlserver.` | `sqlserver://user:password@localhost:1433?database=dbname` |

## 安装

```bash
go get github.com/liu-dc/db
```

## 快速开始

### 基本连接

```go
import (
    "github.com/liu-dc/db"
    "gorm.io/gorm"
)

func main() {
    // 连接 MySQL
    mysqlDB, err := db.Now("user:password@tcp(localhost:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local", gorm.Config{})
    if err != nil {
        panic(err)
    }

    // 连接 SQLite (内存模式)
    sqliteDB, err := db.Now("file::memory:", gorm.Config{})
    if err != nil {
        panic(err)
    }

    // 连接 PostgreSQL
    postgresDB, err := db.Now("postgres://user:password@localhost:5432/dbname", gorm.Config{})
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

## 模型基础 (`Base` 模型)

### 概述

`model` 包提供了一个强大的 `Base` 结构体，作为所有数据库模型的基础，内置了常用的字段和功能：

```go
import "github.com/liu-dc/bright/packages/db/model"

type User struct {
    model.Base
    Name  string `json:"name" gorm:"type:varchar(100)"`
    Email string `json:"email" gorm:"type:varchar(100);uniqueIndex"`
    Age   int    `json:"age"`
}
```

### Base 模型字段

| 字段名 | 类型 | 描述 |
|-------|------|------|
| ID | string | 主键，自动生成32位无"-"的UUID |
| CreatedAt | time.Time | 创建时间，自动设置 |
| CreatedBy | string | 创建者ID/名称，可从上下文获取 |
| UpdatedAt | time.Time | 更新时间，自动设置 |
| UpdatedBy | string | 更新者ID/名称，可从上下文获取 |
| Version | int64 | 版本号，用于乐观锁，自动递增 |
| DeletedAt | gorm.DeletedAt | 软删除时间，实现软删除功能 |
| DeletedBy | string | 删除者ID/名称，可从上下文获取 |

### 上下文工具函数

```go
import (
    "context"
    "github.com/liu-dc/bright/packages/db/model"
)

// 创建包含操作者信息的上下文
ctx := context.Background()

// 设置操作者信息（适用于创建、更新和删除操作）
ctx = model.WithOperatorBy(ctx, "user123")
```

### 使用示例

```go
import (
    "context"
    "github.com/liu-dc/bright/packages/db"
    "github.com/liu-dc/bright/packages/db/model"
    "gorm.io/gorm"
)

// 定义模型
type Article struct {
    model.Base
    Title   string `json:"title" gorm:"type:varchar(200)"`
    Content string `json:"content"`
}

func main() {
    // 连接数据库
    dbConn, err := db.Now("file::memory:", gorm.Config{})
    if err != nil {
        panic(err)
    }

    // 自动迁移
    dbConn.AutoMigrate(&Article{})

    // 创建上下文
    ctx := context.Background()
    ctx = model.WithOperatorBy(ctx, "admin")

    // 创建文章
    article := Article{
        Title:   "Hello, db package",
        Content: "This is a test article",
    }
    dbConn.WithContext(ctx).Create(&article)
    // 自动设置: ID, CreatedAt, UpdatedAt, CreatedBy, UpdatedBy, Version

    // 更新文章
    ctx = model.WithOperatorBy(ctx, "editor")
    article.Title = "Updated Title"
    dbConn.WithContext(ctx).Save(&article)
    // 自动更新: UpdatedAt, UpdatedBy, Version(自动递增)

    // 软删除
    dbConn.WithContext(ctx).Delete(&article)
    // 自动设置: DeletedAt, DeletedBy

    // 恢复软删除的记录
    ctx = model.WithOperatorBy(ctx, "admin")
    dbConn.Unscoped().WithContext(ctx).Where("id = ?", article.ID).Updates(map[string]interface{}{
        "deleted_at": nil,
        "version": gorm.Expr("version + ?", 1),
        "updated_by": "admin",
    })
    
    // 或使用内置的恢复方法
    article.Restore(dbConn.WithContext(ctx))
}
```

## 高级用法

### 连接池配置

```go
import (
    "time"
    "github.com/liu-dc/bright/packages/db"
    "gorm.io/gorm"
)

func main() {
    // 配置连接池
    poolConfig := &db.PoolConfig{
        MaxIdleConns:    10,              // 最大空闲连接数
        MaxOpenConns:    100,             // 最大打开连接数
        ConnMaxLifetime: 1 * time.Hour,   // 连接可重用的最大时间
        ConnMaxIdleTime: 30 * time.Minute, // 连接可空闲的最大时间
    }

    // 创建带连接池的数据库连接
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
    "gorm.io/driver/mysql"
)

// 自定义驱动实现
type customDriver struct{}

func (d customDriver) Detect(dsn string) bool {
    // 检测自定义DSN格式
    return strings.HasPrefix(dsn, "custom:")
}

func (d customDriver) Open(dsn string) gorm.Dialector {
    // 转换为标准MySQL DSN
    standardDSN := strings.Replace(dsn, "custom:", "", 1)
    return mysql.Open(standardDSN)
}

func main() {
    // 注册自定义驱动，设置较高优先级
    db.RegisterDriver(customDriver{}, 200)

    // 使用自定义DSN连接
    dbConn, err := db.Now("custom:user:password@tcp(localhost:3306)/dbname", gorm.Config{})
    if err != nil {
        panic(err)
    }
}
```

### GORM 配置定制

```go
import (
    "github.com/liu-dc/bright/packages/db"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
    "log"
    "os"
    "time"
)

func main() {
    // 配置GORM日志
    newLogger := logger.New(
        log.New(os.Stdout, "\r\n", log.LstdFlags),
        logger.Config{
            SlowThreshold:             time.Second,
            LogLevel:                  logger.Info,
            IgnoreRecordNotFoundError: true,
            Colorful:                  true,
        },
    )

    // 自定义GORM配置
    config := gorm.Config{
        Logger: newLogger,
    }

    // 连接数据库
    dbConn, err := db.Now("file::memory:", config)
    if err != nil {
        panic(err)
    }
}
```

## API 参考

### 连接管理

#### `Now(dsn string, config gorm.Config) (*gorm.DB, error)`

创建并返回一个新的数据库连接实例。

- **参数**：
  - `dsn`: 数据库连接字符串
  - `config`: GORM 配置选项
- **返回值**：
  - `*gorm.DB`: 数据库连接实例
  - `error`: 连接错误

#### `NowWithPool(dsn string, config gorm.Config, poolConfig *PoolConfig) (*gorm.DB, error)`

创建并返回一个带有自定义连接池配置的数据库连接实例。

- **参数**：
  - `dsn`: 数据库连接字符串
  - `config`: GORM 配置选项
  - `poolConfig`: 连接池配置选项
- **返回值**：
  - `*gorm.DB`: 带有连接池配置的数据库连接实例
  - `error`: 连接错误

### 驱动管理

#### `RegisterDriver(driver Driver, priority int)`

注册一个新的数据库驱动程序。

- **参数**：
  - `driver`: 实现了 `Driver` 接口的数据库驱动
  - `priority`: 驱动程序优先级（数值越高，检查顺序越靠前）

#### `Driver` 接口

```go
type Driver interface {
    Detect(dsn string) bool
    Open(dsn string) gorm.Dialector
}
```

### 配置结构

#### `PoolConfig` 结构体

```go
type PoolConfig struct {
    MaxIdleConns    int
    MaxOpenConns    int
    ConnMaxLifetime time.Duration
    ConnMaxIdleTime time.Duration
}
```

## 支持的数据库 DSN 格式

| 数据库类型 | DSN 格式示例 |
|----------|-------------|
| MySQL | `user:password@tcp(localhost:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local` |
| PostgreSQL | `postgres://user:password@localhost:5432/dbname` 或 `host=localhost user=postgres dbname=testdb password=secret` |
| SQLite | `file::memory:` 或 `data.db` 或 `file:data.db` |
| SQL Server | `sqlserver://user:password@localhost:1433?database=dbname` |

## 安装

```bash
go get github.com/liu-dc/bright/packages/db
```

## 开发与贡献

欢迎提交 Issue 和 Pull Request 来改进这个包！

### 运行测试

```bash
cd packages/db
go test ./...
```

### 代码风格

遵循 Go 标准代码风格，使用 `gofmt` 和 `golint` 进行代码检查。

## 许可证

MIT License

## 联系信息

如有问题或建议，请通过 GitHub Issues 反馈。