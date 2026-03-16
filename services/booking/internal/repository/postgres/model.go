package postgres

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"time"
)

type BookingModel struct {
	gorm.Model
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	TenantID  uuid.UUID `gorm:"type:uuid;index"`
	UserID    uuid.UUID `gorm:"type:uuid"`
	AssetID   string    `gorm:"index"`
	Status    string
	CheckIn   time.Time
	CheckOut  time.Time
	Quantity  int
	TotalPrice int64
	Currency   string
}
