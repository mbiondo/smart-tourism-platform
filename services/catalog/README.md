# Catalog & Smart City Service

Handles the inventory of tourism assets and integrates real-time context from urban sensors.

## Responsibilities
- **Asset Management:** Create, Read, Update, Delete (CRUD) for tourism attractions.
- **Smart City Bridge:** Ingesting real-time city data (Traffic, Weather, Crowds).
- **Geospatial Discovery:** Finding assets near a specific coordinate.

## Data Management
- **Source of Truth:** PostgreSQL with **PostGIS** for spatial data.
- **Entities:**
    - `Attractions`: Location (Point), Description (Multilingual), Categories.
    - `PointsOfInterest`: Detailed metadata for sights.
    - `Inventory`: Tickets, slots, and basic availability metadata.
- **Read-Model:** MongoDB for fast, schema-less reads of NGSI-LD entities.

## Messaging (Event-Driven)
- **Publishes:**
    - `catalog.asset.updated`: Triggers MongoDB read-model updates.
    - `catalog.inventory.low`: Alert for the Booking service.
- **Consumes:**
    - `city.sensor.data`: Updates dynamic attributes like air quality or occupancy.

## Quality Assurance & TDD
This service follows a strict **TDD (Test-Driven Development)** workflow.
- All spatial query logic must be validated against a PostGIS-enabled test database.
- Use `go test ./...` to run the suite.
- Domain logic in `internal/domain` must have 100% test coverage.

## Standards & Protocols
- **Metadata:** **Schema.org** (JSON-LD) for SEO.
- **Smart City:** **NGSI-LD** (ETSI standard) for urban context.
- **Geographic:** GeoJSON and PostGIS spatial functions.
