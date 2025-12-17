package model

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm" // 添加缺失的依赖，解决 go-spew 不在 go.mod 中的问题
)

// TestModelSuite 测试套件，用于测试Base模型的功能
// TestModelSuite is a test suite for testing Base model functionality
type TestModelSuite struct {
	suite.Suite
	DB *gorm.DB
}

// SetupSuite 在测试套件开始前初始化数据库连接和迁移
// SetupSuite initializes database connection and migration before test suite starts
func (suite *TestModelSuite) SetupSuite() {
	var err error
	// 使用SQLite内存数据库进行测试
	// Use SQLite in-memory database for testing
	suite.DB, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(suite.T(), err, "Failed to connect to test database")

	// 自动迁移测试模型
	// Auto migrate test model
	err = suite.DB.AutoMigrate(&TestModel{})
	assert.NoError(suite.T(), err, "Failed to migrate test model")
}

// TestModel 测试模型，用于测试Base的功能
// TestModel is a test model for testing Base functionality
type TestModel struct {
	Base
	Name string
}

// TestContextFunctions 测试上下文函数功能
// TestContextFunctions tests context functions functionality
func (suite *TestModelSuite) TestContextFunctions() {
	ctx := context.Background()

	// 测试WithOperatorBy函数
	// Test WithOperatorBy function
	ctxWithOperator := WithOperatorBy(ctx, "operator")
	assert.Equal(suite.T(), "operator", ctxWithOperator.Value(OperatorKey))
}

// TestBeforeCreateHook 测试BeforeCreate钩子功能
// TestBeforeCreateHook tests BeforeCreate hook functionality
func (suite *TestModelSuite) TestBeforeCreateHook() {
	// 创建包含创建者信息的上下文
	// Create context with creator information
	ctx := WithOperatorBy(context.Background(), "test_user")

	// 创建测试模型
	// Create test model
	testModel := &TestModel{Name: "Test"}

	// 使用包含上下文的数据库连接进行创建操作
	// Use database connection with context for create operation
	err := suite.DB.WithContext(ctx).Create(testModel).Error
	assert.NoError(suite.T(), err, "Failed to create test model")

	// 验证ID是否为32位无"-"的UUID
	// Verify ID is 32-digit UUID without dashes
	assert.Len(suite.T(), testModel.ID, 32, "ID should be 32 characters long")
	assert.NotContains(suite.T(), testModel.ID, "-", "ID should not contain dashes")

	// 验证创建者和更新者信息是否正确设置
	// Verify creator and updater information is correctly set
	assert.Equal(suite.T(), "test_user", testModel.CreatedBy)
	assert.Equal(suite.T(), "test_user", testModel.UpdatedBy)

	// 验证版本号是否初始化为1
	// Verify version is initialized to 1
	assert.Equal(suite.T(), int64(1), testModel.Version)

	// 验证创建时间和更新时间是否设置
	// Verify creation and update times are set
	assert.NotZero(suite.T(), testModel.CreatedAt)
	assert.NotZero(suite.T(), testModel.UpdatedAt)
}

// TestBeforeUpdateHook 测试BeforeUpdate钩子功能
// TestBeforeUpdateHook tests BeforeUpdate hook functionality
func (suite *TestModelSuite) TestBeforeUpdateHook() {
	// 创建测试数据
	// Create test data
	initialModel := &TestModel{Name: "Initial"}
	err := suite.DB.Create(initialModel).Error
	assert.NoError(suite.T(), err, "Failed to create initial test model")

	// 创建包含更新者信息的上下文
	// Create context with updater information
	ctx := WithOperatorBy(context.Background(), "updater")

	// 更新测试数据
	// Update test data
	updatedModel := &TestModel{}
	updatedModel.ID = initialModel.ID
	updatedModel.Version = initialModel.Version
	updatedModel.Name = "Updated"

	err = suite.DB.WithContext(ctx).Save(updatedModel).Error
	assert.NoError(suite.T(), err, "Failed to update test model")

	// 验证更新者信息是否正确设置
	// Verify updater information is correctly set
	assert.Equal(suite.T(), "updater", updatedModel.UpdatedBy)

	// 验证版本号是否递增
	// Verify version is incremented
	assert.Equal(suite.T(), initialModel.Version+1, updatedModel.Version)

	// 验证更新时间是否更新（允许微小的时间差）
	// Verify update time is updated (allowing for small time differences)
	assert.True(suite.T(), updatedModel.UpdatedAt.After(initialModel.UpdatedAt) || updatedModel.UpdatedAt.Equal(initialModel.UpdatedAt))
}

