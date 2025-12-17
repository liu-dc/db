# db 包

一个基于 GORM 的智能数据库连接工具，支持自动识别多种数据库类型，提供简单统一的连接接口。

## 功能特性

- 🎯 **自动识别**：根据 DSN 字符串自动检测数据库类型
- 📦 **多库支持**：支持 MySQL、PostgreSQL、SQLite 和 SQL Server
- 🤝 **GORM 集成**：完全兼容 GORM 库，可直接使用所有 GORM 功能
- 🔧 **简单接口**：提供简洁的 API，减少配置复杂度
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

## 配置说明

可以通过 GORM 配置选项自定义连接行为：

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

## 版本历史

### v1.0.0 (2025-12-17)
- 初始版本发布
- 支持 MySQL、PostgreSQL、SQLite 和 SQL Server
- 实现自动数据库类型识别
- 提供简单统一的连接接口

## 开发与贡献

欢迎提交 Issue 和 Pull Request 来改进这个包！

## 许可证

MIT License

## 联系信息

如有问题或建议，请通过 GitHub Issues 反馈。