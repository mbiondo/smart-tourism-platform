package service

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/user/smart-tourism-platform/pkg/database"
	"github.com/user/smart-tourism-platform/services/tenant-manager/internal/domain"
	"github.com/user/smart-tourism-platform/services/tenant-manager/internal/repository"
)

type TenantService struct {
	repo          repository.TenantRepository
	schemaManager *database.SchemaManager
}

func NewTenantService(repo repository.TenantRepository, sm *database.SchemaManager) *TenantService {
	return &TenantService{
		repo:          repo,
		schemaManager: sm,
	}
}

// OnboardTenant handles the full lifecycle of adding a new tenant to the platform.
func (s *TenantService) OnboardTenant(ctx context.Context, tenant domain.Tenant) (*domain.Tenant, error) {
	// 1. Generate ID and Schema Name if not provided
	if tenant.ID == uuid.Nil {
		tenant.ID = uuid.New()
	}
	if tenant.SchemaName == "" {
		tenant.SchemaName = fmt.Sprintf("t_%s", tenant.Slug)
	}

	// 2. Create the Database Schema
	if err := s.schemaManager.CreateSchema(ctx, tenant.SchemaName); err != nil {
		return nil, err
	}

	// 3. Persist Tenant Metadata
	if err := s.repo.Create(ctx, &tenant); err != nil {
		// Rollback schema creation if metadata save fails
		_ = s.schemaManager.DropSchema(ctx, tenant.SchemaName)
		return nil, err
	}

	// 4. Trigger further provisioning via Messaging (Future step: Worker service)
	// s.publisher.Publish("tenant.provisioning.started", tenant)

	return &tenant, nil
}
