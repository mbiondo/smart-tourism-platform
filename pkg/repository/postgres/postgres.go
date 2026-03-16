package postgres

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"github.com/user/smart-tourism-platform/pkg/middleware"
)

// BaseRepository provides a base implementation for GORM-based repositories.
type BaseRepository[T any] struct {
	DB *gorm.DB
}

func (r *BaseRepository[T]) GetDB(ctx context.Context) *gorm.DB {
	// Here we inject multi-tenant logic (search_path) from context
	tenantSchema := middleware.GetTenantSchema(ctx)
	if tenantSchema != "" {
		return r.DB.WithContext(ctx).Exec(fmt.Sprintf("SET search_path TO %s, public", tenantSchema))
	}
	return r.DB.WithContext(ctx)
}

func (r *BaseRepository[T]) Create(ctx context.Context, entity *T) error {
	return r.GetDB(ctx).Create(entity).Error
}

func (r *BaseRepository[T]) Update(ctx context.Context, entity *T) error {
	return r.GetDB(ctx).Save(entity).Error
}
// Delete, GetByID, List implementations follow similar patterns...
