package postgres

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"github.com/user/smart-tourism-platform/services/tenant-manager/internal/domain"
)

type TenantModel struct {
	gorm.Model
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name         string    `gorm:"size:255;not null"`
	Slug         string    `gorm:"size:100;uniqueIndex;not null"`
	Domain       string    `gorm:"size:255;uniqueIndex"`
	SchemaName   string    `gorm:"size:63;not null"`
	ThemeConfig  []byte    `gorm:"type:jsonb"`
}

// ToDomain converts the database model to the domain entity.
func (m *TenantModel) ToDomain() *domain.Tenant {
    return &domain.Tenant{
        ID: m.ID,
        Name: m.Name,
        Slug: m.Slug,
        Domain: m.Domain,
        SchemaName: m.SchemaName,
    }
}

// FromDomain converts the domain entity to the database model.
func FromDomain(t *domain.Tenant) *TenantModel {
    return &TenantModel{
        ID: t.ID,
        Name: t.Name,
        Slug: t.Slug,
        Domain: t.Domain,
        SchemaName: t.SchemaName,
    }
}
