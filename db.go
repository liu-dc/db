package db

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

// Driver 表示一个可以检测和打开数据库连接的驱动程序
// Driver represents a database driver that can detect and open connections
// 基于DSN字符串进行操作
// based on DSN strings.
//
// Detect 如果驱动程序可以处理给定的DSN，则返回true
// Detect returns true if this driver can handle the given DSN.
// Open 为给定的DSN创建一个新的dialector
// Open creates a new dialector for the given DSN.
type Driver interface {
	// Detect 检查驱动程序是否可以处理给定的DSN
	// Detect checks if the driver can handle the given DSN
	Detect(dsn string) bool
	// Open creates a new dialector for the given DSN
	Open(dsn string) gorm.Dialector
}

// driverEntry 包含驱动程序及其优先级
// driverEntry contains a driver and its priority
// 优先级越高的驱动程序会被优先检查
// Higher priority drivers are checked first
type driverEntry struct {
	driver   Driver
	priority int
}

// driversRegistry 存储所有已注册的驱动程序
// driversRegistry stores all registered drivers
type driversRegistry struct {
	mu      sync.RWMutex
	drivers []driverEntry
}

// registry 是全局驱动程序注册表
// registry is the global driver registry
var registry = driversRegistry{
	drivers: make([]driverEntry, 0),
}

// RegisterDriver 注册一个具有指定优先级的新数据库驱动程序
// RegisterDriver registers a new database driver with the given priority
// 检测DSN格式时，优先级越高的驱动程序会被优先检查
// Higher priority drivers are checked first when detecting DSN formats
//
// 参数:
// Parameters:
//   - driver: 数据库驱动程序实现
//   - driver: Database driver implementation
//   - priority: 驱动程序优先级 (数值越高，检查顺序越靠前)
//   - priority: Driver priority (higher = checked first)
func RegisterDriver(driver Driver, priority int) {
	registry.mu.Lock()
	defer registry.mu.Unlock()

	// Find the position to insert the driver based on priority
	index := 0
	for index < len(registry.drivers) && registry.drivers[index].priority > priority {
		index++
	}

	// Insert the driver at the correct position
	registry.drivers = append(registry.drivers[:index], append([]driverEntry{{driver: driver, priority: priority}}, registry.drivers[index:]...)...)
}

// mysqlDriver 为MySQL实现了Driver接口
// mysqlDriver implements Driver for MySQL
type mysqlDriver struct{}

func (d mysqlDriver) Detect(dsn string) bool {
	return strings.Contains(dsn, "@tcp(") || strings.HasPrefix(dsn, "mysql://") || strings.Contains(dsn, ":3306/")
}

func (d mysqlDriver) Open(dsn string) gorm.Dialector {
	return mysql.Open(dsn)
}

// postgresDriver 为PostgreSQL实现了Driver接口
// postgresDriver implements Driver for PostgreSQL
type postgresDriver struct{}

func (d postgresDriver) Detect(dsn string) bool {
	return strings.HasPrefix(dsn, "postgres://") ||
		(strings.Contains(dsn, "host=") && strings.Contains(dsn, "dbname="))
}

func (d postgresDriver) Open(dsn string) gorm.Dialector {
	return postgres.Open(dsn)
}

// sqliteDriver 为SQLite实现了Driver接口
// sqliteDriver implements Driver for SQLite
type sqliteDriver struct{}

func (d sqliteDriver) Detect(dsn string) bool {
	return !strings.Contains(dsn, "@") &&
		(strings.HasSuffix(dsn, ".db") || dsn == "file::memory:" || strings.HasPrefix(dsn, "file:"))
}

func (d sqliteDriver) Open(dsn string) gorm.Dialector {
	return sqlite.Open(dsn)
}

// sqlserverDriver 为SQL Server实现了Driver接口
// sqlserverDriver implements Driver for SQL Server
type sqlserverDriver struct{}

func (d sqlserverDriver) Detect(dsn string) bool {
	return strings.HasPrefix(dsn, "sqlserver://") ||
		strings.Contains(dsn, ":1433") || strings.Contains(dsn, "sqlserver.")
}

func (d sqlserverDriver) Open(dsn string) gorm.Dialector {
	return sqlserver.Open(dsn)
}

// init 注册默认的驱动程序
// init registers the default drivers
func init() {
	// 注册内置驱动程序，按优先级降序排列
	// Register built-in drivers with descending priority
	RegisterDriver(mysqlDriver{}, 100)
	RegisterDriver(postgresDriver{}, 90)
	RegisterDriver(sqliteDriver{}, 80)
	RegisterDriver(sqlserverDriver{}, 70)
}

