package domain

import (
	"time"
	"github.com/google/uuid"
)

type Tenant struct {
	ID         uuid.UUID        `json:"id"`
	Name       string           `json:"name"`
	Slug       string           `json:"slug"`       // Used for subdomains
	Domain     string           `json:"domain"`     // Custom domain
	SchemaName string           `json:"schemaName"` // Postgres schema insulation
	Config     WhiteLabelConfig `json:"config"`
	Status     TenantStatus     `json:"status"`
	CreatedAt  time.Time        `json:"createdAt"`
}

type WhiteLabelConfig struct {
	PrimaryColor   string         `json:"primaryColor"`
	SecondaryColor string         `json:"secondaryColor"`
	LogoURL        string         `json:"logoUrl"`
	FaviconURL     string         `json:"faviconUrl"`
	Features       FeaturesConfig `json:"features"`
}

type FeaturesConfig struct {
	BookingEnabled   bool `json:"bookingEnabled"`
	SmartCityWidgets bool `json:"smartCityWidgets"`
	MobileAppEnabled bool `json:"mobileAppEnabled"`
}

type TenantStatus string

const (
	TenantActive      TenantStatus = "active"
	TenantProvisioning TenantStatus = "provisioning"
	TenantSuspended   TenantStatus = "suspended"
)
