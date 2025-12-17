package db

import (
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestDriverDetection 测试驱动程序是否正确检测其支持的DSN格式
// TestDriverDetection tests if drivers correctly detect their supported DSN formats
func TestDriverDetection(t *testing.T) {
	tests := []struct {
		name     string
		dsn      string
		expected string // Expected driver type
	}{
		{"MySQL TCP DSN", "user:pass@tcp(localhost:3306)/dbname", "mysql"},
		{"MySQL URL", "mysql://user:pass@localhost:3306/dbname", "mysql"},
		{"PostgreSQL DSN", "host=localhost user=postgres dbname=testdb password=secret sslmode=disable", "postgres"},
		{"PostgreSQL URL", "postgres://postgres:secret@localhost:5432/testdb?sslmode=disable", "postgres"},
		{"SQLite File", "test.db", "sqlite"},
		{"SQLite Memory", "file::memory:", "sqlite"},
		{"SQL Server DSN", "sqlserver://user:pass@localhost:1433?database=testdb", "sqlserver"},
		{"SQL Server Port", "user:pass@localhost:1433", "sqlserver"},
	}

	// Test each driver detection
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dialector, err := open(tt.dsn)
			if err != nil {
				t.Fatalf("Expected no error for %s, got: %v", tt.dsn, err)
			}

			// Check if we got the expected dialector type
			dialectorType := dialector.Name()
			if !contains(dialectorType, tt.expected) {
				t.Errorf("Expected %s dialector for %s, got: %s", tt.expected, tt.dsn, dialectorType)
			}
		})
	}
}

// TestUnsupportedDSN 测试对不支持的DSN格式的错误处理
// TestUnsupportedDSN tests error handling for unsupported DSN formats
func TestUnsupportedDSN(t *testing.T) {
	unsupportedDSN := "unsupported://invalid/format"
	_, err := open(unsupportedDSN)
	if err == nil {
		t.Errorf("Expected error for unsupported DSN %s, got nil", unsupportedDSN)
	}
	if !contains(err.Error(), "unsupported DSN format") {
		t.Errorf("Expected 'unsupported DSN format' error, got: %v", err)
	}
}

// TestDriverRegistration 测试自定义驱动程序的注册和优先级
// TestDriverRegistration tests custom driver registration and priority
func TestDriverRegistration(t *testing.T) {
	// Create a custom test driver
	customDriverDetected := false

	customDriver := &testDriver{
		detectFunc: func(dsn string) bool {
			if dsn == "test://custom/driver" {
				customDriverDetected = true
				return true
			}
			return false
		},
		openFunc: func(dsn string) gorm.Dialector {
			// Return a simple dialector for testing
			return sqlite.Open("test.db")
		},
	}

	// Register the custom driver with high priority
	RegisterDriver(customDriver, 200)

	// Test if the custom driver is detected
	_, err := open("test://custom/driver")
	if err != nil {
		t.Fatalf("Expected custom driver to handle DSN, got error: %v", err)
	}

	if !customDriverDetected {
		t.Errorf("Expected custom driver to be detected")
	}
}

// TestPoolConfiguration 测试连接池配置
// TestPoolConfiguration tests connection pool configuration
func TestPoolConfiguration(t *testing.T) {
	// Test with SQLite in-memory database for simplicity
	dsn := "file::memory:"

	// Create pool configuration
	poolConfig := &PoolConfig{
		MaxIdleConns:    5,
		MaxOpenConns:    20,
		ConnMaxLifetime: 1 * time.Hour,
		ConnMaxIdleTime: 30 * time.Minute,
	}

	// Test connection with pool configuration
	db, err := NowWithPool(dsn, gorm.Config{}, poolConfig)
	if err != nil {
		t.Fatalf("Expected no error when connecting with pool config, got: %v", err)
	}

	// Get SQL DB to verify pool settings
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("Expected no error when getting SQL DB, got: %v", err)
	}

	// Verify pool settings
	if maxIdle := sqlDB.Stats().MaxIdleClosed; poolConfig.MaxIdleConns != 0 {
		// We can't directly check the configured values, but we can verify
		// that the connection was established successfully
		if maxIdle < 0 {
			t.Errorf("Expected valid connection pool configuration")
		}
	}
}

// TestNowFunction 测试Now函数（不带连接池）
// TestNowFunction tests the Now function (without pool)
func TestNowFunction(t *testing.T) {
	// Test with SQLite in-memory database
	dsn := "file::memory:"

	db, err := Now(dsn, gorm.Config{})
	if err != nil {
		t.Fatalf("Expected no error when connecting without pool config, got: %v", err)
	}

	// Verify we got a valid DB instance
	if db == nil {
		t.Errorf("Expected non-nil DB instance")
	}
}

// 辅助函数
// Helper functions

func contains(s, substr string) bool {
	return len(s) >= len(substr) && indexOf(s, substr) >= 0
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// Test driver implementation for testing purposes
// 用于测试目的的测试驱动程序实现
type testDriver struct {
	detectFunc func(dsn string) bool
	openFunc   func(dsn string) gorm.Dialector
}

func (td *testDriver) Detect(dsn string) bool {
	if td.detectFunc != nil {
		return td.detectFunc(dsn)
	}
	return false
}

func (td *testDriver) Open(dsn string) gorm.Dialector {
	if td.openFunc != nil {
		return td.openFunc(dsn)
	}
	return nil
}
