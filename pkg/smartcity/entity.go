package smartcity

import "time"

// BaseEntity provides common fields for NGSI-LD compliant entities.
type BaseEntity struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

// Property represents a standard NGSI-LD Property.
type Property[V any] struct {
	Type       string    `json:"type"` // Always "Property"
	Value      V         `json:"value"`
	ObservedAt time.Time `json:"observedAt,omitempty"`
	UnitCode   string    `json:"unitCode,omitempty"`
}

// GeoProperty represents a standard NGSI-LD GeoProperty.
type GeoProperty struct {
	Type  string    `json:"type"` // Always "GeoProperty"
	Value GeoValues `json:"value"`
}

type GeoValues struct {
	Type        string    `json:"type"` // "Point", "Polygon", etc.
	Coordinates []float64 `json:"coordinates"`
}

func NewProperty[V any](value V) Property[V] {
	return Property[V]{
		Type: "Property",
		Value: value,
		ObservedAt: time.Now(),
	}
}
