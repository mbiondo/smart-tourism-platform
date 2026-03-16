package postgres

import (
	"github.com/user/smart-tourism-platform/services/catalog/internal/domain"
	"github.com/user/smart-tourism-platform/pkg/smartcity"
	"gorm.io/gorm"
	"time"
)

type AttractionModel struct {
	gorm.Model
	ID          string `gorm:"primaryKey"`
	Type        string
	Name        []byte `gorm:"type:jsonb"` // Store map[string]string as JSONB
	Description []byte `gorm:"type:jsonb"`
	Location    string `gorm:"type:geometry(Point,4326)"` // PostGIS Point
	
	// Dynamic properties
	AirQuality float64
	Occupancy  int
	ObservedAt time.Time
}

func (m *AttractionModel) ToDomain() *domain.TouristAttraction {
	return &domain.TouristAttraction{
		BaseEntity: smartcity.BaseEntity{
			ID: m.ID,
		},
	}
}
