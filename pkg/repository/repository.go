package repository

import (
	"context"
)

// Repository is a generic interface for basic CRUD operations.
// T is the domain entity.
// ID is the type of the identifier (usually uuid.UUID or string).
type Repository[T any, ID any] interface {
	Create(ctx context.Context, entity *T) error
	Update(ctx context.Context, entity *T) error
	Delete(ctx context.Context, id ID) error
	GetByID(ctx context.Context, id ID) (*T, error)
	List(ctx context.Context, filter map[string]interface{}) ([]*T, error)
}
