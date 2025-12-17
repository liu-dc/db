package model

import "time"

// Base 是所有数据模型的基础结构
// Base is the base struct for all data models
// 包含通用的字段，如ID、时间戳、创建者、更新者和版本号
// Contains common fields like ID, timestamps, creator, updater, and version
//
// 字段说明:
// Field explanations:
//   - ID: 主键ID (Primary key)
//   - CreatedAt: 创建时间 (Creation time)
//   - CreatedBy: 创建者ID/名称 (Creator ID/name)
//   - UpdatedAt: 更新时间 (Update time)
//   - UpdatedBy: 更新者ID/名称 (Updater ID/name)
//   - Version: 版本号，用于乐观锁 (Version for optimistic locking)
type Base struct {
	ID        string    `json:"id" gorm:"primary_key"`
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by"`
	Version   int64     `json:"version"`
}