// open 根据提供的DSN字符串创建一个GORM dialector
// open creates a GORM dialector based on the provided DSN string
// 它通过使用已注册的驱动程序分析DSN格式来自动检测数据库类型
// It automatically detects the database type by analyzing the DSN format
// using the registered drivers.
func open(dsn string) (gorm.Dialector, error) {
	dsn = strings.TrimSpace(dsn)

	registry.mu.RLock()
	defer registry.mu.RUnlock()

	// Check all registered drivers in order of priority
	for _, entry := range registry.drivers {
		if entry.driver.Detect(dsn) {
			return entry.driver.Open(dsn), nil
		}
	}

	return nil, fmt.Errorf("unsupported DSN format: %s", dsn)
}

// PoolConfig 包含连接池配置选项
// PoolConfig contains connection pool configuration options
// 这些选项将应用于底层数据库连接池
// These options will be applied to the underlying database connection pool
type PoolConfig struct {
	// MaxIdleConns 设置空闲连接池中的最大连接数
	// MaxIdleConns sets the maximum number of connections in the idle connection pool
	MaxIdleConns int
	// MaxOpenConns 设置数据库的最大打开连接数
	// MaxOpenConns sets the maximum number of open connections to the database
	MaxOpenConns int
	// ConnMaxLifetime 设置连接可重用的最大时间
	// ConnMaxLifetime sets the maximum amount of time a connection may be reused
	ConnMaxLifetime time.Duration
	// ConnMaxIdleTime 设置连接可空闲的最大时间
	// ConnMaxIdleTime sets the maximum amount of time a connection may be idle
	ConnMaxIdleTime time.Duration
}

// Now 根据提供的DSN字符串创建一个新的数据库连接
// Now creates a new database connection based on the provided DSN string
// 它会自动检测数据库类型并使用适当的GORM驱动程序
// It automatically detects the database type and uses the appropriate GORM driver
//
// 参数:
// Parameters:
//   - dsn: 数据库连接字符串 (DSN)
//   - dsn: Database connection string (DSN)
//   - config: GORM配置选项
//   - config: GORM configuration options
//
// 返回值:
// Returns:
//   - *gorm.DB: 数据库连接实例
//   - *gorm.DB: Database connection instance
//   - error: 连接错误（如果有）
//   - error: Connection error, if any
func Now(dsn string, config gorm.Config) (*gorm.DB, error) {
	return nowWithPool(dsn, config, nil)
}

// NowWithPool 创建一个带有连接池配置的新数据库连接
// NowWithPool creates a new database connection with connection pool configuration
// 它会自动检测数据库类型并应用指定的池设置
// It automatically detects the database type and applies the specified pool settings
//
// 参数:
// Parameters:
//   - dsn: 数据库连接字符串 (DSN)
//   - dsn: Database connection string (DSN)
//   - config: GORM配置选项
//   - config: GORM configuration options
//   - poolConfig: 连接池配置选项
//   - poolConfig: Connection pool configuration options
//
// 返回值:
// Returns:
//   - *gorm.DB: 应用了池设置的数据库连接实例
//   - *gorm.DB: Database connection instance with pool settings applied
//   - error: 连接错误（如果有）
//   - error: Connection error, if any
func NowWithPool(dsn string, config gorm.Config, poolConfig *PoolConfig) (*gorm.DB, error) {
	return nowWithPool(dsn, config, poolConfig)
}

// nowWithPool 是内部实现，处理常规连接和池连接
// nowWithPool is the internal implementation that handles both regular and pool connections
func nowWithPool(dsn string, config gorm.Config, poolConfig *PoolConfig) (*gorm.DB, error) {
	dialector, err := open(dsn)
	if err != nil {
		return nil, err
	}

	// Open database connection
	db, err := gorm.Open(dialector, &config)
	if err != nil {
		return nil, err
	}

	// Apply pool configuration if provided
	if poolConfig != nil {
		sqlDB, err := db.DB()
		if err != nil {
			return nil, err
		}

		// Set connection pool parameters
		if poolConfig.MaxIdleConns > 0 {
			sqlDB.SetMaxIdleConns(poolConfig.MaxIdleConns)
		}

		if poolConfig.MaxOpenConns > 0 {
			sqlDB.SetMaxOpenConns(poolConfig.MaxOpenConns)
		}

		if poolConfig.ConnMaxLifetime > 0 {
			sqlDB.SetConnMaxLifetime(poolConfig.ConnMaxLifetime)
		}

		if poolConfig.ConnMaxIdleTime > 0 {
			sqlDB.SetConnMaxIdleTime(poolConfig.ConnMaxIdleTime)
		}
	}

	return db, nil
}
