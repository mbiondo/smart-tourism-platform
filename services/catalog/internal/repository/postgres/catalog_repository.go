package postgres

import (
	"context"
	"github.com/user/smart-tourism-platform/pkg/repository/postgres"
	"github.com/user/smart-tourism-platform/services/catalog/internal/domain"
)

type CatalogPostgresRepository struct {
	postgres.BaseRepository[AttractionModel]
}

// FindNearby searches for attractions within a specific radius using PostGIS.
func (r *CatalogPostgresRepository) FindNearby(ctx context.Context, lat, lon float64, radiusMeters int) ([]*domain.TouristAttraction, error) {
	var models []AttractionModel
	
	// ST_DWithin uses spatial indexes for high performance
	query := `
		SELECT * FROM attractions 
		WHERE ST_DWithin(
			location, 
			ST_SetSRID(ST_MakePoint(?, ?), 4326), 
			?
		)
	`
	
	if err := r.GetDB(ctx).Raw(query, lon, lat, radiusMeters).Scan(&models).Error; err != nil {
		return nil, err
	}
	
	var results []*domain.TouristAttraction
	for _, m := range models {
		results = append(results, m.ToDomain())
	}
	return results, nil
}
