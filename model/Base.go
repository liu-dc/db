package model

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OperatorType string

// 操作者
// Operator is the type for creator and updater
const OperatorKey = OperatorType("operator")

// WithCreatedBy 创建一个包含创建者信息的上下文
// WithCreatedBy creates a context with creator information
func WithOperatorBy(ctx context.Context, operator string) context.Context {
	return context.WithValue(ctx, OperatorKey, operator)
}

// Base 是所有数据模型的基础结构，包含通用的字段定义
// Base is the base struct for all data models, containing common fields
type Base struct {
	// ID 主键ID，使用32位无"-"的UUID自动生成
	// ID Primary key, auto-generated 32-digit UUID without dashes
	ID string `json:"id" gorm:"primary_key;type:varchar(32);index:idx_id"`
	// CreatedAt 创建时间
	// CreatedAt Creation time
	CreatedAt time.Time `json:"created_at" gorm:"index:idx_created_at,idx_created_updated"`
	// CreatedBy 创建者ID/名称
	// CreatedBy Creator ID/name
	CreatedBy string `json:"created_by" gorm:"type:varchar(50);index:idx_created_by"`
	// UpdatedAt 更新时间
	// UpdatedAt Update time
	UpdatedAt time.Time `json:"updated_at" gorm:"index:idx_updated_at,idx_created_updated"`
	// UpdatedBy 更新者ID/名称
	// UpdatedBy Updater ID/name
	UpdatedBy string `json:"updated_by" gorm:"type:varchar(50);index:idx_updated_by"`
	// Version 版本号，用于乐观锁
	// Version for optimistic locking
	Version int64 `json:"version" gorm:"index:idx_version;not null;default:1;optimistic_lock"`
	// DeletedAt 软删除时间，实现软删除功能
	// DeletedAt Soft delete time for soft delete functionality
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index:idx_deleted_at"`
	// DeletedBy 删除者ID/名称
	// DeletedBy Deleter ID/name
	DeletedBy string `json:"deleted_by,omitempty" gorm:"type:varchar(50);index:idx_deleted_by"`
}

// BeforeCreate 在创建记录之前自动生成UUID并设置相关字段
// BeforeCreate automatically generates UUID and sets related fields before record creation
func (b *Base) BeforeCreate(tx *gorm.DB) error {
	if b.ID == "" {
		b.ID = strings.ReplaceAll(uuid.New().String(), "-", "")
	}

	// 初始化版本号为1
	b.Version = 1

	// 从上下文中获取创建者信息
	if b.CreatedBy == "" {
		if createdBy, ok := tx.Statement.Context.Value(OperatorKey).(string); ok {
			b.CreatedBy = createdBy
		}
	}

	// 如果没有设置更新者，使用创建者作为默认值
	if b.UpdatedBy == "" {
		if b.CreatedBy != "" {
			b.UpdatedBy = b.CreatedBy
		} else if updatedBy, ok := tx.Statement.Context.Value(OperatorKey).(string); ok {
			b.UpdatedBy = updatedBy
		}
	}
	return nil
}

// BeforeDelete 在删除记录之前自动设置删除者信息
// BeforeDelete automatically sets deleter information before record deletion
func (b *Base) BeforeDelete(tx *gorm.DB) error {
	// 如果版本号为0，将其初始化为1
	// 这确保了部分更新或批量更新操作也能正常工作
	if b.Version == 0 {
		return fmt.Errorf("version is zero")
	}
	// 查询数据库中当前记录的原始数据，用于版本号校验
	var old Base
	if err := tx.Table(tx.Statement.Table).Where("id = ? AND deleted_at IS NULL", b.ID).Select([]string{
		"id",
		"version",
		"deleted_at",
		"updated_by",
		"created_by",
		"created_at",
		"updated_at",
	}).Scan(&old).Error; err != nil {
		return fmt.Errorf("failed to query existing version: %w", err)
	}
	// 乐观锁校验：若数据库版本与当前实体版本不一致，则拒绝删除
	if old.Version != b.Version {
		return fmt.Errorf("version conflict, expected %d, got %d", old.Version, b.Version)
	}

	// 从上下文中获取删除者信息
	if deletedBy, ok := tx.Statement.Context.Value(OperatorKey).(string); ok {
		b.DeletedBy = deletedBy
		// 确保DeletedBy字段被包含在删除操作中
		if tx.Statement.Schema != nil {
			tx.Statement.SetColumn("DeletedBy", b.DeletedBy)
		}
	}
	return nil
}

// BeforeUpdate 在更新记录之前自动设置更新者信息和递增版本号
// BeforeUpdate automatically sets updater information and increments version before record update
func (b *Base) BeforeUpdate(tx *gorm.DB) error {
	// 从上下文中获取更新者信息
	if updatedBy, ok := tx.Statement.Context.Value(OperatorKey).(string); ok {
		b.UpdatedBy = updatedBy
		// 确保UpdatedBy字段被包含在更新操作中
		if tx.Statement.Schema != nil {
			tx.Statement.SetColumn("UpdatedBy", b.UpdatedBy)
		}
	}

	// 如果版本号为0，将其初始化为1
	// 这确保了部分更新或批量更新操作也能正常工作
	if b.Version == 0 {
		return fmt.Errorf("version is zero")
	}

	// 查询数据库中当前记录的原始数据，用于版本号校验
	var old Base
	if err := tx.Table(tx.Statement.Table).Where("id = ? AND deleted_at IS NULL", b.ID).Select([]string{
		"id",
		"version",
		"deleted_at",
		"updated_by",
		"created_by",
		"created_at",
		"updated_at",
	}).Scan(&old).Error; err != nil {
		return fmt.Errorf("failed to query existing version: %w", err)
	}
	// 乐观锁校验：若数据库版本与当前实体版本不一致，则拒绝更新
	if old.Version != b.Version {
		return fmt.Errorf("version conflict, expected %d, got %d", old.Version, b.Version)
	}

	// 递增版本号
	b.Version++
	// 确保Version字段被包含在更新操作中
	if tx.Statement.Schema != nil {
		tx.Statement.SetColumn("Version", b.Version)
	}

	return nil
}

// Restore 恢复当前记录（将软删除状态设为null）
// Restore restores the current record (sets soft delete status to null)
func (b *Base) Restore(tx *gorm.DB) error {
	// 构建更新字段映射
	updates := map[string]interface{}{
		"deleted_at": nil,
	}

	// 从上下文中获取更新者信息
	if updatedBy, ok := tx.Statement.Context.Value(OperatorKey).(string); ok {
		updates["updated_by"] = updatedBy
	}
	updates["version"] = gorm.Expr("version + ?", 1)

	// 使用GORM的Model方法自动获取表名
	return tx.Unscoped().Model(b).Updates(updates).Error
}

// RestoreByID 根据ID恢复记录，将软删除状态设为null
// RestoreByID restores a record by ID (sets soft delete status to null)
func RestoreByID(tx *gorm.DB, model interface{}, id string) error {
	// 构建更新字段映射
	updates := map[string]interface{}{
		"deleted_at": nil,
	}

	// 从上下文中获取更新者信息
	if updatedBy, ok := tx.Statement.Context.Value(OperatorKey).(string); ok {
		updates["updated_by"] = updatedBy
	}

	// 根据ID恢复记录：将DeletedAt设置为null，并更新更新者信息
	return tx.Model(model).Unscoped().Where("id = ?", id).Updates(updates).Error
}
