package repository

import (
	"context"
	"github.com/google/uuid"
	"github.com/user/smart-tourism-platform/services/tenant-manager/internal/domain"
)

// TenantRepository extends the generic repository with tenant-specific methods.
type TenantRepository interface {
	Create(ctx context.Context, tenant *domain.Tenant) error
	GetBySlug(ctx context.Context, slug string) (*domain.Tenant, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Tenant, error)
}
