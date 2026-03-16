package postgres

import (
	"context"
	"github.com/google/uuid"
	"github.com/user/smart-tourism-platform/pkg/repository/postgres"
	"github.com/user/smart-tourism-platform/services/tenant-manager/internal/domain"
)

type TenantPostgresRepository struct {
	postgres.BaseRepository[TenantModel]
}

func NewTenantPostgresRepository(base postgres.BaseRepository[TenantModel]) *TenantPostgresRepository {
	return &TenantPostgresRepository{BaseRepository: base}
}

func (r *TenantPostgresRepository) Create(ctx context.Context, tenant *domain.Tenant) error {
	model := FromDomain(tenant)
	return r.BaseRepository.Create(ctx, model)
}

func (r *TenantPostgresRepository) GetBySlug(ctx context.Context, slug string) (*domain.Tenant, error) {
	var model TenantModel
	if err := r.GetDB(ctx).Where("slug = ?", slug).First(&model).Error; err != nil {
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *TenantPostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Tenant, error) {
	var model TenantModel
	if err := r.GetDB(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		return nil, err
	}
	return model.ToDomain(), nil
}
