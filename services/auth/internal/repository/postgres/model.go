package postgres

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserModel struct {
	gorm.Model
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Email     string    `gorm:"uniqueIndex;not null"`
	Password  string    `gorm:"not null"`
	FirstName string
	LastName  string
	GlobalRole string
}

type UserTenantModel struct {
	gorm.Model
	UserID   uuid.UUID `gorm:"type:uuid;index"`
	TenantID uuid.UUID `gorm:"type:uuid;index"`
	Role     string
}
