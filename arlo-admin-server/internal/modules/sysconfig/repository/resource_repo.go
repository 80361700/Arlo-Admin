package repository

import (
	"context"
	"errors"

	"arlo-admin/internal/database"
	"arlo-admin/internal/modules/sysconfig/model"

	"gorm.io/gorm"
)

// ResourceRepository 资源配置仓储
type ResourceRepository struct {
	db *gorm.DB
}

// NewResourceRepository 创建 ResourceRepository
func NewResourceRepository() *ResourceRepository {
	return &ResourceRepository{db: database.DB}
}

// FindByKind 按 kind 查询
func (r *ResourceRepository) FindByKind(ctx context.Context, kind string) (*model.SysResourceConfig, error) {
	var row model.SysResourceConfig
	if err := r.db.WithContext(ctx).Where("kind = ?", kind).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// Create 新增
func (r *ResourceRepository) Create(ctx context.Context, row *model.SysResourceConfig) error {
	return r.db.WithContext(ctx).Create(row).Error
}

// Update 更新
func (r *ResourceRepository) Update(ctx context.Context, row *model.SysResourceConfig) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// UpsertByKind 按 kind 写入 content
func (r *ResourceRepository) UpsertByKind(ctx context.Context, kind, content string) error {
	row, err := r.FindByKind(ctx, kind)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return r.Create(ctx, &model.SysResourceConfig{Kind: kind, Content: content})
		}
		return err
	}
	row.Content = content
	return r.Update(ctx, row)
}
