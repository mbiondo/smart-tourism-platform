package domain

import (
	"github.com/user/smart-tourism-platform/pkg/smartcity"
)

// TouristAttraction refined using generic Smart City pkg
type TouristAttraction struct {
	smartcity.BaseEntity
	
	Name        smartcity.Property[map[string]string] `json:"name"`
	Description smartcity.Property[map[string]string] `json:"description"`
	Location    smartcity.GeoProperty                 `json:"location"`
	
	// Dynamic Context with Generics
	AirQuality smartcity.Property[float64] `json:"airQuality,omitempty"`
	Occupancy  smartcity.Property[int]     `json:"occupancyLevels,omitempty"`
}
