package database

import (
	"context"
	"fmt"
	"gorm.io/gorm"
)

// SchemaManager handles PostgreSQL schema operations for multi-tenancy.
type SchemaManager struct {
	DB *gorm.DB
}

func NewSchemaManager(db *gorm.DB) *SchemaManager {
	return &SchemaManager{DB: db}
}

// CreateSchema creates a new PostgreSQL schema and runs initial setup.
func (m *SchemaManager) CreateSchema(ctx context.Context, schemaName string) error {
	// 1. Create the schema
	err := m.DB.WithContext(ctx).Exec(fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schemaName)).Error
	if err != nil {
		return fmt.Errorf("failed to create schema %s: %w", schemaName, err)
	}

	// 2. Grant permissions (example)
	// m.DB.WithContext(ctx).Exec(fmt.Sprintf("GRANT ALL ON SCHEMA %s TO current_user", schemaName))

	return nil
}

// DropSchema removes a schema (Danger: Use with caution)
func (m *SchemaManager) DropSchema(ctx context.Context, schemaName string) error {
	return m.DB.WithContext(ctx).Exec(fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", schemaName)).Error
}