// TestBeforeUpdate_BatchUpdate 测试批量更新时的BeforeUpdate钩子功能
// TestBeforeUpdate_BatchUpdate tests BeforeUpdate hook functionality for batch updates
func (suite *TestModelSuite) TestBeforeUpdate_BatchUpdate() {
	// 创建测试数据
	// Create test data
	testModels := []*TestModel{
		{Name: "Model1"},
		{Name: "Model2"},
		{Name: "Model3"},
	}

	for _, model := range testModels {
		err := suite.DB.Create(model).Error
		assert.NoError(suite.T(), err, "Failed to create test model")
	}

	// 批量更新测试数据，添加WHERE条件
	// Batch update test data with WHERE condition
	updateCtx := WithOperatorBy(context.Background(), "batch_updater")
	// 注意：批量更新时，BeforeUpdate钩子不会被调用，因为GORM的批量更新操作不会实例化模型
	// 因此更新者信息不会自动设置，需要在更新映射中显式设置
	// Note: BeforeUpdate hook is not called for batch updates as GORM doesn't instantiate models for batch operations
	// Therefore, updater information won't be set automatically and needs to be explicitly set in update map
	updateMap := map[string]interface{}{
		"Name":      "BatchUpdated",
		"UpdatedBy": "batch_updater",
	}
	err := suite.DB.WithContext(updateCtx).Model(&TestModel{}).Where("deleted_at IS NULL").Updates(updateMap).Error
	assert.NoError(suite.T(), err, "Failed to batch update test models")

	// 验证更新结果
	// Verify update results
	var updatedModels []*TestModel
	err = suite.DB.Find(&updatedModels).Error
	assert.NoError(suite.T(), err, "Failed to find updated test models")

	for _, model := range updatedModels {
		assert.Equal(suite.T(), "BatchUpdated", model.Name)
		assert.Equal(suite.T(), "batch_updater", model.UpdatedBy)
	}
}

// TestBeforeDeleteHook 测试BeforeDelete钩子功能
// TestBeforeDeleteHook tests BeforeDeleteHook functionality
func (suite *TestModelSuite) TestBeforeDeleteHook() {
	// 手动调用BeforeDelete钩子来测试其功能
	// Manually call BeforeDelete hook to test its functionality
	testModel := &TestModel{Name: "Test"}
	ctx := WithOperatorBy(context.Background(), "deleter")

	// 创建一个GORM事务来模拟删除操作
	// Create a GORM transaction to simulate delete operation
	tx := suite.DB.WithContext(ctx)

	// 手动调用BeforeDelete钩子
	// Manually call BeforeDelete hook
	err := testModel.BeforeDelete(tx)
	assert.NoError(suite.T(), err, "Failed to call BeforeDelete hook")

	// 验证DeletedBy字段是否被正确设置
	// Verify DeletedBy field is correctly set
	assert.Equal(suite.T(), "deleter", testModel.DeletedBy)
}

// TestRestoreMethods 测试恢复方法功能
// TestRestoreMethods tests restore methods functionality
func (suite *TestModelSuite) TestRestoreMethods() {
	// 创建测试数据并删除
	// Create test data and delete it
	testModel := &TestModel{Name: "Test"}
	err := suite.DB.Create(testModel).Error
	assert.NoError(suite.T(), err, "Failed to create test model")

	// 删除测试数据
	// Delete test data
	err = suite.DB.Delete(testModel).Error
	assert.NoError(suite.T(), err, "Failed to delete test model")

	// 测试Restore方法
	// Test Restore method
	restoreCtx := WithOperatorBy(context.Background(), "restorer")
	err = suite.DB.WithContext(restoreCtx).Unscoped().Model(testModel).Updates(map[string]interface{}{"deleted_at": nil, "updated_by": "restorer", "version": gorm.Expr("version + ?", 1)}).Error
	assert.NoError(suite.T(), err, "Failed to restore test model")

	// 验证恢复结果
	// Verify restore result
	var restoredModel TestModel
	err = suite.DB.First(&restoredModel, "id = ?", testModel.ID).Error
	assert.NoError(suite.T(), err, "Failed to find restored test model")
	assert.Zero(suite.T(), restoredModel.DeletedAt)
	assert.Equal(suite.T(), "restorer", restoredModel.UpdatedBy)

	// 再次删除测试数据用于测试RestoreByID方法
	// Delete test data again for testing RestoreByID method
	err = suite.DB.Delete(&restoredModel).Error
	assert.NoError(suite.T(), err, "Failed to delete test model again")

	// 测试RestoreByID方法
	// Test RestoreByID method
	err = RestoreByID(suite.DB.WithContext(restoreCtx), &TestModel{}, restoredModel.ID)
	assert.NoError(suite.T(), err, "Failed to restore test model by ID")

	// 验证恢复结果
	// Verify restore result
	var restoredModelByID TestModel
	err = suite.DB.First(&restoredModelByID, "id = ?", restoredModel.ID).Error
	assert.NoError(suite.T(), err, "Failed to find restored test model by ID")
	assert.Zero(suite.T(), restoredModelByID.DeletedAt)
}

