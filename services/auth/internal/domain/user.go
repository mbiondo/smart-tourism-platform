package domain

import (
	"time"
	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"` // Never export
	FirstName string    `json:"firstName"`
	LastName  string    `json:"lastName"`
	
	GlobalRole GlobalRole `json:"globalRole"`
	Tenants    []UserTenant `json:"tenants"` // Roles per tenant
	
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type GlobalRole string

const (
	RoleSuperAdmin GlobalRole = "super_admin"
	RoleUser       GlobalRole = "user"
)

type UserTenant struct {
	TenantID uuid.UUID `json:"tenantId"`
	Roles    []string  `json:"roles"`
}
