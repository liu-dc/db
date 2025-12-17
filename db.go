package db

import (
	"fmt"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

func open(dsn string) (gorm.Dialector, error) {
	dsn = strings.TrimSpace(dsn)
	// 1. 匹配 MySQL
	if strings.Contains(dsn, "@tcp(") || strings.HasPrefix(dsn, "mysql://") || strings.Contains(dsn, ":3306/") {
		return mysql.Open(dsn), nil
	}

	// 2. 匹配 PostgreSQL
	if strings.HasPrefix(dsn, "postgres://") || strings.Contains(dsn, "host=") && strings.Contains(dsn, "dbname=") {
		return postgres.Open(dsn), nil
	}

	// 3. 匹配 SQLite（本地文件/内存库）
	if !strings.Contains(dsn, "@") && (strings.HasSuffix(dsn, ".db") || dsn == "file::memory:" || strings.HasPrefix(dsn, "file:")) {
		return sqlite.Open(dsn), nil
	}

	// 4. 匹配 SQL Server
	if strings.HasPrefix(dsn, "sqlserver://") || strings.Contains(dsn, "localhost:1433") || strings.Contains(dsn, "sqlserver.") {
		return sqlserver.Open(dsn), nil
	}
	return nil, fmt.Errorf("不支持的DSN格式：%s", dsn)
}
func Now(dsn string, config gorm.Config) (*gorm.DB, error) {
	dialector, err := open(dsn)
	if err != nil {
		return nil, err
	}
	return gorm.Open(dialector, &config)
}