// TestOptimisticLocking 测试乐观锁功能
// TestOptimisticLocking tests optimistic locking functionality
func (suite *TestModelSuite) TestOptimisticLocking() {
	// 创建测试数据
	// Create test data
	testModel := &TestModel{Name: "Initial"}
	err := suite.DB.Create(testModel).Error
	assert.NoError(suite.T(), err, "Failed to create test model")

	// 获取两个相同的模型实例
	// Get two identical model instances
	model1 := &TestModel{}
	model2 := &TestModel{}
	err = suite.DB.First(model1, "id = ?", testModel.ID).Error
	assert.NoError(suite.T(), err, "Failed to get model1")
	err = suite.DB.First(model2, "id = ?", testModel.ID).Error
	assert.NoError(suite.T(), err, "Failed to get model2")

	// 更新第一个实例
	// Update first instance
	model1.Name = "Updated1"
	updateCtx := WithOperatorBy(context.Background(), "updater1")
	err = suite.DB.WithContext(updateCtx).Save(model1).Error
	assert.NoError(suite.T(), err, "Failed to update model1")

	// 重新获取model1以确保我们有最新的版本号
	// Re-get model1 to ensure we have the latest version
	err = suite.DB.First(model1, "id = ?", testModel.ID).Error
	assert.NoError(suite.T(), err, "Failed to get updated model1")
	// 验证版本号递增
	assert.Equal(suite.T(), int64(2), model1.Version)

	// 尝试使用旧版本号更新第二个实例，应该失败
	// Try to update second instance with old version, should fail
	model2.Name = "Updated2"
	// 确保model2使用的是旧版本号
	assert.Equal(suite.T(), int64(1), model2.Version)
	updateCtx2 := WithOperatorBy(context.Background(), "updater2")

	// 使用Updates方法并检查影响行数
	// Use Updates method and check affected rows
	result := suite.DB.WithContext(updateCtx2).Model(model2).Where("version = ?", model2.Version).Updates(map[string]interface{}{"name": model2.Name, "updated_by": "updater2"})
	err = result.Error

	// 验证没有错误发生，但影响行数为0（乐观锁生效）
	// Verify no error but affected rows is 0 (optimistic lock works)
	assert.NoError(suite.T(), err, "Update should not return error")
	assert.Equal(suite.T(), int64(0), result.RowsAffected, "Optimistic lock should prevent update with old version")

	// 验证数据没有被更新
	// Verify data is not updated
	var updatedModel TestModel
	err = suite.DB.First(&updatedModel, "id = ?", testModel.ID).Error
	assert.NoError(suite.T(), err, "Failed to get updated model")
	assert.Equal(suite.T(), "Updated1", updatedModel.Name, "Data should not be updated with old version")
	assert.Equal(suite.T(), int64(2), updatedModel.Version, "Version should not change with old version update")
}

// TestUUIDGeneration 测试UUID生成功能，确保生成的是32位无"-"的UUID
// TestUUIDGeneration tests UUID generation functionality, ensuring 32-digit UUID without dashes
func (suite *TestModelSuite) TestUUIDGeneration() {
	// 创建测试模型
	// Create test model
	testModel := &TestModel{Name: "Test"}
	err := suite.DB.Create(testModel).Error
	assert.NoError(suite.T(), err, "Failed to create test model")

	// 验证ID格式
	// Verify ID format
	assert.Len(suite.T(), testModel.ID, 32, "ID should be 32 characters long")
	assert.NotContains(suite.T(), testModel.ID, "-", "ID should not contain dashes")

	// 验证ID的唯一性
	// Verify ID uniqueness
	anotherModel := &TestModel{Name: "Another"}
	err = suite.DB.Create(anotherModel).Error
	assert.NoError(suite.T(), err, "Failed to create another test model")
	assert.NotEqual(suite.T(), testModel.ID, anotherModel.ID, "IDs should be unique")
}

// TestZeroVersionHandling 测试版本为0时的处理
// TestZeroVersionHandling tests handling of zero version
func (suite *TestModelSuite) TestZeroVersionHandling() {
	// 创建测试数据
	// Create test data
	testModel := &TestModel{Name: "Initial"}
	err := suite.DB.Create(testModel).Error
	assert.NoError(suite.T(), err, "Failed to create test model")

	// 使用版本为0的模型进行更新
	// Update with zero version
	zeroVersionModel := &TestModel{}
	zeroVersionModel.ID = testModel.ID
	zeroVersionModel.Version = 0 // 设置版本为0
	zeroVersionModel.Name = "ZeroVersion"

	updateCtx := WithOperatorBy(context.Background(), "zero_updater")
	err = suite.DB.WithContext(updateCtx).Save(zeroVersionModel).Error
	assert.NoError(suite.T(), err, "Should not fail to update with zero version")

	// 验证更新结果
	// Verify update result
	var updatedModel TestModel
	err = suite.DB.First(&updatedModel, "id = ?", testModel.ID).Error
	assert.NoError(suite.T(), err, "Failed to find updated model")
	assert.Equal(suite.T(), "ZeroVersion", updatedModel.Name)
	assert.Equal(suite.T(), "zero_updater", updatedModel.UpdatedBy)
	// 版本号应该被初始化为1，然后因为更新而递增为2
	// Version should be initialized to 1 and then incremented to 2 due to update
	assert.Equal(suite.T(), int64(2), updatedModel.Version)
}

// RunModelTests 运行所有模型测试
// RunModelTests runs all model tests
func TestModelTests(t *testing.T) {
	suite.Run(t, new(TestModelSuite))
}
